package excel

import (
	"excelExporter/model"
	"fmt"
	"testing"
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
	generator := NewExcelGenerator()
	testSheets := []model.Sheet{
		generateTestData(10, 5), // 10 rows x 5 columns
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, err := generator.GenerateFile(nil, testSheets)
		if err != nil {
			b.Fatalf("Failed to generate Excel: %v", err)
		}
	}
}

func BenchmarkGenerateMediumExcel(b *testing.B) {
	generator := NewExcelGenerator()
	testSheets := []model.Sheet{
		generateTestData(100, 10), // 100 rows x 10 columns
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, err := generator.GenerateFile(nil, testSheets)
		if err != nil {
			b.Fatalf("Failed to generate Excel: %v", err)
		}
	}
}

func BenchmarkGenerateLargeExcel(b *testing.B) {
	generator := NewExcelGenerator()
	testSheets := []model.Sheet{
		generateTestData(1000, 20), // 1000 rows x 20 columns
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, err := generator.GenerateFile(nil, testSheets)
		if err != nil {
			b.Fatalf("Failed to generate Excel: %v", err)
		}
	}
}

func BenchmarkGenerateMultipleSheets(b *testing.B) {
	generator := NewExcelGenerator()
	testSheets := []model.Sheet{
		generateTestData(100, 10),
		generateTestData(100, 10),
		generateTestData(100, 10),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, err := generator.GenerateFile(nil, testSheets)
		if err != nil {
			b.Fatalf("Failed to generate Excel: %v", err)
		}
	}
}
