package bins

import "time"

type Bin struct {
	Id        string
	Private   bool
	CreatedAt time.Time
	Name      string
}
type BinList struct {
	list []Bin
}

func NewBin(id, name string, private bool) (*Bin, error) {
	return &Bin{
		Id:        id,
		Private:   private,
		CreatedAt: time.Now(),
		Name:      name,
	}, nil
}
func NewBinList() (*BinList, error) {
	var binlist BinList
	return &binlist, nil
}
