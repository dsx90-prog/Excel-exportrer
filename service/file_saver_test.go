package service_test

import (
	"excelExporter/model"
	service "excelExporter/service"
	"excelExporter/service/mocks"
	"excelExporter/validators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"testing"
)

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
	// Create a mock local saver
	mockLocal := new(mocks.MockLocalSaver)
	mockLocal.On("Save", "test.xlsx", mock.Anything).Return("local_path", nil)

	// Create file saver with local save enabled
	fs := service.NewFileSaver(service.FileSaverConfig{
		LocalSaver:       mockLocal,
		LocalSaveEnabled: true,
	})

	// Set save options
	fs.WithSaveOptions(model.Save{Local: true})

	// Test saving file
	result, err := fs.Save("test.xlsx", []byte("test data"))

	// Verify results
	assert.NoError(t, err)
	assert.Equal(t, "local_path", result["local"])
	mockLocal.AssertExpectations(t)
}

func TestFileSaver_Save_GoogleDrive(t *testing.T) {
	// Create mock savers
	mockGoogle := new(mocks.MockGoogleSaver)
	mockGoogle.On("Save", "test.xlsx", mock.Anything).Return("file123", nil)
	mockGoogle.On("ShareFile", "file123", mock.Anything).Return(nil)

	// Create file saver with Google Drive save enabled
	fs := service.NewFileSaver(service.FileSaverConfig{
		GoogleSaver:        mockGoogle,
		GoogleDriveEnabled: true,
	})

	// Set save options
	fs.WithSaveOptions(model.Save{
		GoogleDrive: &model.GoogleDrive{
			Permissions: &validators.Permissions{
				"user@example.com": "writer",
			},
		},
	})

	// Test saving file
	result, err := fs.Save("test.xlsx", []byte("test data"))

	// Verify results
	assert.NoError(t, err)
	assert.Equal(t, "https://docs.google.com/spreadsheets/d/file123/edit", result["googleDrive"])
	mockGoogle.AssertExpectations(t)
}

func TestFileSaver_Save_ErrorHandling(t *testing.T) {
	// Test with no save options (should default to local save)
	fs := service.NewFileSaver(service.FileSaverConfig{
		LocalSaveEnabled: true,
	})
	result, err := fs.Save("test.xlsx", []byte("test data"))
	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Test with local save error
	mockLocal := new(mocks.MockLocalSaver)
	mockLocal.On("Save", "test.xlsx", mock.Anything).Return("", assert.AnError)

	fs = service.NewFileSaver(service.FileSaverConfig{
		LocalSaver:       mockLocal,
		LocalSaveEnabled: true,
	})

	// Set save options to enable local save
	fs.WithSaveOptions(model.Save{Local: true})

	result, err = fs.Save("test.xlsx", []byte("test data"))
	assert.Error(t, err)
	assert.Nil(t, result)
}
