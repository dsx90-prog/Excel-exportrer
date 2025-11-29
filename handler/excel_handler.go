package handler

import (
	"excelExporter/model"
	"excelExporter/service"
	"excelExporter/service/api"
	"excelExporter/service/excel"
	"excelExporter/validators"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"net/http"
)

// Permission represents file permission settings
type Permission struct {
	Type  string `json:"type"`  // user, group, domain, anyone
	Role  string `json:"role"`  // reader, writer, owner
	Email string `json:"email"` // Optional: user's email address
}

// ExcelHandler handles Excel generation requests
type ExcelHandler struct {
	ExcelService *service.ExcelService
	validator    *validator.Validate
}

// fileSaverAdapter adapts the fileSaver to the FileSaver interface
type fileSaverAdapter struct {
	saver service.FileSaver // Store the concrete implementation
}

func (a *fileSaverAdapter) Save(fileName string, fileBytes []byte) (map[string]string, error) {
	// The actual saver implementation will handle the save options
	return a.saver.Save(fileName, fileBytes)
}

func NewExcelHandler() *ExcelHandler {
	// Initialize dependencies with 4 workers
	generator := excel.NewExcelGenerator(4) // Using 4 workers for concurrent processing

	// Initialize file saver with configuration
	fs := service.NewFileSaver(service.FileSaverConfig{
		GoogleDriveEnabled: true,
		LocalSaveEnabled:   true,
	})

	// Initialize API client with default config
	apiClient := api.NewAPIClient(api.APIClientConfig{})

	// Create a wrapper that adapts the fileSaver to the FileSaver interface
	adaptedSaver := &fileSaverAdapter{saver: fs}

	// Initialize a new ExcelService with the generator, saver, and API client
	h := &ExcelHandler{
		ExcelService: service.NewExcelService(generator, adaptedSaver, apiClient),
		validator:    validator.New(),
	}
	return h
}

// GenerateExcel handles the Excel file generation request
func (h *ExcelHandler) GenerateExcel(c *gin.Context) {
	var req model.RequestData
	if err := c.ShouldBindJSON(&req); err != nil {
		h.handleValidationError(c, err)
		return
	}

	// If API configuration is provided, fetch data first
	if req.APIConfig != nil {
		err := h.fetchDataFromAPI(c, req.APIConfig)
		if err != nil {
			h.handleError(c, http.StatusInternalServerError, "Failed to fetch data from API", err)
			return
		}
	}

	// Generate Excel file using the generator directly
	generator := h.ExcelService.GetGenerator()
	fileBytes, fileName, err := generator.GenerateFile(c, req.Structure)
	if err != nil {
		h.handleError(c, http.StatusInternalServerError, "Failed to generate Excel file", err)
		return
	}

	// Save file if needed
	if req.Save != nil {
		saver := h.ExcelService.GetSaver()
		paths, err := saver.Save(fileName, fileBytes)
		if err != nil {
			h.handleError(c, http.StatusInternalServerError, "Failed to save file", err)
			return
		}

		if paths != nil && len(paths) > 0 {
			c.JSON(http.StatusOK, gin.H{"paths": paths})
			return
		}
	}

	// Return file as download
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Data(http.StatusOK, "application/octet-stream", fileBytes)
}

func (h *ExcelHandler) fetchDataFromAPI(c *gin.Context, config *model.APIConfig) error {
	// This is a simplified example. You would typically transform the API data
	// into the format expected by your Excel generation logic.
	apiClient := h.ExcelService.GetAPIClient()
	if apiClient == nil {
		return fmt.Errorf("API client is not initialized")
	}

	return apiClient.FetchData(func(data []map[string]interface{}) {
		// Process each batch of data
		// You would typically transform and store this data for later use in Excel generation
		_ = data // Use the data as needed
	})
}

func (h *ExcelHandler) handleValidationError(c *gin.Context, err error) {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		errorsMap := make(map[string]string)
		for _, fieldErr := range validationErrors {
			path := validators.ResolveJSONPath(fieldErr.StructNamespace(), model.RequestData{})
			errorsMap[path] = validators.CustomErrorMessage(fieldErr)
		}
		c.JSON(http.StatusBadRequest, gin.H{"errors": errorsMap})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}

func (h *ExcelHandler) handleError(c *gin.Context, status int, message string, err error) {
	// Log the error for debugging
	fmt.Printf("Error: %v\n", err)

	// Return a user-friendly error message
	c.JSON(status, gin.H{
		"error":   message,
		"details": err.Error(),
	})
}
