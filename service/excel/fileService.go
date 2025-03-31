package excel

import (
	"excelExporter/model"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"sync"
	"time"
)

type fileService struct {
	excel *excelize.File
	wg    sync.WaitGroup
}

func GenerateFile(ctx *gin.Context, sheets map[string]model.Data) ([]byte, string, error) {
	f := fileService{
		excel: excelize.NewFile(),
	}

	for sheetName, sheetData := range sheets {
		err := f.createSheet(ctx, sheetName, sheetData)
		if err != nil {
			return nil, "", err
		}
	}

	f.wg.Wait()

	return f.createFile()
}

func (f *fileService) createSheet(ctx *gin.Context, sheetName string, sheetData model.Data) error {
	sheet, err := NewSheet(f, sheetName)
	if err != nil {
		return err
	}

	f.wg.Add(1)

	go func() {
		defer f.wg.Done()
		sheet.writeSheetData(ctx, sheetData)
	}()

	return nil
}

func (f *fileService) createFile() ([]byte, string, error) {
	// Генерируем имя файла
	fileName := fmt.Sprintf("filtered_report_%d.xlsx", time.Now().Unix())

	// Сохранение в буфер
	buf, err := f.excel.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}

	return buf.Bytes(), fileName, nil
}
