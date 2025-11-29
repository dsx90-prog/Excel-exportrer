package excel

import (
	"bytes"
	"context"
	"excelExporter/model"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// bufferPool - пул для переиспользования буферов
var bufferPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}

// worker представляет собой воркер для обработки задач
type worker struct {
	taskChan chan *sheetTask
}

type sheetTask struct {
	sheetData model.Sheet
	index     int
	errChan   chan error
}

type excelGenerator struct {
	file     *excelize.File
	wg       sync.WaitGroup
	mutex    sync.Mutex // Mutex для защиты конкурентного доступа к файлу
	workers  []*worker
	taskChan chan *sheetTask
	ctx      context.Context
	cancel   context.CancelFunc
	fromPool bool // Флаг, указывающий, что файл взят из пула
}

// getBuffer возвращает буфер из пула или создает новый
func getBuffer() *bytes.Buffer {
	return bufferPool.Get().(*bytes.Buffer)
}

// putBuffer возвращает буфер в пул для повторного использования
func putBuffer(buf *bytes.Buffer) {
	if buf != nil {
		buf.Reset()
		bufferPool.Put(buf)
	}
}

// NewExcelGenerator создает новый генератор Excel с пулом воркеров
func NewExcelGenerator(workerCount int) *excelGenerator {
	// Получаем файл из пула
	file := ExcelFilePool.Get()
	ctx, cancel := context.WithCancel(context.Background())

	g := &excelGenerator{
		file:     file,
		taskChan: make(chan *sheetTask, 100), // Буферизованный канал для задач
		workers:  make([]*worker, 0, workerCount),
		ctx:      ctx,
		cancel:   cancel,
		fromPool: true, // Помечаем, что файл взят из пула
	}

	// Запускаем пул воркеров
	for i := 0; i < workerCount; i++ {
		w := &worker{
			taskChan: g.taskChan,
		}
		g.workers = append(g.workers, w)
		go w.processTasks(g)
	}

	return g
}

// Close освобождает ресурсы генератора
func (g *excelGenerator) Close() {
	// Отменяем контекст, чтобы остановить все горутины
	g.cancel()

	// Закрываем канал задач, чтобы завершить воркеры
	close(g.taskChan)

	// Ожидаем завершения всех воркеров
	g.wg.Wait()

	// Если файл был взят из пула, возвращаем его обратно
	if g.fromPool && g.file != nil {
		// Сбрасываем состояние файла перед возвратом в пул
		g.file = nil
	}
}

// processTasks обрабатывает задачи из очереди
func (w *worker) processTasks(g *excelGenerator) {
	// Добавляем воркер в группу ожидания
	g.wg.Add(1)
	defer g.wg.Done()

	for {
		select {
		case task, ok := <-w.taskChan:
			if !ok {
				// Канал закрыт, завершаем работу
				return
			}

			// Обрабатываем задачу
			err := g.createSheet(nil, task.sheetData.Title, task.sheetData.Table, task.index+1)

			// Отправляем результат в неблокирующем режиме
			select {
			case task.errChan <- err:
				// Результат успешно отправлен
			default:
				// Получатель больше не ожидает результат
				if err != nil {
					log.Printf("Предупреждение: не удалось отправить ошибку для листа %s: %v", task.sheetData.Title, err)
				}
			}

			// Освобождаем ресурсы задачи
			task.sheetData.Table = nil

		case <-g.ctx.Done():
			// Контекст отменен, завершаем работу
			return
		}
	}
}

// StartProfile запускает профилирование CPU и памяти
func (g *excelGenerator) StartProfile(cpuProfile, memProfile string) (func(), error) {
	// Профилирование CPU
	if cpuProfile != "" {
		f, err := os.Create(cpuProfile)
		if err != nil {
			return nil, fmt.Errorf("could not create CPU profile: %w", err)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			f.Close()
			return nil, fmt.Errorf("could not start CPU profile: %w", err)
		}

		// Возвращаем функцию для остановки профилирования
		return func() {
			pprof.StopCPUProfile()
			f.Close()

			// Профилирование памяти
			if memProfile != "" {
				f, err := os.Create(memProfile)
				if err != nil {
					log.Printf("could not create memory profile: %v", err)
					return
				}
				defer f.Close()

				runtime.GC() // Получаем актуальные данные по памяти
				if err := pprof.WriteHeapProfile(f); err != nil {
					log.Printf("could not write memory profile: %v", err)
				}
			}
		}, nil
	}

	return func() {}, nil
}

func (g *excelGenerator) GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	// Для маленьких файлов не используем пул воркеров
	if len(sheets) <= 2 {
		return g.generateFileSequential(ctx, sheets)
	}

	// Для больших файлов используем пул воркеров
	return g.generateFileParallel(ctx, sheets)
}

// generateFileSequential последовательно генерирует файл (для маленьких файлов)
func (g *excelGenerator) generateFileSequential(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	for i, sheetData := range sheets {
		if err := g.createSheet(ctx, sheetData.Title, sheetData.Table, i+1); err != nil {
			return nil, "", fmt.Errorf("error creating sheet: %w", err)
		}
	}

	return g.saveToBuffer()
}

// generateFileParallel параллельно генерирует файл с использованием пула воркеров
func (g *excelGenerator) generateFileParallel(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	// Используем WaitGroup для ожидания завершения всех задач
	var wg sync.WaitGroup
	// Канал для сбора ошибок
	errChan := make(chan error, len(sheets))
	// Канал для сигнала завершения
	done := make(chan struct{})

	// Отправляем задачи воркерам
	for i, sheet := range sheets {
		// Пропускаем пустые листы
		if len(sheet.Table) == 0 {
			continue
		}

		// Создаем копию данных листа для горутины
		sheetCopy := sheet
		i := i

		wg.Add(1)
		go func(idx int, s model.Sheet) {
			defer wg.Done()

			task := &sheetTask{
				sheetData: s,
				index:     idx,
				errChan:   make(chan error, 1),
			}

			select {
			case g.taskChan <- task:
				// Задача отправлена воркеру
				select {
				case err := <-task.errChan:
					if err != nil {
						errChan <- fmt.Errorf("ошибка при обработке листа %s: %w", s.Title, err)
					}
				case <-g.ctx.Done():
					errChan <- g.ctx.Err()
				}
			case <-g.ctx.Done():
				errChan <- g.ctx.Err()
			}
		}(i, sheetCopy)

		// Проверяем отмену контекста после каждой итерации
		select {
		case <-g.ctx.Done():
			// Отменяем выполнение, если контекст отменен
			return nil, "", g.ctx.Err()
		default:
			// Продолжаем отправку задач
		}
	}

	// Запускаем горутину для ожидания завершения всех задач
	go func() {
		wg.Wait()
		close(done)
	}()

	// Собираем ошибки
	var errors []error
	for {
		select {
		case err, ok := <-errChan:
			if !ok {
				errChan = nil
				continue
			}
			if err != nil {
				errors = append(errors, err)
			}
		case <-done:
			// Все горутины завершили работу
			if len(errors) > 0 {
				return nil, "", fmt.Errorf("обнаружены ошибки: %v", errors)
			}
			return g.saveToBuffer()
		case <-g.ctx.Done():
			return nil, "", g.ctx.Err()
		}
	}
}

// saveToBuffer сохраняет файл в буфер и возвращает его содержимое
func (g *excelGenerator) saveToBuffer() ([]byte, string, error) {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	buf := getBuffer()
	defer putBuffer(buf)

	// Записываем файл напрямую в буфер
	if err := g.file.Write(buf); err != nil {
		return nil, "", fmt.Errorf("error writing to buffer: %w", err)
	}

	// Создаем копию данных, так как буфер будет возвращен в пул
	result := make([]byte, buf.Len())
	copy(result, buf.Bytes())

	fileName := fmt.Sprintf("report_%d.xlsx", time.Now().Unix())
	return result, fileName, nil
}

// createSheet создает новый лист в книге Excel
func (g *excelGenerator) createSheet(ctx *gin.Context, sheetName string, sheetData map[string]model.Cell, idx int) error {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	// Проверяем, существует ли лист с таким именем
	sheetExists := false
	for _, name := range g.file.GetSheetList() {
		if name == sheetName {
			sheetExists = true
			break
		}
	}

	if sheetExists {
		// Если лист существует, удаляем его
		if err := g.file.DeleteSheet(sheetName); err != nil {
			return fmt.Errorf("error deleting sheet: %w", err)
		}
	}

	// Создаем новый лист
	g.file.NewSheet(sheetName)

	// Получаем индекс нового листа
	sheetIndex, err := g.file.GetSheetIndex(sheetName)
	if err != nil {
		return fmt.Errorf("error getting sheet index: %w", err)
	}

	// Устанавливаем активный лист
	g.file.SetActiveSheet(sheetIndex)

	// Создаем объект листа и записываем данные
	s, err := NewSheet(g.file, sheetName, sheetIndex)
	if err != nil {
		return fmt.Errorf("error creating new sheet: %w", err)
	}

	s.writeSheetData(ctx, sheetData)

	return nil
}
