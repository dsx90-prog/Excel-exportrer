package excel

import (
	"bytes"
	"context"
	"excelExporter/model"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
	"sync"
	"time"
)

// worker представляет собой воркер для обработки задач
type worker struct {
	id       int
	taskChan chan *sheetTask
	done     chan struct{} // Канал для сигнала завершения работы воркера
}

type sheetTask struct {
	sheetData model.Sheet
	index     int
	errChan   chan error
}

// pool для переиспользования sheetTask
var taskPool = sync.Pool{
	New: func() interface{} {
		return &sheetTask{
			errChan: make(chan error, 1), // Буферизованный канал для ошибок
		}
	},
}

// getTask возвращает задачу из пула или создает новую
func getTask() *sheetTask {
	task := taskPool.Get().(*sheetTask)
	// Сбрасываем состояние
	task.sheetData = model.Sheet{}
	task.index = 0
	return task
}

// putTask возвращает задачу в пул
func putTask(task *sheetTask) {
	// Очищаем данные задачи
	task.sheetData = model.Sheet{}
	task.index = 0
	// Не закрываем канал, просто возвращаем в пул
	taskPool.Put(task)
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
	return BufferPool.Get()
}

// putBuffer возвращает буфер в пул для повторного использования
func putBuffer(buf *bytes.Buffer) {
	BufferPool.Put(buf)
}

// NewExcelGenerator создает новый генератор Excel с пулом воркеров
func NewExcelGenerator(workerCount int) *excelGenerator {
	// Получаем файл из пула
	file := ExcelFilePool.Get()
	ctx, cancel := context.WithCancel(context.Background())

	// Оптимизация: используем количество воркеров равное количеству CPU
	if workerCount <= 0 {
		workerCount = runtime.NumCPU()
	}

	g := &excelGenerator{
		file:     file,
		taskChan: make(chan *sheetTask, workerCount*2), // Буфер в 2 раза больше количества воркеров
		workers:  make([]*worker, 0, workerCount),
		ctx:      ctx,
		cancel:   cancel,
		fromPool: true, // Помечаем, что файл взят из пула
	}

	// Запускаем пул воркеров
	for i := 0; i < workerCount; i++ {
		w := &worker{
			id:       i + 1,
			taskChan: g.taskChan,
			done:     make(chan struct{}),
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
	defer close(w.done) // Сигнализируем о завершении работы

	// Добавляем воркер в группу ожидания
	g.wg.Add(1)
	defer g.wg.Done()

	// Используем тикер для периодического освобождения ресурсов
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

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
					log.Printf("Worker %d: предупреждение - не удалось отправить ошибку для листа %s: %v",
						w.id, task.sheetData.Title, err)
				}
			}

			// Возвращаем задачу в пул
			putTask(task)

		case <-ticker.C:
			// Периодически освобождаем ресурсы
			runtime.Gosched()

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

			task := getTask()
			task.sheetData = s
			task.index = idx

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

	// Получаем буфер из пула
	buf := BufferPool.Get()
	defer BufferPool.Put(buf)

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
