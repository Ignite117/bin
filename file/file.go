package file

import (
	"errors"
	"os"
	"path/filepath"
)

func Read(name string) ([]byte, error) {
	_, err := os.Stat(name)
	if os.IsNotExist(err) {
		return nil, errors.New("Файла не существует")
	}
	if filepath.Ext(name) != ".json" {
		return nil, errors.New("Файл не в формате JSON")
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return data, nil
}
