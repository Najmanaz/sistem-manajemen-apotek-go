package apotek

import "errors"

type Produk struct {
	nama        string
	harga       int
	stok        int
	aturanMinum string
}

func NewProduk(nama string, harga, stok int, aturanMinum string) (*Produk, error) {
	if nama == "" {
		return nil, errors.New("nama produk tidak boleh kosong")
	}
	if harga <= 0 {
		return nil, errors.New("harga harus lebih dari 0")
	}
	if stok < 0 {
		return nil, errors.New("stok tidak boleh negatif")
	}
	if aturanMinum == "" {
		return nil, errors.New("aturan minum tidak boleh kosong")
	}

	return &Produk{
		nama:        nama,
		harga:       harga,
		stok:        stok,
		aturanMinum: aturanMinum,
	}, nil
}

func (p *Produk) Nama() string {
	return p.nama
}

func (p *Produk) Harga() int {
	return p.harga
}

func (p *Produk) Stok() int {
	return p.stok
}

func (p *Produk) AturanMinum() string {
	return p.aturanMinum
}

func (p *Produk) KurangiStok(jumlah int) error {
	if jumlah <= 0 {
		return errors.New("jumlah harus lebih dari 0")
	}
	if jumlah > p.stok {
		return errors.New("stok tidak mencukupi")
	}

	p.stok -= jumlah
	return nil
}

func (p *Produk) TambahStok(jumlah int) error {
	if jumlah <= 0 {
		return errors.New("jumlah penambahan harus lebih dari 0")
	}

	maxInt := int(^uint(0) >> 1)
	if jumlah > maxInt-p.stok {
		return errors.New("stok melebihi batas integer")
	}

	p.stok += jumlah
	return nil
}

func (p *Produk) UbahHarga(hargaBaru int) error {
	if hargaBaru <= 0 {
		return errors.New("harga harus lebih dari 0")
	}

	p.harga = hargaBaru
	return nil
}
