package model

type StyleParams struct {
	Font      *Font      `json:"font,omitempty"` // шрифт
	Alignment *Alignment `json:"alignment,omitempty"`

	BgColor       string  `json:"bgColor,omitempty"` // Фон ячейки
	Width         float64 `json:"width,omitempty"`
	Height        float64 `json:"height,omitempty"`
	Align         string  `json:"align,omitempty"`         // Выравнивание текста
	VerticalAlign string  `json:"verticalAlign,omitempty"` // Выравнивание текста
	BorderColor   string  `json:"borderColor,omitempty"`   // Границы
}

type Font struct {
	Bold         bool    `json:"bold,omitempty"`
	Italic       bool    `json:"italic,omitempty"`
	Underline    string  `json:"underline,omitempty"`
	Family       string  `json:"family,omitempty"`
	Size         float64 `json:"size,omitempty"`
	Strike       bool    `json:"strike,omitempty"`
	Color        string  `json:"color,omitempty"`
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

func (t *StyleParams) Validation() (err error) {
	//re := regexp.MustCompile(`^#?[0-9A-Fa-f]{6}$`)
	//if t.FontColor != "" && re.MatchString(t.FontColor) == false {
	//	return errors.New(fmt.Sprintf("fontColor: %s", t.FontColor))
	//}
	//
	//if t.BgColor != "" && re.MatchString(t.BgColor) == false {
	//	return errors.New(fmt.Sprintf("bgColor: %s", t.FontColor))
	//}

	return nil
}

func (t *StyleParams) IsEmptyStruct() bool {
	return isEmptyStruct(t)
}
