package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"excelExporter/model"
	"excelExporter/service"
)

// errorMockGenerator - мок для генератора Excel
type errorMockGenerator struct {
	mock.Mock
}

func (m *errorMockGenerator) GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	args := m.Called(ctx, sheets)
	return args.Get(0).([]byte), args.String(1), args.Error(2)
}

// errorMockSaver - мок для сохранения файлов
type errorMockSaver struct {
	mock.Mock
}

func (m *errorMockSaver) Save(fileName string, fileBytes []byte) (map[string]string, error) {
	args := m.Called(fileName, fileBytes)
	return args.Get(0).(map[string]string), args.Error(1)
}

// errorMockAPIClient - мок для API клиента
type errorMockAPIClient struct {
	mock.Mock
}

func (m *errorMockAPIClient) FetchData(callback func(data []map[string]interface{})) error {
	args := m.Called(callback)
	return args.Error(0)
}

// setupTestHandler создает тестовый обработчик с моками
func setupTestHandler() (*ExcelHandler, *errorMockGenerator, *errorMockSaver, *errorMockAPIClient) {
	gen := &errorMockGenerator{}
	saver := &errorMockSaver{}
	apiClient := &errorMockAPIClient{}

	handler := &ExcelHandler{
		ExcelService: service.NewExcelService(gen, saver, apiClient),
		validator:    validator.New(),
	}

	return handler, gen, saver, apiClient
}

func TestGenerateExcel_InvalidJSON(t *testing.T) {
	// Настраиваем тест
	handler, _, _, _ := setupTestHandler()

	// Создаем тестовый запрос с невалидным JSON
	reqBody := `invalid json`
	req, _ := http.NewRequest("POST", "/generate", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// Создаем тестовый контекст
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Вызываем обработчик
	handler.GenerateExcel(c)

	// Проверяем ответ
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Contains(t, resp["error"], "invalid character")
}

func TestGenerateExcel_GenerationError(t *testing.T) {
	// Настраиваем тест с моками
	handler, mockGen, mockSaver, _ := setupTestHandler()

	// Настраиваем ожидания для моков
	expectedError := errors.New("generation error")
	mockGen.On("GenerateFile", mock.Anything, mock.Anything).
		Return([]byte{}, "", expectedError)

	// Настраиваем валидный запрос
	reqBody := `{"structure":[{"title":"Test","table":{}}],"save":{"local":true}}`
	req, _ := http.NewRequest("POST", "/generate", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// Создаем тестовый контекст
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Вызываем обработчик
	handler.GenerateExcel(c)

	// Проверяем ответ
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Contains(t, resp["error"], "Failed to generate Excel file")

	// Проверяем, что моки были вызваны как ожидалось
	mockGen.AssertExpectations(t)
	mockSaver.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func TestFetchDataFromAPI_Error(t *testing.T) {
	// Настраиваем тест с моками
	handler, mockGen, mockSaver, mockAPI := setupTestHandler()

	// Настраиваем ожидания для моков
	expectedError := errors.New("API error")
	mockAPI.On("FetchData", mock.AnythingOfType("func([]map[string]interface {})")).
		Return(expectedError)

	// Настраиваем мок для успешной генерации файла
	mockGen.On("GenerateFile", mock.Anything, mock.Anything).
		Return([]byte("test"), "test.xlsx", nil)

	// Настраиваем мок для успешного сохранения файла
	mockSaver.On("Save", "test.xlsx", []byte("test")).
		Return(map[string]string{"local": "/path/to/file"}, nil)

	// Настраиваем запрос с конфигурацией API
	reqBody := `{
		"name": "test",
		"structure": [
			{
				"title": "Test Sheet",
				"table": {}
			}
		],
		"apiConfig": {
			"url": "https://example.com/api",
			"method": "GET"
		},
		"save": {
			"local": true
		}
	}`

	req, _ := http.NewRequest("POST", "/generate", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// Создаем тестовый контекст
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Вызываем обработчик
	handler.GenerateExcel(c)

	// Проверяем ответ
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	// Проверяем сообщение об ошибке
	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Contains(t, resp["error"], "Failed to fetch data from API")

	// Проверяем, что мок API был вызван
	mockAPI.AssertExpectations(t)
	// GenerateFile и Save не должны были быть вызваны из-за ошибки API
	mockGen.AssertNotCalled(t, "GenerateFile", mock.Anything, mock.Anything)
	mockSaver.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}
