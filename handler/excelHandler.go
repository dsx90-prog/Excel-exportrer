package handler

import (
	"excelExporter/model"
	"excelExporter/service/excel"
	"excelExporter/service/parser"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

// GenerateExcel обработчик для генерации Excel-файла
func GenerateExcel(c *gin.Context) {
	var req model.RequestData
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, fileName, err := excel.GenerateFile(c, req)
	if err != nil {
		switch err.(type) {
		case parser.InvalidArgumentError:
			c.JSON(
				http.StatusBadRequest,
				gin.H{"error": err.Error()},
			)
		case parser.InvalidCellDataError:
			c.JSON(
				http.StatusBadRequest,
				gin.H{"error": err.Error()},
			)
		default:
			c.JSON(
				http.StatusInternalServerError,
				gin.H{"error": fmt.Sprintf("Failed to create file %s", err)},
			)
		}
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/octet-stream", data)
}
