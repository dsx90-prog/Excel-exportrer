package handler

import (
	"excelExporter/model"
	"excelExporter/service"
	"excelExporter/service/excel"
	"excelExporter/validators"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"net/http"
)

// GenerateExcel обработчик для генерации Excel-файла
func GenerateExcel(c *gin.Context) {
	var req model.RequestData
	if err := c.ShouldBindJSON(&req); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			errorsMap := make(map[string]string)
			for _, fieldErr := range validationErrors {
				path := validators.ResolveJSONPath(fieldErr.StructNamespace(), req)
				errorsMap[path] = validators.CustomErrorMessage(fieldErr)
			}

			c.JSON(http.StatusBadRequest, gin.H{"errors": errorsMap})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fileBytes, fileName, err := excel.GenerateFile(c, req.Structure)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
	}

	paths, err := service.Save(fileName, fileBytes, req.Save)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
	}

	if paths != nil {
		c.JSON(http.StatusOK, gin.H{"paths": paths})
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/octet-stream", fileBytes)
}
