package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"excelExporter/handler"
	"excelExporter/model"
	service "excelExporter/service"
)

type errorMockGenerator struct {
	mock.Mock
}

func (m *errorMockGenerator) GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	args := m.Called(ctx, sheets)
	return args.Get(0).([]byte), args.String(1), args.Error(2)
}

type errorMockSaver struct {
	mock.Mock
}

func (m *errorMockSaver) Save(fileName string, fileBytes []byte) (map[string]string, error) {
	args := m.Called(fileName, fileBytes)
	return args.Get(0).(map[string]string), args.Error(1)
}

func TestExcelHandler_ErrorScenarios(t *testing.T) {
	// Настройка тестового окружения
	mockGen := new(errorMockGenerator)
	mockSave := new(errorMockSaver)

	h := &handler.ExcelHandler{
		ExcelService: service.NewExcelService(mockGen, mockSave, nil),
	}

	tests := []struct {
		name           string
		setupMocks     func()
		reqBody        interface{}
		expectedStatus int
	}{
		{
			name: "Error generating file",
			setupMocks: func() {
				mockGen.On("GenerateFile", mock.Anything, mock.Anything).
					Return([]byte{}, "", errors.New("generation error"))
			},
			reqBody: map[string]interface{}{
				"structure": []map[string]interface{}{{
					"title": "Test",
					"table": map[string]interface{}{"A1": map[string]interface{}{"value": "Test"}},
				}},
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name: "Error saving file",
			setupMocks: func() {
				mockGen.On("GenerateFile", mock.Anything, mock.Anything).
					Return([]byte("test"), "test.xlsx", nil)
				mockSave.On("Save", "test.xlsx", []byte("test")).
					Return(map[string]string{}, errors.New("save error"))
			},
			reqBody: map[string]interface{}{
				"save": map[string]bool{"local": true},
				"structure": []map[string]interface{}{{
					"title": "Test",
					"table": map[string]interface{}{"A1": map[string]interface{}{"value": "Test"}},
				}},
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "Invalid JSON",
			setupMocks:     func() {},
			reqBody:        "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Сброс моков
			mockGen.ExpectedCalls = nil
			mockSave.ExpectedCalls = nil

			if tt.setupMocks != nil {
				tt.setupMocks()
			}

			// Создание тестового контекста
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			// Установка тела запроса
			var reqBody []byte
			switch v := tt.reqBody.(type) {
			case string:
				reqBody = []byte(v)
			default:
				reqBody, _ = json.Marshal(v)
			}

			c.Request = httptest.NewRequest("POST", "/generate", bytes.NewBuffer(reqBody))
			c.Request.Header.Set("Content-Type", "application/json")

			// Вызов обработчика
			h.GenerateExcel(c)

			// Проверка результата
			assert.Equal(t, tt.expectedStatus, w.Code)

			// Проверка вызовов моков
			mockGen.AssertExpectations(t)
			mockSave.AssertExpectations(t)
		})
	}
}

func TestFetchDataFromAPI_Error(t *testing.T) {
	// Настройка тестового окружения
	h := &handler.ExcelHandler{
		ExcelService: service.NewExcelService(nil, nil, nil),
	}

	// Создание тестового контекста
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Вызов метода с nil API клиентом
	// Используем рефлексию для вызова неэкспортируемого метода
	method := reflect.ValueOf(h).MethodByName("fetchDataFromAPI")
	args := []reflect.Value{
		reflect.ValueOf(c),
		reflect.ValueOf(&model.APIConfig{}),
	}
	results := method.Call(args)

	// Проверка результата
	assert.True(t, results[0].IsNil() == false) // Проверяем, что вернулась ошибка
	if len(results) > 0 && !results[0].IsNil() {
		err := results[0].Interface().(error)
		assert.Contains(t, err.Error(), "API client is not initialized")
	}
}
