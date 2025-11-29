package api

// APIResponse структура для парсинга JSON-ответа
type APIResponse struct {
	Results    []map[string]interface{} `json:"results"`
	Page       int                      `json:"currPage"`
	TotalPages int                      `json:"pages"`
	TotalCount int                      `json:"totalCount"`
}
