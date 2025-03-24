package service

import (
	"encoding/json"
	"excelExporter/model"
	"fmt"
	"github.com/xuri/excelize/v2"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// FetchDataWithPagination загружает данные с API с учетом пагинации и авторизации
func FetchDataWithPagination(apiUrl string, authToken string) ([]map[string]interface{}, error) {
	var allResults []map[string]interface{}
	page := 1

	client := &http.Client{}

	for {
		url := fmt.Sprintf("%s?page=%d&limit=100", apiUrl, page)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		var apiResponse model.APIResponse
		if err := json.Unmarshal(body, &apiResponse); err != nil {
			return nil, err
		}

		allResults = append(allResults, apiResponse.Results...)

		if apiResponse.Page >= apiResponse.TotalPages {
			break
		}
		page++
	}

	return allResults, nil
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

// GenerateExcelFile создает Excel-файл только с нужными полями
func GenerateExcelFile(apiUrl string, authToken string, fieldLabels map[string]model.FieldLabel) ([]byte, string, error) {
	data, err := FetchDataWithPagination(apiUrl, authToken)
	if err != nil {
		return nil, "", err
	}

	excel := excelize.NewFile()
	//sheet := "Sheet1"
	sheetName := "Data"
	//f.SetSheetName("Sheet1", sheet)
	excel.SetSheetName("Sheet1", sheetName)

	// Заголовки
	colIndex := 1
	columnKeys := make([]string, 0, len(fieldLabels))

	for colIndex, key := range columnKeys {
		if field, ok := fieldLabels[key]; ok {
			if field.TitleParams != nil {
				excel.SetColWidth(
					sheetName,
					fmt.Sprintf("%c", 'A'+colIndex),
					fmt.Sprintf("%c", 'A'+colIndex),
					field.TitleParams.Style.Width,
				)
			}
		}
	}

	for key, field := range fieldLabels {
		cell := fmt.Sprintf("%c1", 'A'+colIndex-1)
		excel.SetCellValue(sheetName, cell, field.Title)
		columnKeys = append(columnKeys, key)

		if field.TitleParams != nil {
			styleID := setStyle(excel, field)
			excel.SetCellStyle(sheetName, cell, cell, styleID)
		}

		colIndex++
	}

	// Заполнение строк
	for rowIndex, row := range data {
		for colIndex, key := range columnKeys {
			cell := fmt.Sprintf("%c%d", 'A'+colIndex, rowIndex+2)
			if value, exists := ExtractNestedField(row, key); exists {
				//excel.SetCellValue(sheetName, fmt.Sprintf("%c%d", 'A'+colIndex, rowIndex+2), value)
				excel.SetCellValue(sheetName, cell, value)

				// Применение стилей, если есть
				if field, ok := fieldLabels[key]; ok && field.ValueParams != nil {
					//styleID, _ := excel.NewStyle(map[string]interface{}{
					//	"font":   map[string]interface{}{"color": field.ValueParams.FontColor},
					//	"fill":   map[string]interface{}{"type": "pattern", "color": []string{field.ValueParams.BgColor}, "pattern": 1},
					//	"border": []interface{}{map[string]interface{}{"type": "thin", "color": field.ValueParams.Border}},
					//})
					styleID := setStyle(excel, field)

					excel.SetCellStyle(sheetName, cell, cell, styleID)
				}
			}
		}
	}

	// Генерируем имя файла
	fileName := fmt.Sprintf("filtered_report_%d.xlsx", time.Now().Unix())

	// Сохранение в буфер
	buf, err := excel.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}

	return buf.Bytes(), fileName, nil
}

// Преобразование map[string]interface{} в структуру excelize.Style
func mapToStyle(styleMap map[string]interface{}) (*excelize.Style, error) {
	styleJSON, err := json.Marshal(styleMap)
	if err != nil {
		return nil, err
	}

	var style excelize.Style
	if err := json.Unmarshal(styleJSON, &style); err != nil {
		return nil, err
	}

	return &style, nil
}

func setStyle(excel *excelize.File, field model.FieldLabel) int {
	styleMap := buildStyleMap(field)

	style, err := mapToStyle(styleMap)
	if err != nil {
		log.Println("Ошибка преобразования стиля:", err)
	}

	styleID, err := excel.NewStyle(style)
	if err != nil {
		log.Println("Ошибка применения стиля:", err)
	}

	//styleID, _ := excel.NewStyle(map[string]interface{}{
	//	"font":   map[string]interface{}{"color": field.ValueParams.FontColor},
	//	"fill":   map[string]interface{}{"type": "pattern", "color": []string{field.ValueParams.BgColor}, "pattern": 1},
	//	"border": []interface{}{map[string]interface{}{"type": "thin", "color": field.ValueParams.Border}},
	//})

	return styleID
}

func buildStyleMap(field model.FieldLabel) map[string]interface{} {
	styleMap := make(map[string]interface{})

	// Helper function to add style properties (font color, fill color, border)
	addStyleParams := func(params *model.StyleParams) {
		if params != nil {
			if params.FontColor != "" {
				styleMap["font"] = map[string]interface{}{
					"color": params.FontColor,
				}
			}
			if params.BgColor != "" {
				styleMap["fill"] = map[string]interface{}{
					"type":    "pattern",
					"color":   []string{params.BgColor},
					"pattern": 1,
				}
			}
			//if params.Border != nil {
			//	styleMap["border"] = map[string]interface{}{
			//		"type":  "thin",
			//		"color": params.Border,
			//	}
			//}
		}
	}

	// Apply styles for TitleParams and ValueParams using the same helper function
	if field.TitleParams != nil {
		if field.TitleParams.Style != nil {
			addStyleParams(field.TitleParams.Style)
		}

	}
	if field.ValueParams != nil {
		if field.ValueParams.Style != nil {
			addStyleParams(field.ValueParams.Style)
		}
	}

	return styleMap
}

//func buildStyleMap(field model.FieldLabel) (styleMap map[string]interface{}) {
//	if field.ValueParams.FontColor != "" {
//		styleMap["font"] = map[string]interface{}{
//			"color": field.ValueParams.FontColor,
//		}
//	}
//
//	if field.TitleParams.FontColor != "" {
//		styleMap["font"] = map[string]interface{}{
//			"color": field.TitleParams.FontColor,
//		}
//	}
//
//	if field.ValueParams.BgColor != "" {
//		styleMap["fill"] = map[string]interface{}{
//			"type":    "pattern",
//			"color":   []string{field.ValueParams.BgColor},
//			"pattern": 1,
//		}
//	}
//
//	if field.TitleParams.BgColor != "" {
//		styleMap["fill"] = map[string]interface{}{
//			"type":    "pattern",
//			"color":   []string{field.TitleParams.BgColor},
//			"pattern": 1,
//		}
//	}
//
//	if field.ValueParams.Border != nil {
//		styleMap["border"] = map[string]interface{}{
//			"type":  "thin",
//			"color": field.ValueParams.Border,
//		}
//	}
//
//	if field.TitleParams.Border != nil {
//		styleMap["border"] = map[string]interface{}{
//			"type":  "thin",
//			"color": field.TitleParams.Border,
//		}
//	}
//
//	return styleMap
//}
