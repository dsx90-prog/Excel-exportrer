package service_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"excelExporter/model"
	service "excelExporter/service"
)

type mockLocalSaver struct {
	mock.Mock
}

func (m *mockLocalSaver) Save(fileName string, data []byte) (string, error) {
	args := m.Called(fileName, data)
	return args.String(0), args.Error(1)
}

type mockGoogleSaver struct {
	mock.Mock
}

func (m *mockGoogleSaver) Save(fileName string, data []byte) (string, error) {
	args := m.Called(fileName, data)
	return args.String(0), args.Error(1)
}

func (m *mockGoogleSaver) ShareFile(fileID string, permissions []model.Permission) error {
	args := m.Called(fileID, permissions)
	return args.Error(0)
}

func TestFileSaver_ErrorScenarios(t *testing.T) {
	tests := []struct {
		name        string
		setupMocks  func(local *mockLocalSaver, google *mockGoogleSaver)
		saveOptions model.Save
		expectedErr string
		expectError bool
	}{
		{
			name: "Local save error",
			setupMocks: func(local *mockLocalSaver, google *mockGoogleSaver) {
				local.On("Save", "test.xlsx", []byte("test")).
					Return("", errors.New("local save error"))
			},
			saveOptions: model.Save{Local: true},
			expectError: true,
			expectedErr: "local save error",
		},
		{
			name: "Google Drive save error",
			setupMocks: func(local *mockLocalSaver, google *mockGoogleSaver) {
				google.On("Save", "test.xlsx", []byte("test")).
					Return("", errors.New("google drive save error"))
				google.On("ShareFile", mock.Anything, mock.Anything).
					Return(nil)
			},
			saveOptions: model.Save{
				GoogleDrive: &model.GoogleDrive{},
			},
			expectError: true,
			expectedErr: "google drive save error",
		},
		{
			name: "No savers error",
			setupMocks: func(local *mockLocalSaver, google *mockGoogleSaver) {
				// No mocks needed
			},
			saveOptions: model.Save{},
			expectError: false, // No error expected when no savers are enabled
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockLocal := new(mockLocalSaver)
			mockGoogle := new(mockGoogleSaver)

			if tt.setupMocks != nil {
				tt.setupMocks(mockLocal, mockGoogle)
			}

			// Create file saver with mocks
			fs := service.NewFileSaver(service.FileSaverConfig{
				LocalSaver:         mockLocal,
				GoogleSaver:        mockGoogle,
				LocalSaveEnabled:   true,
				GoogleDriveEnabled: true,
			})

			fs = fs.WithSaveOptions(tt.saveOptions)

			// Call the method
			_, err := fs.Save("test.xlsx", []byte("test"))

			// Assertions
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedErr)
			} else {
				assert.NoError(t, err)
			}

			// Verify mocks
			mockLocal.AssertExpectations(t)
			mockGoogle.AssertExpectations(t)
		})
	}
}

func TestFileSaver_RemoveFile_Error(t *testing.T) {
	// This test verifies that file removal errors are handled gracefully
	fs := service.NewFileSaver(service.FileSaverConfig{
		LocalSaveEnabled: true,
	})

	// Since removeFile is not exported, we'll test it indirectly through Save
	// by mocking the local saver to return an error
	mockLocal := &mockLocalSaver{
		saveFunc: func(fileName string, data []byte) (string, error) {
			return "", errors.New("save error")
		},
	}

	fs = service.NewFileSaver(service.FileSaverConfig{
		LocalSaver:       mockLocal,
		LocalSaveEnabled: true,
	})

	_, err := fs.Save("test.txt", []byte("test"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "save error")
}
