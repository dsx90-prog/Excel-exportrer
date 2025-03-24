package handler

import (
	"excelExporter/model"
	"excelExporter/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

// GenerateExcel обработчик для генерации Excel-файла
// curl --location 'http://localhost:8090/generate-excel' \
// --header 'Content-Type: application/json' \
//
//	--data '{
//	 "apiUrl": "http://localhost/v1/admin/merchant-contacts",
//	 "authToken": "eyJ0eXAiOi...",
//	 "fieldLabels": {
//	   "post": {
//	       "title": "Должность",
//	       "titleParams": {
//	           "style": {
//	               "fontColor": "000000",
//	               "bgColor": "hhhhhh",
//	               "border": "000000"
//	           }
//	       },
//	       "valueParams": {
//	           "style": {
//	               "fontColor": "hhhhhh",
//	               "bgColor": "000000",
//	               "border": "000000"
//	           }
//	       }
//	   },
//	   "fullName": {
//	       "title": "ФИО",
//	       "titleParams": {
//	           "style": {
//	               "border": "000000"
//	           }
//	       }
//	   },
//	   "phone": {
//	       "title": "Телефон"
//	   },
//	   "createdAt.date": {
//	       "title": "Дата создания"
//	   }
//	 }
//	}'
func GenerateExcel(c *gin.Context) {
	var req model.RequestData
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.AuthToken == "" {
		req.AuthToken = c.GetHeader("Authorization")
	}

	convertedFieldLabels := make(map[string]model.FieldLabel)
	for key, value := range req.FieldLabels {
		convertedFieldLabels[key] = value
	}

	data, fileName, err := service.GenerateExcelFile(req.APIUrl, req.AuthToken, convertedFieldLabels)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create file"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/octet-stream", data)
}
