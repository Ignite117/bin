package main

import "time"

type Bin struct {
	id        string
	private   bool
	createdAt time.Time
	name      string
}
type BinList struct {
	list []Bin
}

func NewBin(id, name string, private bool) (*Bin, error) {
	return &Bin{
		id:        id,
		private:   private,
		createdAt: time.Now(),
		name:      name,
	}, nil
}
func NewBinList() (*BinList, error) {
	var binlist BinList
	return &binlist, nil
}
func main() {

}
