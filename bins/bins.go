package bins

import "time"

type Bin struct {
	Id        string    `json:"id"`
	Private   bool      `json:"private"`
	CreatedAt time.Time `json:"createdAt"`
	Name      string    `json:"name"`
}
type BinList struct {
	List []Bin `json:"list"`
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
