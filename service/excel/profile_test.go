package excel

import (
	"excelExporter/model"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestProfileGeneration(t *testing.T) {
	// Create a simple test sheet with one cell
	testSheets := []model.Sheet{
		{
			Title: "Test Sheet",
			Table: map[string]model.Cell{
				"A1": {
					Value: stringPtr("Test Value"),
				},
			},
		},
	}

	// Create test Gin context
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)

	// Run the test multiple times to get good profiling data
	for i := 0; i < 1000; i++ {
		generator := NewExcelGenerator(1)
		_, _, err := generator.GenerateFile(c, testSheets)
		if err != nil {
			t.Fatalf("Error generating Excel file: %v", err)
		}
		generator.Close()
	}
}

// Helper function to get a string pointer
func stringPtr(s string) *string {
	return &s
}
