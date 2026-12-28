package file

import (
	"errors"
	"os"
	"path/filepath"
)

func IsJSON(name string) bool {
	if filepath.Ext(name) != ".json" {
		return false
	}
	return true
}
func Read(name string) ([]byte, error) {
	_, err := os.Stat(name)
	if os.IsNotExist(err) {
		return nil, errors.New("Файла не существует")
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return data, nil
}
