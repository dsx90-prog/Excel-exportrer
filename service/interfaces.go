package service

import (
	"excelExporter/model"
	"github.com/gin-gonic/gin"
)

// FileGenerator defines the interface for generating Excel files
type FileGenerator interface {
	GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error)
}

// FileSaver defines the interface for saving files
type FileSaver interface {
	Save(fileName string, fileBytes []byte) (map[string]string, error)
}

// APIClient defines the interface for making API requests
type APIClient interface {
	FetchData(callback func(data []map[string]interface{})) error
}

type ExcelService struct {
	generator FileGenerator
	saver     FileSaver
	apiClient APIClient
}

func NewExcelService(generator FileGenerator, saver FileSaver, apiClient APIClient) *ExcelService {
	return &ExcelService{
		generator: generator,
		saver:     saver,
		apiClient: apiClient,
	}
}

// GetGenerator returns the file generator
func (s *ExcelService) GetGenerator() FileGenerator {
	return s.generator
}

// GetSaver returns the file saver
func (s *ExcelService) GetSaver() FileSaver {
	return s.saver
}

// GetAPIClient returns the API client
func (s *ExcelService) GetAPIClient() APIClient {
	return s.apiClient
}
