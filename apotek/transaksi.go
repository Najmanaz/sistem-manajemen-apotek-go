package apotek

import (
	"errors"
	"fmt"
)

type PermintaanItem struct {
	produk *Produk
	jumlah int
}

func NewPermintaanItem(produk *Produk, jumlah int) (*PermintaanItem, error) {
	if produk == nil {
		return nil, errors.New("produk tidak boleh nil")
	}
	if jumlah <= 0 {
		return nil, errors.New("jumlah harus lebih dari 0")
	}

	return &PermintaanItem{
		produk: produk,
		jumlah: jumlah,
	}, nil
}

type ItemTransaksi struct {
	produk  *Produk
	jumlah  int
	subtotal int
}

func NewItemTransaksi(produk *Produk, jumlah int) (*ItemTransaksi, error) {
	if produk == nil {
		return nil, errors.New("produk tidak boleh nil")
	}
	if jumlah <= 0 {
		return nil, errors.New("jumlah harus lebih dari 0")
	}
	if jumlah > produk.stok {
		return nil, errors.New("stok tidak mencukupi")
	}

	maxInt := int(^uint(0) >> 1)
	if jumlah > maxInt/produk.harga {
		return nil, errors.New("subtotal melebihi batas integer")
	}

	return &ItemTransaksi{
		produk:   produk,
		jumlah:   jumlah,
		subtotal: produk.harga * jumlah,
	}, nil
}

func (i ItemTransaksi) NamaProduk() string {
	return i.produk.nama
}

func (i ItemTransaksi) Jumlah() int {
	return i.jumlah
}

func (i ItemTransaksi) Subtotal() int {
	return i.subtotal
}

type Transaksi struct {
	id         string
	items      []ItemTransaksi
	totalHarga int
	status     string
}

func NewTransaksi(id string) (*Transaksi, error) {
	if id == "" {
		return nil, errors.New("ID transaksi tidak boleh kosong")
	}

	return &Transaksi{
		id:     id,
		items:  []ItemTransaksi{},
		status: "dibuat",
	}, nil
}

// Memvalidasi seluruh item sebelum mengurangi stok.
func (t *Transaksi) TambahItems(permintaan ...*PermintaanItem) error {
	if t.status != "dibuat" {
		return errors.New("transaksi tidak dapat diubah")
	}
	if len(permintaan) == 0 {
		return errors.New("transaksi harus memiliki minimal satu item")
	}

	maxInt := int(^uint(0) >> 1)
	totalStok := make(map[*Produk]int)
	totalTambahan := 0

	// Tahap 1: Validasi seluruh permintaan.
	for _, req := range permintaan {
		if req == nil || req.produk == nil {
			return errors.New("permintaan item tidak valid")
		}
		if req.jumlah <= 0 {
			return errors.New("jumlah harus lebih dari 0")
		}

		if req.jumlah > maxInt-totalStok[req.produk] {
			return errors.New("jumlah pembelian terlalu besar")
		}

		totalStok[req.produk] += req.jumlah

		if totalStok[req.produk] > req.produk.stok {
			return fmt.Errorf(
				"stok %s tidak cukup: tersedia %d, diminta %d",
				req.produk.nama,
				req.produk.stok,
				totalStok[req.produk],
			)
		}

		if req.jumlah > maxInt/req.produk.harga {
			return errors.New("subtotal terlalu besar")
		}

		subtotal := req.produk.harga * req.jumlah

		if subtotal > maxInt-totalTambahan {
			return errors.New("total transaksi terlalu besar")
		}

		totalTambahan += subtotal
	}

	if totalTambahan > maxInt-t.totalHarga {
		return errors.New("total transaksi terlalu besar")
	}

	// Tahap 2: Siapkan seluruh item.
	itemBaru := make([]ItemTransaksi, 0, len(permintaan))

	for _, req := range permintaan {
		item, err := NewItemTransaksi(req.produk, req.jumlah)
		if err != nil {
			return err
		}

		itemBaru = append(itemBaru, *item)
	}

	// Tahap 3: Kurangi stok setelah semua validasi berhasil.
	for produk, jumlah := range totalStok {
		if err := produk.KurangiStok(jumlah); err != nil {
			return err
		}
	}

	// Tahap 4: Simpan item dan total.
	t.items = append(t.items, itemBaru...)
	t.totalHarga += totalTambahan

	return nil
}

func (t *Transaksi) HitungTotal() int {
	return t.totalHarga
}

func (t *Transaksi) Items() []ItemTransaksi {
	return append([]ItemTransaksi(nil), t.items...)
}

func (t *Transaksi) ID() string {
	return t.id
}

func (t *Transaksi) Status() string {
	return t.status
}

func (t *Transaksi) Selesaikan() error {
	if t.status != "dibuat" {
		return errors.New("transaksi tidak dapat diselesaikan")
	}
	if len(t.items) == 0 {
		return errors.New("transaksi kosong tidak dapat diselesaikan")
	}

	t.status = "selesai"
	return nil
}
