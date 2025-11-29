package excel

import (
	"excelExporter/model"
	"excelExporter/service/api"
	"github.com/gin-gonic/gin"
	"strings"
)

func writeDataFromApi(
	ctx *gin.Context,
	params model.ApiConfig,
	call func(data []map[string]interface{}),
	apiResponse api.APIResponse,
) error {
	r := api.NewRequest(ctx, params)
	return r.FetchDataWithPagination(call, apiResponse)
}

// extractNestedField рекурсивно извлекает вложенные поля по указанному пути
func extractNestedField(data map[string]interface{}, path string) (interface{}, bool) {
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
