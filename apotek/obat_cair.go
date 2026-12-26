package apotek

import "errors"

type ObatCair struct {
	produk *Produk
	volume int
	satuan string
}

func NewObatCair(produk *Produk, volume int, satuan string) (*ObatCair, error) {
	if produk == nil {
		return nil, errors.New("produk tidak boleh nil")
	}
	if volume <= 0 {
		return nil, errors.New("volume harus lebih dari 0")
	}
	if satuan == "" {
		return nil, errors.New("satuan tidak boleh kosong")
	}

	return &ObatCair{
		produk: produk,
		volume: volume,
		satuan: satuan,
	}, nil
}

func (o *ObatCair) ProdukData() *Produk {
	return o.produk
}

func (o *ObatCair) Volume() int {
	return o.volume
}

func (o *ObatCair) Satuan() string {
	return o.satuan
}