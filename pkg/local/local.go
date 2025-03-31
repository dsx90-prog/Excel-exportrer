package local

import (
	"errors"
	"fmt"
	"os"
)

type LocalSave struct {
	fileName  string
	fileBytes []byte
}

func Local(fileName string, fileBytes []byte) LocalSave {
	return LocalSave{
		fileName:  fileName,
		fileBytes: fileBytes,
	}
}

// Save Сохранение файла локально
func (l LocalSave) Save() (path string, err error) {
	localFilePath := "/tmp/" + l.fileName
	err = os.WriteFile(localFilePath, l.fileBytes, 0644)
	if err != nil {
		return "", errors.New(fmt.Sprintf("File saving error: %v", err))
	}
	return localFilePath, nil
}
