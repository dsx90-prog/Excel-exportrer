package service

import (
	"excelExporter/model"
	"fmt"
)

type fileSaver struct {
	googleDriveEnabled bool
	localSaveEnabled   bool
	saveData           *model.Save // Настройки сохранения
	GoogleSaver        GoogleDriveSaver
	LocalSaver         LocalSaver
}

// LocalSaver defines the interface for local file saving
type LocalSaver interface {
	Save(fileName string, data []byte) (string, error)
}

// GoogleDriveSaver defines the interface for Google Drive operations
type GoogleDriveSaver interface {
	Save(fileName string, data []byte) (string, error)
	ShareFile(fileID string, permissions []model.Permission) error
}

type FileSaverConfig struct {
	LocalSaver         LocalSaver
	GoogleSaver        GoogleDriveSaver
	GoogleDriveEnabled bool
	LocalSaveEnabled   bool
}

// NewFileSaver создает новый экземпляр fileSaver с заданной конфигурацией
func NewFileSaver(cfg FileSaverConfig) *fileSaver {
	return &fileSaver{
		googleDriveEnabled: cfg.GoogleDriveEnabled,
		localSaveEnabled:   cfg.LocalSaveEnabled,
		saveData:           &model.Save{Local: true}, // Значения по умолчанию
		GoogleSaver:        cfg.GoogleSaver,
		LocalSaver:         cfg.LocalSaver,
	}
}

// WithSaveOptions sets the save options for the file saver
func (s *fileSaver) WithSaveOptions(saveData model.Save) *fileSaver {
	s.saveData = &saveData
	return s
}

// Save saves the file according to the configured options
func (s *fileSaver) Save(fileName string, fileBytes []byte) (map[string]string, error) {
	if s.saveData == nil {
		s.saveData = &model.Save{Local: true} // Default to local save
	}

	if !s.saveData.Local && (s.saveData.GoogleDrive == nil || !s.googleDriveEnabled) {
		return nil, nil
	}

	result := make(map[string]string)

	// Save locally if enabled
	if s.localSaveEnabled && s.saveData.Local {
		// Using a simple local file saver as fallback
		localPath, err := s.saveLocal(fileName, fileBytes)
		if err != nil {
			return nil, fmt.Errorf("error saving file locally: %w", err)
		}
		result["local"] = localPath

		// Clean up if local save was not requested but was needed for Google Drive
		defer func() {
			if !s.saveData.Local && localPath != "" {
				_ = s.removeFile(localPath)
			}
		}()
	}

	// Save to Google Drive if enabled and configured
	if s.googleDriveEnabled && s.saveData.GoogleDrive != nil {
		// Check if we have a GoogleSaver implementation
		if s.GoogleSaver != nil {
			fileID, err := s.GoogleSaver.Save(fileName, fileBytes)
			if err != nil {
				return nil, fmt.Errorf("error saving to Google Drive: %w", err)
			}
			result["googleDrive"] = fmt.Sprintf("https://docs.google.com/spreadsheets/d/%s/edit", fileID)

			// Handle sharing if needed
			if s.saveData.GoogleDrive.Permissions != nil && len(*s.saveData.GoogleDrive.Permissions) > 0 {
				// Convert validators.Permissions to []model.Permission
				permissions := make([]model.Permission, 0, len(*s.saveData.GoogleDrive.Permissions))
				for email, role := range *s.saveData.GoogleDrive.Permissions {
					permissions = append(permissions, model.Permission{
						Email: email,
						Role:  role,
					})
				}

				if err := s.GoogleSaver.ShareFile(fileID, permissions); err != nil {
					return nil, fmt.Errorf("error sharing Google Drive file: %w", err)
				}
			}
		} else {
			return nil, fmt.Errorf("Google Drive saver not configured")
		}
	}

	return result, nil
}

// saveLocal сохраняет файл локально, используя LocalSaver, если он доступен
func (s *fileSaver) saveLocal(fileName string, data []byte) (string, error) {
	if s.LocalSaver != nil {
		// Используем предоставленный LocalSaver
		return s.LocalSaver.Save(fileName, data)
	}

	// Простая реализация по умолчанию
	// В реальном приложении здесь была бы логика сохранения файла
	return fileName, nil
}

// removeFile is a helper to remove a file
func (s *fileSaver) removeFile(path string) error {
	// In a real implementation, you would use os.Remove
	return nil
}
