package storage

import (
	"3-bin/bins"
	"3-bin/file"
	"encoding/json"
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
func ReadBinList(name string) {
	data, err := file.Read(name)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	fmt.Println(string(data))
}
