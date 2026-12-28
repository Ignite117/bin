package storage

import (
	"3-bin/bins"
	"3-bin/file"
	"encoding/json"
	"errors"
	"os"
)

func WriteBinList(name string, binlist *bins.BinList) error {
	data, err := json.Marshal(binlist)
	if err != nil {
		return errors.New("Не удалось преобразовать в JSON")
	}
	err = os.WriteFile(name, data, 0644)
	if err != nil {
		return errors.New("Не удалось провести запись в файл")
	}
	return nil
}
func ReadBinList(name string) (*bins.BinList, error) {
	var binlist bins.BinList
	if file.IsJSON(name) {
		data, err := file.Read(name)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(data, &binlist)
		if err != nil {
			return nil, err
		}
		return &binlist, nil
	}
	return nil, errors.New("Файл не является JSON")
}
