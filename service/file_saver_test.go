package service_test

import (
	"excelExporter/model"
	service "excelExporter/service"
	"excelExporter/validators"
	"testing"
)

type mockLocalSaver struct {
	saveFunc func(fileName string, data []byte) (string, error)
}

func (m *mockLocalSaver) Save(fileName string, data []byte) (string, error) {
	if m.saveFunc != nil {
		return m.saveFunc(fileName, data)
	}
	return "", nil
}

type mockGoogleDriveSaver struct {
	saveFunc  func(fileName string, data []byte) (string, error)
	shareFunc func(fileID string, permissions []model.Permission) error
}

func (m *mockGoogleDriveSaver) Save(fileName string, data []byte) (string, error) {
	if m.saveFunc != nil {
		return m.saveFunc(fileName, data)
	}
	return "file123", nil
}

func (m *mockGoogleDriveSaver) ShareFile(fileID string, permissions []model.Permission) error {
	if m.shareFunc != nil {
		return m.shareFunc(fileID, permissions)
	}
	return nil
}

func TestFileSaver_Save_Local(t *testing.T) {
	mockLocal := &mockLocalSaver{
		saveFunc: func(fileName string, data []byte) (string, error) {
			if fileName != "test.xlsx" {
				t.Errorf("Expected file name 'test.xlsx', got '%s'", fileName)
			}
			return "/tmp/test.xlsx", nil
		},
	}

	fs := service.NewFileSaver(service.FileSaverConfig{
		LocalSaver:       mockLocal,
		LocalSaveEnabled: true,
	})

	fs = fs.WithSaveOptions(model.Save{Local: true})

	result, err := fs.Save("test.xlsx", []byte("test data"))
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if path, ok := result["local"]; !ok || path != "/tmp/test.xlsx" {
		t.Errorf("Expected local path '/tmp/test.xlsx', got %v", result)
	}
}

func TestFileSaver_Save_GoogleDrive(t *testing.T) {
	mockGoogle := &mockGoogleDriveSaver{
		saveFunc: func(fileName string, data []byte) (string, error) {
			return "file123", nil
		},
		shareFunc: func(fileID string, permissions []model.Permission) error {
			if fileID != "file123" {
				t.Errorf("Expected fileID 'file123', got '%s'", fileID)
			}
			if len(permissions) != 1 || permissions[0].Email != "test@example.com" {
				t.Errorf("Unexpected permissions: %v", permissions)
			}
			return nil
		},
	}

	fs := service.NewFileSaver(service.FileSaverConfig{
		GoogleSaver:        mockGoogle,
		GoogleDriveEnabled: true,
	})

	permissions := validators.Permissions{
		"test@example.com": "writer",
	}

	fs = fs.WithSaveOptions(model.Save{
		GoogleDrive: &model.GoogleDrive{
			Permissions: &permissions,
		},
	})

	result, err := fs.Save("test.xlsx", []byte("test data"))
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if _, ok := result["googleDrive"]; !ok {
		t.Error("Expected Google Drive URL in results")
	}
}

func TestFileSaver_Save_ErrorHandling(t *testing.T) {
	tests := []struct {
		name        string
		config      service.FileSaverConfig
		saveOptions model.Save
		expectError bool
		expectedErr string
	}{
		{
			name: "No savers enabled",
			config: service.FileSaverConfig{
				LocalSaveEnabled:   false,
				GoogleDriveEnabled: false,
			},
			saveOptions: model.Save{Local: true},
			expectError: false, // No error expected, just no saving happens
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := service.NewFileSaver(tt.config)
			fs = fs.WithSaveOptions(tt.saveOptions)

			_, err := fs.Save("test.xlsx", []byte("test data"))
			if tt.expectError {
				if err == nil || err.Error() != tt.expectedErr {
					t.Errorf("Expected error '%s', got %v", tt.expectedErr, err)
				}
			} else if err != nil {
				t.Errorf("Expected no error, got %v", err)
			}
		})
	}
}
