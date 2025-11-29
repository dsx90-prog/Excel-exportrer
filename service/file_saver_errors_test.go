package service_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"excelExporter/model"
	service "excelExporter/servic
	"excelExporter/service/mocks"
	"excelExporter/validators"
)

func TestFileSaver_ErrorScenarios(t *testing.T) {
	tests := []struct {
		name        string
		setupMocks  func(local *mocks.MockLocalSaver, google *mocks.MockGoogleSaver)
		saveOptions model.Save
		expectedErr string
		expectError bool
	}{
		{
			name: "Local save error",
			setupMocks: func(local *mocks.MockLocalSaver, google *mocks.MockGoogleSaver) {
				local.On("Save", "test.xlsx", mock.Anything).Return("", errors.New("local save error")).Once()
			},
			saveOptions: model.Save{Local: true},
			expectedErr: "local save error",
			expectError: true,
		},
		{
			name: "Google Drive save error",
			setupMocks: func(local *mocks.MockLocalSaver, google *mocks.MockGoogleSaver) {
				google.On("Save", "test.xlsx", mock.Anything).Return("", errors.New("google save error")).Once()
			},
			saveOptions: model.Save{GoogleDrive: &model.GoogleDrive{}},
			expectedErr: "google save error",
			expectError: true,
		},
		{
			name: "Google Drive share error",
			setupMocks: func(local *mocks.MockLocalSaver, google *mocks.MockGoogleSaver) {
				google.On("Save", "test.xlsx", mock.Anything).Return("file123", nil).Once()
				google.On("ShareFile", "file123", mock.Anything).Return(errors.New("share error")).Once()
			},
			saveOptions: model.Save{
				GoogleDrive: &model.GoogleDrive{
					Permissions: &validators.Permissions{
						"test@example.com": "writer",
					},
				},
			},
			expectedErr: "share error",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockLocal := new(mocks.MockLocalSaver)
			mockGoogle := new(mocks.MockGoogleSaver)

			if tt.setupMocks != nil {
				tt.setupMocks(mockLocal, mockGoogle)
			}

			// Create config with mock savers and appropriate settings
			config := service.FileSaverConfig{
				LocalSaver:         mockLocal,
				GoogleSaver:        mockGoogle,
				GoogleDriveEnabled: tt.saveOptions.GoogleDrive != nil,
				LocalSaveEnabled:   tt.saveOptions.Local,
			}

			// Create file saver with config
			fs := service.NewFileSaver(config)

			// Apply save options if needed
			if tt.saveOptions.GoogleDrive != nil || tt.saveOptions.Local {
				fs.WithSaveOptions(tt.saveOptions)
			}

			result, err := fs.Save("test.xlsx", []byte("test data"))

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedErr)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockLocal.AssertExpectations(t)
			mockGoogle.AssertExpectations(t)
		})
	}
}

// TestFileSaver_RemoveFile_Error is removed as the method is now unexported
