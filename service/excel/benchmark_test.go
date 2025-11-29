package excel

import (
	"excelExporter/model"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// generateTestData creates a test sheet with the specified number of rows and columns
func generateTestData(rows, cols int) model.Sheet {
	table := make(map[string]model.Cell)

	// Create a table with the specified number of rows and columns
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			cellID := fmt.Sprintf("%c%d", 'A'+col, row+1)
			value := fmt.Sprintf("Test %d-%d", row, col)
			table[cellID] = model.Cell{
				Value: &value,
			}
		}
	}

	return model.Sheet{
		Title: "Test Sheet",
		Table: table,
	}
}

func BenchmarkGenerateSmallExcel(b *testing.B) {
	testSheets := []model.Sheet{
		generateTestData(10, 5), // 10 rows x 5 columns
	}

	// Создаем тестовый контекст Gin
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		generator := NewExcelGenerator()
		_, _, err := generator.GenerateFile(c, testSheets)
		if err != nil {
			b.Fatalf("Error generating Excel file: %v", err)
		}
	}
}

func BenchmarkGenerateMediumExcel(b *testing.B) {
	testSheets := []model.Sheet{
		generateTestData(100, 10), // 100 rows x 10 columns
	}

	// Создаем тестовый контекст Gin
	gin.SetMode(gin.TestMode)

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		for pb.Next() {
			generator := NewExcelGenerator()
			_, _, err := generator.GenerateFile(c, testSheets)
			if err != nil {
				b.Fatalf("Error generating Excel file: %v", err)
			}
		}
	})
}

func BenchmarkGenerateLargeExcel(b *testing.B) {
	testSheets := []model.Sheet{
		generateTestData(1000, 20), // 1000 rows x 20 columns
	}

	// Создаем тестовый контекст Gin
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		generator := NewExcelGenerator()
		_, _, err := generator.GenerateFile(c, testSheets)
		if err != nil {
			b.Fatalf("Error generating Excel file: %v", err)
		}
	}
}

func BenchmarkGenerateMultipleSheets(b *testing.B) {
	testSheets := []model.Sheet{
		generateTestData(100, 10),
		generateTestData(200, 5),
		generateTestData(50, 20),
	}

	// Создаем тестовый контекст Gin
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		generator := NewExcelGenerator()
		_, _, err := generator.GenerateFile(c, testSheets)
		if err != nil {
			b.Fatalf("Error generating Excel file: %v", err)
		}
	}
}

// BenchmarkGenerateParallel тестирует параллельную генерацию Excel файлов
func BenchmarkGenerateParallel(b *testing.B) {
	testSheets := []model.Sheet{
		generateTestData(100, 10),
	}

	// Настраиваем тестовый режим Gin
	gin.SetMode(gin.TestMode)

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		// Каждая горутина создает свой контекст
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		for pb.Next() {
			generator := NewExcelGenerator()
			_, _, err := generator.GenerateFile(c, testSheets)
			if err != nil {
				b.Fatalf("Error generating Excel file: %v", err)
			}
		}
	})
}
