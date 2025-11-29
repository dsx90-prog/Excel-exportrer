package mocks

import (
	"excelExporter/model"
	"github.com/stretchr/testify/mock"
)

// MockLocalSaver is a mock implementation of the LocalSaver interface
type MockLocalSaver struct {
	mock.Mock
}

func (m *MockLocalSaver) Save(fileName string, data []byte) (string, error) {
	args := m.Called(fileName, data)
	return args.String(0), args.Error(1)
}

// MockGoogleSaver is a mock implementation of the GoogleSaver interface
type MockGoogleSaver struct {
	mock.Mock
}

func (m *MockGoogleSaver) Save(fileName string, data []byte) (string, error) {
	args := m.Called(fileName, data)
	return args.String(0), args.Error(1)
}

func (m *MockGoogleSaver) ShareFile(fileID string, permissions []model.Permission) error {
	args := m.Called(fileID, permissions)
	return args.Error(0)
}
