package handler

import (
	//"encoding/json"
	"excelExporter/model"
	"excelExporter/service"
	"github.com/gin-gonic/gin"
	"github.com/mitchellh/mapstructure"
	"net/http"
	"reflect"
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

	convertedFieldForStructure := make(map[string]model.BaseFields)
	// Создаём массив возможных типов
	// Список типов вместо указателей
	modelTypes := []reflect.Type{
		reflect.TypeOf(model.Table{}),
		reflect.TypeOf(model.ApiTable{}),
		reflect.TypeOf(model.Cell{}),
	}
	for key, value := range req.Table {
		if result, isValid := tryParse(value.(map[string]interface{}), modelTypes...); isValid {
			convertedFieldForStructure[key] = result
		}
	}

	data, fileName, err := service.GenerateExcelFile(convertedFieldForStructure)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create file"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/octet-stream", data)
}

// Универсальная функция для валидации по нескольким типам
//func tryParse(data interface{}, models ...interface{}) (interface{}, bool) {
//	for _, m := range models {
//		return isValidTable(data, &m)
//	}
//	return nil, false
//}

// Универсальная функция для валидации данных
//
//	func tryParse(data interface{}, modelTypes ...reflect.Type) (interface{}, bool) {
//		for _, modelType := range modelTypes {
//			newModel := reflect.New(modelType).Interface() // Создаём новый экземпляр
//			return isValidTable(data, newModel)
//		}
//		return nil, false
//	}
func tryParse(data map[string]interface{}, modelTypes ...reflect.Type) (model.BaseFields, bool) {
	//for _, modelType := range modelTypes {
	//	newModel := reflect.New(modelType).Interface() // Создаём новый экземпляр
	//	if err := mapstructure.Decode(data, newModel); err == nil {
	//		return newModel, true
	//	}
	//}
	if data["value"] != nil {
		return isValidTable(data, &model.Cell{})
	}

	if data["apiUrl"] != nil {
		return isValidTable(data, &model.ApiTable{})
	}

	if data["fieldMap"] != nil {
		return isValidTable(data, &model.Table{})
	}

	return nil, false
}

// Универсальная функция для проверки данных и заполнения структуры
func isValidTable(data interface{}, model model.BaseFields) (model.BaseFields, bool) {
	if model == nil {
		return nil, false
	}

	err := mapstructure.Decode(data, model)
	if err != nil {
		return nil, false
	}

	// Возвращаем разыменованный указатель
	return model, true
}
