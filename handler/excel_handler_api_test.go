package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"excelExporter/model"
	"excelExporter/service"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockExcelGenerator is a mock implementation of the FileGenerator interface
type testExcelGenerator struct {
	mock.Mock
}

func (m *testExcelGenerator) GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error) {
	args := m.Called(ctx, sheets)
	return args.Get(0).([]byte), args.String(1), args.Error(2)
}

// testAPIClient is a mock implementation of the APIClient interface for testing
type testAPIClient struct {
	mock.Mock
}

func (m *testAPIClient) FetchData(callback func(data []map[string]interface{})) error {
	args := m.Called(callback)
	if args.Get(0) != nil {
		callback(args.Get(0).([]map[string]interface{}))
	}
	return args.Error(1)
}

// testFileSaver is a mock implementation of the FileSaver interface for testing
type testFileSaver struct {
	mock.Mock
}

func (m *testFileSaver) Save(fileName string, fileBytes []byte) (map[string]string, error) {
	args := m.Called(fileName, fileBytes)
	return args.Get(0).(map[string]string), args.Error(1)
}

// Helper function to create string pointers
func stringPtr(s string) *string {
	return &s
}

// Helper function to create a test Gin context
func createTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/generate-excel", nil)
	c.Request.Header.Set("Content-Type", "application/json")
	return c, w
}

func TestExcelHandler_GenerateExcel_WithAPIData(t *testing.T) {
	// Setup test data
	testCases := []struct {
		name           string
		setupMocks     func(*testAPIClient, *testExcelGenerator, *testFileSaver)
		saveFile       bool
		expectedStatus int
		expectedError  string
	}{
		{
			name: "successful API data fetch with save",
			setupMocks: func(mockAPI *testAPIClient, mockGen *testExcelGenerator, mockSaver *testFileSaver) {
				// Setup API mock
				mockAPI.On("FetchData", mock.Anything).
					Return([]map[string]interface{}{
						{"id": 1, "name": "Test Product", "price": 99.99},
					}, nil)

				// Setup generator mock
				excelData := []byte("mock excel data")
				mockGen.On("GenerateFile", mock.Anything, mock.Anything).
					Return(excelData, "test.xlsx", nil)

				// Setup saver mock
				mockSaver.On("Save", "test.xlsx", excelData).
					Return(map[string]string{"local": "/path/to/file.xlsx"}, nil)
			},
			saveFile:       true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "successful API data fetch without save",
			setupMocks: func(mockAPI *testAPIClient, mockGen *testExcelGenerator, mockSaver *testFileSaver) {
				// Setup API mock
				mockAPI.On("FetchData", mock.Anything).
					Return([]map[string]interface{}{
						{"id": 1, "name": "Test Product", "price": 99.99},
					}, nil)

				// Setup generator mock
				excelData := []byte("mock excel data")
				mockGen.On("GenerateFile", mock.Anything, mock.Anything).
					Return(excelData, "test.xlsx", nil)
				// No save expectations as we're not saving
			},
			saveFile:       false,
			expectedStatus: http.StatusOK,
		},
		{
			name: "API returns error",
			setupMocks: func(mockAPI *testAPIClient, mockGen *testExcelGenerator, mockSaver *testFileSaver) {
				mockAPI.On("FetchData", mock.Anything).
					Return(nil, errors.New("API error"))
				// No generator or saver calls expected when API fails
			},
			saveFile:       false,
			expectedStatus: http.StatusInternalServerError,
			expectedError:  "Failed to fetch data from API",
		},
		{
			name: "empty API response with save",
			setupMocks: func(mockAPI *testAPIClient, mockGen *testExcelGenerator, mockSaver *testFileSaver) {
				mockAPI.On("FetchData", mock.Anything).
					Return([]map[string]interface{}{}, nil)

				// Setup generator mock for empty response
				excelData := []byte("mock empty excel data")
				mockGen.On("GenerateFile", mock.Anything, mock.Anything).
					Return(excelData, "test.xlsx", nil)

				// Setup saver mock
				mockSaver.On("Save", "test.xlsx", excelData).
					Return(map[string]string{"local": "/path/to/empty.xlsx"}, nil)
			},
			saveFile:       true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "empty API response without save",
			setupMocks: func(mockAPI *testAPIClient, mockGen *testExcelGenerator, mockSaver *testFileSaver) {
				mockAPI.On("FetchData", mock.Anything).
					Return([]map[string]interface{}{}, nil)

				// Setup generator mock for empty response
				excelData := []byte("mock empty excel data")
				mockGen.On("GenerateFile", mock.Anything, mock.Anything).
					Return(excelData, "test.xlsx", nil)
				// No save expectations as we're not saving
			},
			saveFile:       false,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup mocks
			mockAPI := &testAPIClient{}
			mockGen := &testExcelGenerator{}
			mockSaver := &testFileSaver{}

			// Configure test case specific mocks
			tc.setupMocks(mockAPI, mockGen, mockSaver)

			// Create handler with mocks
			handler := &ExcelHandler{
				ExcelService: service.NewExcelService(
					mockGen,
					mockSaver,
					mockAPI,
				),
			}

			// Create test request
			testRequest := model.RequestData{
				APIConfig: &model.APIConfig{
					URL:    "http://test-api.com/data",
					Method: "GET",
				},
				Structure: []model.Sheet{
					{
						Title: "Test Sheet",
						Table: map[string]model.Cell{
							"A1": {
								FieldMap: []model.Field{
									{Title: "ID", Attribute: stringPtr("id")},
									{Title: "Name", Attribute: stringPtr("name")},
								},
							},
						},
					},
				},
			}

			// Set Save field based on test case
			if tc.saveFile {
				testRequest.Save = &model.Save{
					Local: true,
				}
			}

			reqBody, _ := json.Marshal(testRequest)
			req := httptest.NewRequest("POST", "/generate-excel", bytes.NewReader(reqBody))
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()

			// Create test context
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Execute
			handler.GenerateExcel(c)

			// Verify
			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedError != "" {
				var response map[string]string
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"], tc.expectedError)
			}

			// Verify mocks
			mockAPI.AssertExpectations(t)
			mockGen.AssertExpectations(t)

			// Only assert saver expectations if we're saving the file
			if tc.saveFile {
				mockSaver.AssertExpectations(t)
			}
		})
	}
}

func TestExcelHandler_GenerateExcel_WithNestedAPIData(t *testing.T) {
	// Setup mocks
	mockAPI := &testAPIClient{}
	mockGen := &testExcelGenerator{}
	mockSaver := &testFileSaver{}

	// Mock API response with nested data
	nestedData := []map[string]interface{}{
		{
			"id":    1,
			"name":  "Test Product",
			"price": 99.99,
			"stock": map[string]interface{}{
				"quantity": 10,
				"location": "Warehouse A",
			},
		},
	}

	// Set up mock expectations
	mockAPI.On("FetchData", mock.Anything).Return(nestedData, nil)

	// Setup generator mock
	excelData := []byte("mock excel data with nested")
	mockGen.On("GenerateFile", mock.Anything, mock.Anything).
		Return(excelData, "nested_test.xlsx", nil)

	// Setup saver mock
	mockSaver.On("Save", "nested_test.xlsx", excelData).
		Return(map[string]string{"local": "/path/to/nested_test.xlsx"}, nil)

	// Create handler with mocks
	handler := &ExcelHandler{
		ExcelService: service.NewExcelService(
			mockGen,
			mockSaver,
			mockAPI,
		),
	}

	// Create test request with nested field mapping
	testRequest := model.RequestData{
		APIConfig: &model.APIConfig{
			URL:    "http://test-api.com/nested-data",
			Method: "GET",
		},
		Structure: []model.Sheet{
			{
				Title: "Nested Data",
				Table: map[string]model.Cell{
					"A1": {
						FieldMap: []model.Field{
							{Title: "ID", Attribute: stringPtr("id")},
							{Title: "Product Name", Attribute: stringPtr("name")},
							{Title: "Stock", Attribute: stringPtr("stock.quantity")},
						},
					},
				},
			},
		},
	}

	reqBody, _ := json.Marshal(testRequest)
	req := httptest.NewRequest("POST", "/generate-excel", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Execute
	handler.GenerateExcel(c)

	// Verify
	assert.Equal(t, http.StatusOK, w.Code)
	mockAPI.AssertExpectations(t)
}
