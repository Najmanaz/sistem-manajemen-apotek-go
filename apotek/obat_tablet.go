package apotek

import "errors"

type ObatTablet struct {
	produk       *Produk
	dosis        string
	jumlahTablet int
}

func NewObatTablet(produk *Produk, dosis string, jumlahTablet int) (*ObatTablet, error) {
	if produk == nil {
		return nil, errors.New("produk tidak boleh nil")
	}
	if dosis == "" {
		return nil, errors.New("dosis tidak boleh kosong")
	}
	if jumlahTablet <= 0 {
		return nil, errors.New("jumlah tablet harus lebih dari 0")
	}

	return &ObatTablet{
		produk:       produk,
		dosis:        dosis,
		jumlahTablet: jumlahTablet,
	}, nil
}

func (o *ObatTablet) Produk() *Produk {
	return o.produk
}

func (o *ObatTablet) Dosis() string {
	return o.dosis
}

func (o *ObatTablet) JumlahTablet() int {
	return o.jumlahTablet
}
