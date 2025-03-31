package excel

import (
	"excelExporter/model"
	"excelExporter/service/api"
	"github.com/gin-gonic/gin"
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
