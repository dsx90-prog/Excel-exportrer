package service

import (
	"excelExporter/model"
	"excelExporter/pkg/google"
	"excelExporter/pkg/local"
	"fmt"
	"log"
	"os"
)

func Save(fileName string, fileBytes []byte, saveData model.Save) (map[string]string, error) {
	if saveData.Local == false && saveData.GoogleDrive == nil {
		return nil, nil
	}

	result := make(map[string]string)

	// Сохранение файла локально
	localSave := local.Local(fileName, fileBytes)
	localFilePath, localSaveErr := localSave.Save()
	if localSaveErr != nil {
		return nil, localSaveErr
	}

	defer func() {
		if saveData.Local != false {
			result["local"] = localFilePath
		} else {
			err := os.RemoveAll(localFilePath)
			if err != nil {
				log.Fatalf("Ошибка удаления папки: %v", err)
			}
		}
	}()

	if reqGoogleDrive := saveData.GoogleDrive; reqGoogleDrive != nil {
		// Загрузка в Google Drive
		googleDrive := google.GoogleDoc(fileName, localFilePath)
		uploadedFileId, googleDriveErr := googleDrive.Save()

		if googleDriveErr != nil {
			return nil, googleDriveErr
		} else {
			shareFileErr := googleDrive.ShareFileMultiple(uploadedFileId, reqGoogleDrive.Permissions.Values())
			if shareFileErr != nil {
				return nil, shareFileErr
			}
			result["googleDrive"] = fmt.Sprintf("https://docs.google.com/spreadsheets/d/%s/edit", uploadedFileId)
		}
	}

	//yandexDrive := yandex.YandexDoc(fileName, localFilePath, "y0__xDPouykqveAAhi7xjYgwMrl1xJ6YpVDPIoMuQRSpRv5snBTUXduBg")
	//filePath, err := yandexDrive.Save()
	//if err != nil {
	//	fmt.Println("Ошибка:", err)
	//} else {
	//	fmt.Println("Файл загружен в Яндекс.Диск:", filePath)
	//}

	return result, nil
}
