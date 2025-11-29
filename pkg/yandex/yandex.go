package yandex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type YandexSave struct {
	fileName string
	filePath string
	token    string
}

func YandexDoc(fileName string, filePath string, token string) YandexSave {
	return YandexSave{
		fileName: fileName,
		filePath: filePath,
		token:    token,
	}
}

// Save — Сохранение файла в Яндекс.Диск
func (y YandexSave) Save() (uploadedFilePath string, err error) {
	ctx := context.Background()

	// 1. Получаем ссылку для загрузки файла
	uploadURL, err := y.getUploadURL(ctx)
	if err != nil {
		return "", fmt.Errorf("Ошибка получения URL загрузки: %v", err)
	}

	// 2. Загружаем файл на полученный URL
	err = y.uploadFile(uploadURL)
	if err != nil {
		return "", fmt.Errorf("Ошибка загрузки файла: %v", err)
	}

	// 3. Возвращаем путь загруженного файла
	return fmt.Sprintf("https://disk.yandex.ru/client/disk/%s", y.fileName), nil
}

// getUploadURL — Запрашивает URL для загрузки файла
func (y YandexSave) getUploadURL(ctx context.Context) (string, error) {
	apiURL := "https://cloud-api.yandex.net/v1/disk/resources/upload?path=excelExporter:/" + y.fileName
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "OAuth "+y.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ошибка получения ссылки: %s: %v", resp.Status, resp.Body)
	}

	var result map[string]string
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return "", err
	}

	uploadURL, ok := result["href"]
	if !ok {
		return "", fmt.Errorf("Не найден URL загрузки")
	}

	return uploadURL, nil
}

// uploadFile — Загружает файл по полученному URL
func (y YandexSave) uploadFile(uploadURL string) error {
	file, err := os.Open(y.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PUT", uploadURL, bytes.NewReader(fileData))
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("Ошибка загрузки файла: %s", resp.Status)
	}

	return nil
}
