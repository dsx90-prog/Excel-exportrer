package excel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"excelExporter/model"
	"github.com/xuri/excelize/v2"
)

// hashStruct хеширует структуру
func hashStruct(data interface{}) (string, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:]), nil
}

func createStyle(params model.Style) excelize.Style {
	style := excelize.Style{}

	isNewStyle := false

	if params.Font != nil {
		font := params.Font
		style.Font = &excelize.Font{
			Color:     *font.Color,
			Underline: font.Underline,
			Size:      font.Size,
			Bold:      font.Bold,
			Italic:    font.Italic,
			Strike:    font.Strike,
		}
		isNewStyle = true
	}

	if params.Alignment != nil {
		alignment := params.Alignment
		style.Alignment = &excelize.Alignment{
			Horizontal:      alignment.Horizontal,
			Indent:          alignment.Indent,
			JustifyLastLine: alignment.JustifyLastLine,
			ReadingOrder:    alignment.ReadingOrder,
			RelativeIndent:  alignment.RelativeIndent,
			ShrinkToFit:     alignment.ShrinkToFit,
			TextRotation:    alignment.TextRotation,
			Vertical:        alignment.Vertical,
			WrapText:        alignment.WrapText,
		}
		isNewStyle = true
	}

	if params.BorderColor != "" {
		style.Border = []excelize.Border{
			{Type: "thin", Color: params.BorderColor},
		}
		isNewStyle = true
	}

	if params.BgColor != "" {
		style.Fill = excelize.Fill{
			Pattern: 1,
			Type:    "pattern",
			Color:   []string{params.BgColor},
		}
		isNewStyle = true
	}

	// Проверяем, есть ли изменения в стиле
	if isNewStyle == false {
		return excelize.Style{}
	}

	return style
}
