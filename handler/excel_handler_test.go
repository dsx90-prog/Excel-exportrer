package handler_test

import (
	"bytes"
	"encoding/json"
	"excelExporter/handler"
	"excelExporter/model"
	service "excelExporter/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockGenerator struct {
	mock.Mock
}

func (m *mockGenerator) GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	args := m.Called(ctx, sheets)
	return args.Get(0).([]byte), args.String(1), args.Error(2)
}

type mockSaver struct {
	mock.Mock
}

func (m *mockSaver) Save(fileName string, fileBytes []byte) (map[string]string, error) {
	args := m.Called(fileName, fileBytes)
	return args.Get(0).(map[string]string), args.Error(1)
}

func TestExcelHandler_GenerateExcel(t *testing.T) {
	// Setup
	mockGen := new(mockGenerator)
	mockSave := new(mockSaver)

	h := &handler.ExcelHandler{
		ExcelService: service.NewExcelService(mockGen, mockSave, nil),
	}

	tests := []struct {
		name           string
		setupMocks     func()
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name: "Success with file download",
			setupMocks: func() {
				mockGen.On("GenerateFile", mock.Anything, mock.Anything).
					Return([]byte("test data"), "test.xlsx", nil)
			},
			requestBody: map[string]interface{}{
				"structure": []map[string]interface{}{
					{
						"title": "Test Sheet",
						"table": map[string]interface{}{
							"A1": map[string]interface{}{"value": "Test"},
						},
					},
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Success with file save",
			setupMocks: func() {
				mockGen.On("GenerateFile", mock.Anything, mock.Anything).
					Return([]byte("test data"), "test.xlsx", nil)
				mockSave.On("Save", "test.xlsx", []byte("test data")).
					Return(map[string]string{"local": "/path/to/file.xlsx"}, nil)
			},
			requestBody: map[string]interface{}{
				"save": map[string]bool{"local": true},
				"structure": []map[string]interface{}{
					{
						"title": "Test Sheet",
						"table": map[string]interface{}{
							"A1": map[string]interface{}{"value": "Test"},
						},
					},
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid request body",
			setupMocks:     func() {},
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mocks
			mockGen.ExpectedCalls = nil
			mockSave.ExpectedCalls = nil

			if tt.setupMocks != nil {
				tt.setupMocks()
			}

			// Create a response recorder
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			// Create request body
			var reqBody []byte
			switch v := tt.requestBody.(type) {
			case string:
				reqBody = []byte(v)
			default:
				reqBody, _ = json.Marshal(v)
			}

			// Set up request
			c.Request = httptest.NewRequest("POST", "/generate", bytes.NewBuffer(reqBody))
			c.Request.Header.Set("Content-Type", "application/json")

			// Call handler
			h.GenerateExcel(c)

			// Assert status code
			assert.Equal(t, tt.expectedStatus, w.Code)

			// Verify all expected methods were called
			mockGen.AssertExpectations(t)
			mockSave.AssertExpectations(t)
		})
	}
}
