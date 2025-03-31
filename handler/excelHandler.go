package handler

import (
	"excelExporter/model"
	"excelExporter/service"
	"excelExporter/service/excel"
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

	sheets, err := service.ParseRequestData(c, req.Structure)
	if err != nil {
		httpStatus := http.StatusInternalServerError
		errorMessage := fmt.Sprintf("Failed to create file: %s", err)

		switch err.(type) {
		case service.InvalidArgumentError, service.InvalidCellDataError:
			httpStatus = http.StatusBadRequest
			errorMessage = err.Error()
		}

		c.JSON(httpStatus, gin.H{"error": errorMessage})
		return
	}

	fileBytes, fileName, err := excel.GenerateFile(c, sheets)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
	}

	paths, err := service.Save(fileName, fileBytes, req.Save)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
	}

	if paths != nil {
		c.JSON(http.StatusOK, paths)
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/octet-stream", fileBytes)
}
