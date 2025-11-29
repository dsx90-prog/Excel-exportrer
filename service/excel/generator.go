package excel

import (
	"bytes"
	"excelExporter/model"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"sync"
	"time"
)

// bufferPool - пул для переиспользования буферов
var bufferPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}

type excelGenerator struct {
	file  *excelize.File
	wg    sync.WaitGroup
	mutex sync.Mutex // Mutex для защиты конкурентного доступа к файлу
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

func NewExcelGenerator() *excelGenerator {
	return &excelGenerator{
		file: excelize.NewFile(),
	}
}

func (g *excelGenerator) GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	// Обработка листов в горутинах с ограничением количества одновременно работающих
	errChan := make(chan error, len(sheets))
	semaphore := make(chan struct{}, 4) // Ограничиваем количество одновременных горутин

	for i, sheetData := range sheets {
		g.wg.Add(1)
		semaphore <- struct{}{} // Занимаем слот

		go func(idx int, data model.Sheet) {
			defer g.wg.Done()
			defer func() { <-semaphore }() // Освобождаем слот

			if err := g.createSheet(ctx, data.Title, data.Table, idx+1); err != nil {
				errChan <- fmt.Errorf("error creating sheet %s: %w", data.Title, err)
				return
			}
			errChan <- nil
		}(i, sheetData)
	}

	// Ждем завершения всех горутин
	g.wg.Wait()
	close(errChan)

	// Проверяем ошибки
	for err := range errChan {
		if err != nil {
			return nil, "", err
		}
	}

	// Используем буфер из пула
	buf := getBuffer()
	defer putBuffer(buf)

	// Сохраняем в буфер
	if _, err := g.file.WriteTo(buf); err != nil {
		return nil, "", fmt.Errorf("error writing to buffer: %w", err)
	}

	// Создаем копию данных, так как буфер будет возвращен в пул
	result := make([]byte, buf.Len())
	copy(result, buf.Bytes())

	fileName := fmt.Sprintf("report_%d.xlsx", time.Now().Unix())
	return result, fileName, nil
}

func (g *excelGenerator) createSheet(ctx *gin.Context, sheetName string, sheetData map[string]model.Cell, idx int) error {
	// Create a new sheet with mutex protection
	g.mutex.Lock()
	sheet, err := NewSheet(g.file, sheetName, idx)
	if err != nil {
		g.mutex.Unlock()
		return fmt.Errorf("error creating new sheet: %w", err)
	}
	g.mutex.Unlock()

	g.wg.Add(1)
	go func() {
		defer g.wg.Done()

		// Protect sheet operations with mutex
		g.mutex.Lock()
		defer g.mutex.Unlock()

		sheet.writeSheetData(ctx, sheetData)
	}()

	return nil
}
