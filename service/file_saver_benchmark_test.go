package service

import (
	"bytes"
	"excelExporter/model"
	"testing"
)

// mockLocalSaver is a mock implementation of the LocalSaver interface for testing
type mockLocalSaver struct {
	saveFunc func(fileName string, fileBytes []byte) (string, error)
}

func (m *mockLocalSaver) Save(fileName string, fileBytes []byte) (string, error) {
	return m.saveFunc(fileName, fileBytes)
}

func BenchmarkFileSaver_Save(b *testing.B) {
	// Create a test file with some content
	testContent := bytes.Repeat([]byte("test content"), 1024*1024) // 1MB of test data
	tests := []struct {
		name        string
		fileSize    int
		saveOptions *model.Save
	}{
		{
			name:        "Small file with local save",
			fileSize:    1024, // 1KB
			saveOptions: &model.Save{Local: true},
		},
		{
			name:        "Medium file with local save",
			fileSize:    1024 * 1024, // 1MB
			saveOptions: &model.Save{Local: true},
		},
		{
			name:        "Large file with local save",
			fileSize:    10 * 1024 * 1024, // 10MB
			saveOptions: &model.Save{Local: true},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			// Create a test file with the specified size
			fileContent := make([]byte, tt.fileSize)
			copy(fileContent, testContent[:min(len(testContent), tt.fileSize)])

			// Create a mock local saver
			mockSaver := &mockLocalSaver{
				saveFunc: func(fileName string, fileBytes []byte) (string, error) {
					// Simulate file save operation
					return "/tmp/" + fileName, nil
				},
			}

			// Create a file saver with the mock
			fs := &fileSaver{
				localSaveEnabled: true,
				saveData:         tt.saveOptions,
				LocalSaver:       mockSaver,
			}

			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				_, err := fs.Save("test.xlsx", fileContent)
				if err != nil {
					b.Fatalf("Failed to save file: %v", err)
				}
			}
		})
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// BenchmarkFileSaver_ConcurrentSave tests concurrent file saving
func BenchmarkFileSaver_ConcurrentSave(b *testing.B) {
	// Create a test file with some content
	fileContent := bytes.Repeat([]byte("test content"), 1024*1024) // 1MB of test data

	// Create a mock local saver
	mockSaver := &mockLocalSaver{
		saveFunc: func(fileName string, fileBytes []byte) (string, error) {
			// Simulate file save operation with some delay
			return "/tmp/" + fileName, nil
		},
	}

	// Create a file saver with the mock
	fs := &fileSaver{
		localSaveEnabled: true,
		saveData:         &model.Save{Local: true},
		LocalSaver:       mockSaver,
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := fs.Save("concurrent_test.xlsx", fileContent)
			if err != nil {
				b.Fatalf("Failed to save file: %v", err)
			}
		}
	})
}
