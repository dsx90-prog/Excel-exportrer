package handler

import (
	"excelExporter/model"
	"excelExporter/service/excel"
	"github.com/gin-gonic/gin"
	"net/http"
	"reflect"
)

// GenerateExcel обработчик для генерации Excel-файла
func GenerateExcel(c *gin.Context) {
	var req model.RequestData
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Создаём массив возможных типов
	modelTypes := []reflect.Type{
		reflect.TypeOf(model.Table{}),
		reflect.TypeOf(model.ApiTable{}),
		reflect.TypeOf(model.Cell{}),
	}

	data, fileName, err := excel.GenerateExcelFile(req, modelTypes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create file"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/octet-stream", data)
}
