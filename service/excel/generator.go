package excel

import (
	"excelExporter/model"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"sync"
	"time"
)

type excelGenerator struct {
	file *excelize.File
	wg   sync.WaitGroup
}

func NewExcelGenerator() *excelGenerator {
	return &excelGenerator{
		file: excelize.NewFile(),
	}
}

func (g *excelGenerator) GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	for i, sheetData := range sheets {
		if err := g.createSheet(ctx, sheetData.Title, sheetData.Table, i+1); err != nil {
			return nil, "", fmt.Errorf("error creating sheet: %w", err)
		}
	}

	g.wg.Wait()

	fileName := fmt.Sprintf("report_%d.xlsx", time.Now().Unix())
	buf, err := g.file.WriteToBuffer()
	if err != nil {
		return nil, "", fmt.Errorf("error writing to buffer: %w", err)
	}

	return buf.Bytes(), fileName, nil
}

func (g *excelGenerator) createSheet(ctx *gin.Context, sheetName string, sheetData map[string]model.Cell, idx int) error {
	sheet, err := NewSheet(g.file, sheetName, idx)
	if err != nil {
		return fmt.Errorf("error creating new sheet: %w", err)
	}

	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		sheet.writeSheetData(ctx, sheetData)
	}()

	return nil
}
