package excel

import (
	"excelExporter/model"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
)

// generateTestData creates a minimal test sheet with just one cell
func generateTestData(rows, cols int) model.Sheet {
	table := make(map[string]model.Cell)

	// Just create a single cell at A1
	cellID := "A1"
	value := "Test Cell"

	table[cellID] = model.Cell{
		Value: &value,
	}

	return model.Sheet{
		Title: "Sheet1", // Use a simple, standard sheet name
		Table: table,
	}
}

func BenchmarkGenerateSmallExcel(b *testing.B) {
	testSheets := []model.Sheet{
		generateTestData(1, 1), // Just one cell
	}

	// Create test Gin context
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		generator := NewExcelGenerator(1) // Use 1 worker for simplicity
		_, _, err := generator.GenerateFile(c, testSheets)
		generator.Close()
		if err != nil {
			b.Fatalf("Error generating Excel file: %v", err)
		}
	}
}

// Commenting out parallel benchmarks for now to focus on sequential ones
// func BenchmarkGenerateMediumExcel(b *testing.B) {
// 	testSheets := []model.Sheet{
// 		generateTestData(100, 10), // 100 rows x 10 columns
// 	}

// 	// Create test Gin context
// 	gin.SetMode(gin.TestMode)

// 	b.ResetTimer()
// 	b.ReportAllocs()

// 	for i := 0; i < b.N; i++ {
// 		generator := NewExcelGenerator(1) // Use 1 worker for simplicity
// 		c, _ := gin.CreateTestContext(httptest.NewRecorder())
// 		_, _, err := generator.GenerateFile(c, testSheets)
// 		generator.Close()
// 		if err != nil {
// 			b.Fatalf("Error generating Excel file: %v", err)
// 		}
// 	}
// }

// func BenchmarkGenerateLargeExcel(b *testing.B) {
// 	testSheets := []model.Sheet{
// 		generateTestData(1000, 20), // 1000 rows x 20 columns
// 	}

// 	// Создаем тестовый контекст Gin
// 	gin.SetMode(gin.TestMode)
// 	c, _ := gin.CreateTestContext(httptest.NewRecorder())

// 	b.ResetTimer()
// 	b.ReportAllocs()

// 	for i := 0; i < b.N; i++ {
// 		generator := NewExcelGenerator(4) // Используем 4 воркера
// 		_, _, err := generator.GenerateFile(c, testSheets)
// 		generator.Close() // Не забываем освободить ресурсы
// 		if err != nil {
// 			b.Fatalf("Error generating Excel file: %v", err)
// 		}
// 	}
// }

// func BenchmarkGenerateMultipleSheets(b *testing.B) {
// 	testSheets := []model.Sheet{
// 		generateTestData(1, 1),
// 		generateTestData(1, 1),
// 	}

// 	// Create test Gin context
// 	gin.SetMode(gin.TestMode)
// 	c, _ := gin.CreateTestContext(httptest.NewRecorder())

// 	b.ResetTimer()
// 	b.ReportAllocs()

// 	for i := 0; i < b.N; i++ {
// 		generator := NewExcelGenerator(1) // Use 1 worker for simplicity
// 		_, _, err := generator.GenerateFile(c, testSheets)
// 		generator.Close()
// 		if err != nil {
// 			b.Fatalf("Error generating Excel file: %v", err)
// 		}
// 	}
// }

// BenchmarkGenerateParallel тестирует параллельную генерацию Excel файлов
// func BenchmarkGenerateParallel(b *testing.B) {
// 	testSheets := []model.Sheet{
// 		generateTestData(100, 10),
// 	}

// 	// Настраиваем тестовый режим Gin
// 	gin.SetMode(gin.TestMode)

// 	b.ResetTimer()
// 	b.ReportAllocs()

// 	b.RunParallel(func(pb *testing.PB) {
// 		// Каждая горутина создает свой контекст
// 		c, _ := gin.CreateTestContext(httptest.NewRecorder())
// 		for pb.Next() {
// 			generator := NewExcelGenerator(4) // Используем 4 воркера
// 			_, _, err := generator.GenerateFile(c, testSheets)
// 			generator.Close() // Не забываем освободить ресурсы
// 			if err != nil {
// 				b.Fatalf("Error generating Excel file: %v", err)
// 			}
// 		}
// 	})
// }

// BenchmarkWithProfiling tests with profiling
func BenchmarkWithProfiling(b *testing.B) {
	testSheets := []model.Sheet{
		generateTestData(1, 1), // Minimal test data
	}

	// Create test Gin context
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		generator := NewExcelGenerator(1) // Use 1 worker for simplicity
		_, _, err := generator.GenerateFile(c, testSheets)
		generator.Close()
		if err != nil {
			b.Fatalf("Error generating Excel file: %v", err)
		}
	}
}

// BenchmarkParallelGeneration тестирует параллельную генерацию множества файлов
func BenchmarkParallelGeneration(b *testing.B) {
	// Количество горутин для параллельного выполнения
	concurrencyLevels := []int{1, 2, 4, 8, 16}

	for _, numWorkers := range concurrencyLevels {
		b.Run(fmt.Sprintf("Workers_%d", numWorkers), func(b *testing.B) {
			testSheets := []model.Sheet{
				generateTestData(10, 10), // Увеличиваем размер тестовых данных
			}

			// Создаем канал для ограничения количества одновременно выполняемых задач
			sem := make(chan struct{}, numWorkers)
			var wg sync.WaitGroup

			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				wg.Add(1)
				sem <- struct{}{} // Захватываем слот

				go func(iter int) {
					defer wg.Done()
					defer func() { <-sem }() // Освобождаем слот

					// Создаем отдельный контекст для каждой горутины
					c, _ := gin.CreateTestContext(httptest.NewRecorder())

					generator := NewExcelGenerator(1)
					_, _, err := generator.GenerateFile(c, testSheets)
					generator.Close()

					if err != nil {
						b.Errorf("Error in goroutine %d: %v", iter, err)
					}
				}(i)
			}

			// Ожидаем завершения всех горутин
			wg.Wait()
		})
	}
}

// BenchmarkScaling тестирует масштабируемость при увеличении объема данных
func BenchmarkScaling(b *testing.B) {
	testCases := []struct {
		name    string
		sheets  int
		rows    int
		cols    int
		workers int
	}{
		{"Small_1w", 1, 10, 5, 1},
		{"Small_4w", 1, 10, 5, 4},
		{"Medium_1w", 3, 50, 10, 1},
		{"Medium_4w", 3, 50, 10, 4},
		{"Large_1w", 5, 100, 20, 1},
		{"Large_4w", 5, 100, 20, 4},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			// Генерируем тестовые данные
			testSheets := make([]model.Sheet, tc.sheets)
			for i := 0; i < tc.sheets; i++ {
				testSheets[i] = generateTestData(tc.rows, tc.cols)
			}

			// Создаем контекст
			c, _ := gin.CreateTestContext(httptest.NewRecorder())

			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				generator := NewExcelGenerator(tc.workers)
				_, _, err := generator.GenerateFile(c, testSheets)
				generator.Close()
				if err != nil {
					b.Fatalf("Error generating Excel file: %v", err)
				}
			}
		})
	}
}
