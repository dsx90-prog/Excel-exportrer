package model

import (
	"excelExporter/validators"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("hexColor", validators.HexColorValidator)
	}
}

type Style struct {
	Font      *Font      `json:"font,omitempty"` // шрифт
	Alignment *Alignment `json:"alignment,omitempty"`

	BgColor       string  `json:"bgColor,omitempty" binding:"hexColor"` // Фон ячейки
	Width         float64 `json:"width,omitempty"`
	Height        float64 `json:"height,omitempty"`
	Align         string  `json:"align,omitempty"`                          // Выравнивание текста
	VerticalAlign string  `json:"verticalAlign,omitempty"`                  // Выравнивание текста
	BorderColor   string  `json:"borderColor,omitempty" binding:"hexColor"` // Границы
}

type Font struct {
	Bold         bool    `json:"bold,omitempty"`
	Italic       bool    `json:"italic,omitempty"`
	Underline    string  `json:"underline,omitempty"`
	Family       string  `json:"family,omitempty"`
	Size         float64 `json:"size,omitempty"`
	Strike       bool    `json:"strike,omitempty"`
	Color        *string `json:"color,omitempty" binding:"hexColor"`
	ColorIndexed int     `json:"colorIndexed,omitempty"`
	ColorTheme   *int    `json:"colorTheme,omitempty"`
	ColorTint    float64 `json:"colorTint,omitempty"`
	VertAlign    string  `json:"verticalAlign,omitempty"`
}

// Alignment directly maps the alignment settings of the cells.
type Alignment struct {
	Horizontal      string `json:"horizontal,omitempty"`
	Indent          int    `json:"indent,omitempty"`
	JustifyLastLine bool   `json:"justifyLastLine,omitempty"`
	ReadingOrder    uint64 `json:"readingOrder,omitempty"`
	RelativeIndent  int    `json:"relativeIndent,omitempty"`
	ShrinkToFit     bool   `json:"shrinkToFit,omitempty"`
	TextRotation    int    `json:"textRotation,omitempty"`
	Vertical        string `json:"vertical,omitempty"`
	WrapText        bool   `json:"wrapText,omitempty"`
}
