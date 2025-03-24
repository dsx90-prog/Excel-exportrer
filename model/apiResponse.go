package model

// APIResponse структура для парсинга JSON-ответа
type APIResponse struct {
	Results    []map[string]interface{} `json:"results"`
	Page       int                      `json:"page"`
	TotalPages int                      `json:"totalPages"`
	TotalCount int                      `json:"totalCount"`
}
