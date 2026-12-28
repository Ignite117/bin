package storage

import (
	"3-bin/bins"
	"3-bin/file"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func WriteBinList(binlist *bins.BinList) {
	data, err := json.Marshal(binlist)
	if err != nil {
		fmt.Println("Не удалось преобразовать в JSON")
		return
	}
	err = os.WriteFile("storage.json", data, 0644)
	if err != nil {
		fmt.Println("Не удалось провести запись в файл")
		return
	}
}
func ReadBinList(name string, binlist *bins.BinList) error {
	if file.IsJSON(name) {
		data, err := file.Read(name)
		if err != nil {
			return err
		}
		err = json.Unmarshal(data, &binlist)
		if err != nil {
			return err
		}
		return nil
	}
	return errors.New("Файл не является JSON")
}
