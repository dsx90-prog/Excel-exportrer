package google

import (
	"context"
	"excelExporter/validators"
	"fmt"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"log"
	"os"
)

type GoogleSave struct {
	fileName string
	filePath string
}

func GoogleDoc(fileName string, filePath string) GoogleSave {
	return GoogleSave{
		fileName: fileName,
		filePath: filePath,
	}
}

// Save Сохранение файла локально
func (s GoogleSave) Save() (uploadedFileId string, err error) {
	service, err := s.getService()
	if err != nil {
		return "", err
	}

	file, err := os.Open(s.filePath)
	if err != nil {
		return "", fmt.Errorf("Ошибка открытия файла: %v", err)
	}
	defer file.Close()

	driveFile := &drive.File{
		Name:     s.fileName,
		MimeType: "application/vnd.google-apps.spreadsheet", // Конвертируем в Google Таблицы
	}

	uploadedFile, err := service.Files.Create(driveFile).Media(file).Do()
	if err != nil {
		log.Printf("Ошибка загрузки файла в Google Drive: %v", err)
		return "", fmt.Errorf("Ошибка загрузки файла в Google Drive: %v", err)
	}

	log.Println("Файл успешно загружен и открыт для просмотра:", uploadedFile.Id)

	return uploadedFile.Id, nil
}

func (s GoogleSave) ShareFileMultiple(uploadedFileId string, users validators.Permissions) error {
	service, err := s.getService()
	if err != nil {
		return err
	}

	for email, role := range users {
		permission := &drive.Permission{
			Type: "anyone",
			Role: role,
		}
		if email != "anyone" {
			permission = &drive.Permission{
				Type:         "user",
				Role:         role,
				EmailAddress: email,
			}
		}

		_, err = service.Permissions.Create(uploadedFileId, permission).Do()
		if err != nil {
			log.Printf("Ошибка выдачи прав '%s' пользователю %s: %v", role, email, err)
		} else {
			log.Printf("Права '%s' выданы пользователю %s для файла %s", role, email, uploadedFileId)
		}
	}

	return nil
}

func (s GoogleSave) getService() (*drive.Service, error) {
	ctx := context.Background()
	b, err := os.ReadFile("params/googleDrive.json") // Файл с учетными данными сервисного аккаунта
	if err != nil {
		return nil, fmt.Errorf("Ошибка чтения учетных данных: %v", err)
	}

	config, err := google.JWTConfigFromJSON(b, drive.DriveScope)
	if err != nil {
		return nil, fmt.Errorf("Ошибка авторизации: %v", err)
	}

	client := config.Client(ctx)
	service, err := drive.New(client)
	if err != nil {
		return nil, fmt.Errorf("Ошибка создания сервиса Google Drive: %v", err)
	}

	return service, err
}
