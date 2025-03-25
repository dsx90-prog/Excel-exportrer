package service

import (
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"github.com/xuri/excelize/v2"
	"strings"
	"time"
)

// GenerateExcelFile создает Excel-файл только с нужными полями
//func GenerateExcelFile(apiUrl string, authToken string, fieldLabels map[string]model.FieldLabel) ([]byte, string, error) {
//	data, err := getApiData(apiUrl, authToken)
//	if err != nil {
//		return nil, "", err
//	}
//
//	e := excelize.NewFile()
//	//sheet := "Sheet1"
//	sheetName := "Data"
//	//f.SetSheetName("Sheet1", sheet)
//	e.SetSheetName("Sheet1", sheetName)
//
//	// Заголовки
//	colIndex := 1
//	columnKeys := make([]string, 0, len(fieldLabels))
//
//	//Задает ширинку каждой колонки
//	for colIndex, key := range columnKeys {
//		if field, ok := fieldLabels[key]; ok {
//			if field.TitleParams != nil {
//				e.SetColWidth(
//					sheetName,
//					fmt.Sprintf("%c", 'A'+colIndex),
//					fmt.Sprintf("%c", 'A'+colIndex),
//					field.TitleParams.Style.Width,
//				)
//			}
//		}
//	}
//
//	// Заполняет шапку каждой колнки таблицы
//	for key, field := range fieldLabels {
//		cell := fmt.Sprintf("%c1", 'A'+colIndex-1)
//		e.SetCellValue(sheetName, cell, field.Title)
//		columnKeys = append(columnKeys, key)
//
//		if field.TitleParams != nil {
//			styleID := setStyle(excel, field)
//			e.SetCellStyle(sheetName, cell, cell, styleID)
//		}
//
//		colIndex++
//	}
//
//	// Заполнение строк
//	for rowIndex, row := range data {
//		for colIndex, key := range columnKeys {
//			cell := fmt.Sprintf("%c%d", 'A'+colIndex, rowIndex+2)
//			if value, exists := ExtractNestedField(row, key); exists {
//				//excel.SetCellValue(sheetName, fmt.Sprintf("%c%d", 'A'+colIndex, rowIndex+2), value)
//				excel.SetCellValue(sheetName, cell, value)
//
//				// Применение стилей, если есть
//				if field, ok := fieldLabels[key]; ok && field.ValueParams != nil {
//					//styleID, _ := excel.NewStyle(map[string]interface{}{
//					//	"font":   map[string]interface{}{"color": field.ValueParams.FontColor},
//					//	"fill":   map[string]interface{}{"type": "pattern", "color": []string{field.ValueParams.BgColor}, "pattern": 1},
//					//	"border": []interface{}{map[string]interface{}{"type": "thin", "color": field.ValueParams.Border}},
//					//})
//					styleID := setStyle(excel, field)
//
//					excel.SetCellStyle(sheetName, cell, cell, styleID)
//				}
//			}
//		}
//	}
//
//	// Генерируем имя файла
//	fileName := fmt.Sprintf("filtered_report_%d.xlsx", time.Now().Unix())
//
//	// Сохранение в буфер
//	buf, err := excel.WriteToBuffer()
//	if err != nil {
//		return nil, "", err
//	}
//
//	return buf.Bytes(), fileName, nil
//}

type excelService struct {
	excel *excelize.File
	//apiService api.ApiService
}

type excelSheet struct {
	file excelService
	name string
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

func (sheet excelSheet) rangeTable(startCell string, table model.ApiTable) {
	data, err := getApiData(table.APIUrl, table.AuthToken)
	if err != nil {
		return
	}

	// Заголовки
	//rowIndex := startCell[1]
	colIndex := 1
	columnKeys := make([]string, 0, len(table.FieldMap))

	// Заполняет шапку каждой колнки таблицы
	for key, field := range table.FieldMap {
		cell := fmt.Sprintf("%c1", 'A'+colIndex-1)
		columnKeys = append(columnKeys, key)
		colIndex++

		err = GetCell(sheet, cell).SetData(*field.Title, field.TitleParams)
		if err != nil {
			continue
		}
	}

	// Заполнение данными
	for rowIndex, row := range data {
		sheet.rangeColumn(table, columnKeys, row, rowIndex)
	}
}

func (sheet excelSheet) rangeColumn(table model.ApiTable, columnKeys []string, row map[string]interface{}, rowIndex int) {
	for colIndexData, key := range columnKeys {
		cell := fmt.Sprintf("%c%d", 'A'+colIndexData, rowIndex+2)
		value, exists := ExtractNestedField(row, key)
		if !exists {
			value = table.FieldMap[key].Value
		}
		err := GetCell(sheet, cell).SetData(
			value,
			table.FieldMap[key].ValueParams,
		)
		if err != nil {
			continue
		}
	}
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

// ExtractNestedField рекурсивно извлекает вложенные поля по указанному пути
func ExtractNestedField(data map[string]interface{}, path string) (interface{}, bool) {
	keys := strings.Split(path, ".")
	var current interface{} = data

	for _, key := range keys {
		if m, ok := current.(map[string]interface{}); ok {
			if value, exists := m[key]; exists {
				current = value
			} else {
				return nil, false
			}
		} else {
			return nil, false
		}
	}
	return current, true
}

//// fillDataFromAPI заполняет данные из API в Excel
//func fillDataFromAPI(
//	excel *excelize.File,
//	sheet,
//	startCell string,
//	data []map[string]interface{},
//	fieldMap map[string]model.FieldLabel,
//) {
//	rowIndex := startCell[1:]
//	for _, record := range data {
//		colIndex := startCell[0]
//		for key, field := range fieldMap {
//			cell := fmt.Sprintf("%c%s", colIndex, rowIndex)
//			if value, exists := ExtractNestedField(record, key); exists {
//				excel.SetCellValue(sheet, cell, value)
//			}
//			colIndex++
//		}
//		rowIndex++
//	}
//}
