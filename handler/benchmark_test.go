package handler

import (
	"bytes"
	"encoding/json"
	"excelExporter/model"
	"excelExporter/service"
	"excelExporter/service/excel"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
)

// mockFileSaver is a mock implementation of the FileSaver interface for testing
type mockFileSaver struct {
	mock.Mock
}

func (m *mockFileSaver) Save(fileName string, fileBytes []byte) (map[string]string, error) {
	args := m.Called(fileName, fileBytes)
	return args.Get(0).(map[string]string), args.Error(1)
}

// mockAPIClient is a mock implementation of the APIClient interface for testing
type mockAPIClient struct {
	mock.Mock
}

func (m *mockAPIClient) FetchData(callback func(data []map[string]interface{})) error {
	args := m.Called(callback)
	if args.Get(0) != nil {
		callback(args.Get(0).([]map[string]interface{}))
	}
	return args.Error(1)
}

// testResponseWriter is a wrapper around httptest.ResponseRecorder that implements gin.ResponseWriter
type testResponseWriter struct {
	*httptest.ResponseRecorder
}

func (w *testResponseWriter) CloseNotify() <-chan bool {
	return make(chan bool)
}

func (w *testResponseWriter) Header() http.Header {
	return w.ResponseRecorder.Header()
}

func (w *testResponseWriter) Write(data []byte) (int, error) {
	return w.ResponseRecorder.Write(data)
}

func (w *testResponseWriter) WriteHeader(statusCode int) {
	w.ResponseRecorder.WriteHeader(statusCode)
}

func (w *testResponseWriter) WriteString(s string) (int, error) {
	return w.ResponseRecorder.WriteString(s)
}

func (w *testResponseWriter) Written() bool {
	return w.ResponseRecorder.Code > 0
}

func (w *testResponseWriter) WriteHeaderNow() {
	if !w.Written() {
		w.WriteHeader(http.StatusOK)
	}
}

// generateTestRequest creates a test request with sample data
func generateTestRequest() model.RequestData {
	id := "ID"
	name := "Name"
	value1 := "1"
	value2 := "Test User"

	return model.RequestData{
		Structure: []model.Sheet{
			{
				Title: "Test Sheet",
				Table: map[string]model.Cell{
					"A1": {Value: &id},
					"B1": {Value: &name},
					"A2": {Value: &value1},
					"B2": {Value: &value2},
				},
			},
		},
	}
}

func BenchmarkExcelHandler_GenerateExcel_Small(b *testing.B) {
	// Setup test data
	testRequest := generateTestRequest()

	// Create a mock file saver and API client
	mockSaver := &mockFileSaver{}
	mockAPIClient := &mockAPIClient{}

	// Create a new Excel handler with mocks
	generator := excel.NewExcelGenerator(4)
	excelService := service.NewExcelService(generator, mockSaver, mockAPIClient)
	handler := &ExcelHandler{
		ExcelService: excelService,
	}

	// Create a test HTTP request
	reqBody, _ := json.Marshal(testRequest)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/generate-excel", bytes.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Create a new Gin context with proper setup
		c, _ := gin.CreateTestContext(&testResponseWriter{ResponseRecorder: w})
		c.Request = req
		c.Writer.WriteHeaderNow()

		handler.GenerateExcel(c)

		if w.Code != http.StatusOK {
			b.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
		}
	}
}

func BenchmarkExcelHandler_GenerateExcel_WithAPIData(b *testing.B) {
	// Setup test data with API config
	testRequest := generateTestRequest()
	testRequest.APIConfig = &model.APIConfig{
		URL: "http://example.com/api/data",
	}

	// Create a mock file saver and API client
	mockSaver := &mockFileSaver{}
	mockAPIClient := &mockAPIClient{}

	// Create a new Excel handler with mocks
	generator := excel.NewExcelGenerator(4)
	excelService := service.NewExcelService(generator, mockSaver, mockAPIClient)
	handler := &ExcelHandler{
		ExcelService: excelService,
	}

	// Create a test HTTP request
	reqBody, _ := json.Marshal(testRequest)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/generate-excel", bytes.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Create a new Gin context with proper setup
		c, _ := gin.CreateTestContext(&testResponseWriter{ResponseRecorder: w})
		c.Request = req
		c.Writer.WriteHeaderNow()

		handler.GenerateExcel(c)

		if w.Code != http.StatusOK {
			b.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
		}
	}
}
