package service

import (
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"github.com/xuri/excelize/v2"
	"time"
)

type excelService struct {
	excel *excelize.File
	//apiService api.ApiService
}

func GenerateExcelFile(request model.Data) ([]byte, string, error) {
	e := excelService{
		excel: excelize.NewFile(),
	}
	sheetName := "Data"
	e.excel.SetSheetName("Sheet1", sheetName)

	sheet := excelSheet{
		file: e,
		name: sheetName,
	}

	e.rangeRequest(request, sheet)

	return e.createFile()
}

func (e excelService) rangeRequest(request model.Data, sheet excelSheet) {
	for cellIdx, cellData := range request {
		switch v := cellData.(type) {
		//case *model.Table:
		//	sheet.rangeTable(cellIdx, *v)
		case *model.ApiTable:
			sheet.rangeTable(cellIdx, *v)
		case *model.Cell:
			cell := GetCell(sheet, cellIdx)
			err := cell.SetData(v.Value, v.Style)
			if err != nil {
				continue
			}
			fmt.Println("Это структура B:", v)
		default:
			fmt.Println("Неизвестная структура")
		}
	}
}

type excelSheet struct {
	file excelService
	name string
}

func getApiData(apiUrl string, authToken string) ([]map[string]interface{}, error) {
	r := api.NewRequest(apiUrl, authToken, &api.StructMap{})
	data, err := r.FetchDataWithPagination()
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (e excelService) createFile() ([]byte, string, error) {
	// Генерируем имя файла
	fileName := fmt.Sprintf("filtered_report_%d.xlsx", time.Now().Unix())

	// Сохранение в буфер
	buf, err := e.excel.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}

	return buf.Bytes(), fileName, nil
}
