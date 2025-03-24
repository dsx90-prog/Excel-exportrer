package model

// RequestData структура запроса для генерации Excel
type RequestData struct {
	APIUrl      string                `json:"apiUrl" binding:"required"` // URL для получения данных
	AuthToken   string                `json:"authToken,omitempty"`
	FieldLabels map[string]FieldLabel `json:"fieldLabels" binding:"required"` // Карта перевода полей (например, "fullName": "ФИО")
}

type FieldLabel struct {
	Title       string  `json:"title"`
	TitleParams *Params `json:"titleParams,omitempty"`
	ValueParams *Params `json:"valueParams,omitempty"`
}

type Params struct {
	Style *StyleParams `json:"style,omitempty"`
}

type StyleParams struct {
	FontColor string `json:"fontColor,omitempty"`
	BgColor   string `json:"bgColor,omitempty"`
	//Border    []excelize.Border `json:"border,omitempty"`
	Width  float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`
}
