package excel

import (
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

// SheetTask представляет задачу для генерации листа
type SheetTask struct {
	SheetData model.Sheet
	Index     int
	Processor TaskProcessor
	Done      chan struct{}
	Err       error
}

// excelGenerator реализует интерфейс Generator
type excelGenerator struct {
	file       ExcelFile
	fileMutex  sync.Mutex
	workerPool WorkerPool
	profiler   Profiler
	fromPool   bool
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewExcelGenerator создает новый генератор Excel
func NewExcelGenerator(workerCount int) Generator {
	file := &excelizeAdapter{File: excelize.NewFile()}
	workerPool := NewWorkerPool(workerCount)
	workerPool.Start()

	ctx, cancel := context.WithCancel(context.Background())

	return &excelGenerator{
		file:       file,
		workerPool: workerPool,
		profiler:   &defaultProfiler{},
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Close освобождает ресурсы
func (g *excelGenerator) Close() error {
	g.cancel()
	g.workerPool.Stop()
	return g.file.Close()
}

// GenerateFile генерирует Excel файл из переданных листов
func (g *excelGenerator) GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	if len(sheets) == 0 {
		return nil, "", fmt.Errorf("no sheets provided")
	}

	// Проверяем валидность названий листов
	for _, sheet := range sheets {
		if sheet.Title == "" {
			return nil, "", fmt.Errorf("sheet title cannot be empty")
		}
	}

	// Для одного листа используем последовательную обработку
	if len(sheets) == 1 {
		return g.generateFileSequential(ctx, sheets)
	}

	// Для нескольких листов - параллельную
	return g.generateFileParallel(ctx, sheets)
}

// generateFileSequential последовательно генерирует файл
func (g *excelGenerator) generateFileSequential(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	for i, sheet := range sheets {
		task := &SheetTask{
			SheetData: sheet,
			Index:     i,
			Processor: NewSheetProcessor(g.file),
			Done:      make(chan struct{}),
		}

		if err := task.Processor.ProcessTask(task); err != nil {
			return nil, "", fmt.Errorf("error processing sheet %s: %w", sheet.Title, err)
		}
	}

	return g.saveToBuffer()
}

// generateFileParallel генерирует файл параллельно
func (g *excelGenerator) generateFileParallel(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	errChan := make(chan error, len(sheets))
	var wg sync.WaitGroup

	// Создаем задачи для каждого листа
	for i, sheet := range sheets {
		// Пропускаем пустые листы
		if len(sheet.Table) == 0 {
			continue
		}

		task := getTask()
		task.SheetData = sheet
		task.Index = i
		task.Processor = NewSheetProcessor(g.file)
		task.Done = make(chan struct{})

		// Отправляем задачу в пул воркеров
		wg.Add(1)
		go func(tsk *SheetTask, sheetData model.Sheet) {
			defer wg.Done()

			// Обрабатываем задачу
			tsk.Err = tsk.Processor.ProcessTask(tsk)
			close(tsk.Done)

			// Отправляем ошибку, если есть
			if tsk.Err != nil {
				errChan <- fmt.Errorf("error processing sheet %s: %w", sheetData.Title, tsk.Err)
			}

			// Возвращаем задачу в пул
			putTask(tsk)
		}(task, sheet)
	}

	// Закрываем канал ошибок после завершения всех горутин
	go func() {
		wg.Wait()
		close(errChan)
	}()

	// Проверяем ошибки
	for err := range errChan {
		if err != nil {
			return nil, "", fmt.Errorf("error processing sheets: %w", err)
		}
	}

	return g.saveToBuffer()
}

// saveToBuffer сохраняет файл в буфер
func (g *excelGenerator) saveToBuffer() ([]byte, string, error) {
	g.fileMutex.Lock()
	defer g.fileMutex.Unlock()

	buffer, err := g.file.WriteToBuffer()
	if err != nil {
		return nil, "", fmt.Errorf("failed to write to buffer: %w", err)
	}

	// Генерируем имя файла с временной меткой
	timestamp := time.Now().Format("20060102_150405")
	fileName := fmt.Sprintf("report_%s.xlsx", timestamp)

	return buffer.Bytes(), fileName, nil
}

var taskPool = sync.Pool{
	New: func() interface{} {
		return &SheetTask{
			Done: make(chan struct{}),
		}
	},
}

// getTask возвращает задачу из пула или создает новую
func getTask() *SheetTask {
	task := taskPool.Get().(*SheetTask)
	// Сбрасываем состояние
	task.SheetData = model.Sheet{}
	task.Index = 0
	task.Err = nil
	task.Processor = nil
	return task
}

// putTask возвращает задачу в пул
func putTask(task *SheetTask) {
	// Очищаем данные задачи
	task.SheetData = model.Sheet{}
	task.Index = 0
	task.Err = nil
	task.Processor = nil
	// Возвращаем в пул
	taskPool.Put(task)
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

// createSheet создает новый лист в книге Excel
func (g *excelGenerator) createSheet(ctx *gin.Context, sheetName string, sheetData map[string]model.Cell, idx int) error {
	g.fileMutex.Lock()
	defer g.fileMutex.Unlock()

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

	// Получаем индекс листа
	sheetIndex, err := g.file.GetSheetIndex(sheetName)
	if err != nil {
		return fmt.Errorf("failed to get sheet index: %w", err)
	}

	// Устанавливаем активный лист
	g.file.SetActiveSheet(sheetIndex)

	// Создаем процессор для листа
	processor := &sheetProcessor{
		file: g.file,
	}

	// Заполняем данные ячеек
	for coord, cell := range sheetData {
		if cell.Value != nil {
			if err := g.file.SetCellValue(sheetName, coord, *cell.Value); err != nil {
				return fmt.Errorf("failed to set cell %s: %w", coord, err)
			}

			// Применяем стили, если они есть
			if cell.ValueStyle != nil {
				if err := processor.applyStyles(sheetName, model.Sheet{Table: map[string]model.Cell{coord: cell}}); err != nil {
					return fmt.Errorf("failed to apply styles to cell %s: %w", coord, err)
				}
			}
		}

		// Обработка объединенных ячеек
		if cell.MergeColumn != nil {
			col, row, _ := excelize.CellNameToCoordinates(coord)
			mergeTo := col + *cell.MergeColumn - 1
			mergeCoord, _ := excelize.CoordinatesToCellName(mergeTo, row)
			if err := g.file.MergeCell(sheetName, coord, mergeCoord); err != nil {
				return fmt.Errorf("failed to merge cells %s:%s: %w", coord, mergeCoord, err)
			}
		}
	}

	return nil
}
