
package main

import (
	"fmt"
	"praktikum/apotek"
)

func main() {
	// =========================
	// MEMBUAT PRODUK
	// =========================

	paracetamol, err := apotek.NewProduk(
		"Paracetamol",
		10000,
		20,
		"3 kali sehari setelah makan",
	)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	paracetamolSirup, err := apotek.NewProduk(
		"Paracetamol Sirup",
		15000,
		10,
		"3 kali sehari sesuai petunjuk",
	)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// =========================
	// MEMBUAT JENIS OBAT
	// =========================

	obatTablet, err := apotek.NewObatTablet(
		paracetamol,
		"500 mg",
		10,
	)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	obatCair, err := apotek.NewObatCair(
		paracetamolSirup,
		60,
		"ml",
	)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// =========================
	// DEMONSTRASI EMBEDDING
	// DAN FIELD BIASA
	// =========================

	fmt.Println("=== DEMONSTRASI EMBEDDING DAN FIELD BIASA ===")

	// ObatTablet menggunakan embedding *Produk.
	// Method Produk dapat dipanggil secara langsung.
	fmt.Println("\n=== OBAT TABLET (EMBEDDING) ===")
	fmt.Println("Nama:", obatTablet.Nama())
	fmt.Println("Harga:", obatTablet.Harga())
	fmt.Println("Stok:", obatTablet.Stok())
	fmt.Println("Aturan Minum:", obatTablet.AturanMinum())
	fmt.Println("Dosis:", obatTablet.Dosis())
	fmt.Println("Jumlah Tablet:", obatTablet.JumlahTablet())

	// ObatCair menggunakan field biasa produk *Produk.
	// Data Produk diakses melalui ProdukData().
	fmt.Println("\n=== OBAT CAIR (FIELD BIASA) ===")
	fmt.Println("Nama:", obatCair.ProdukData().Nama())
	fmt.Println("Harga:", obatCair.ProdukData().Harga())
	fmt.Println("Stok:", obatCair.ProdukData().Stok())
	fmt.Println("Aturan Minum:", obatCair.ProdukData().AturanMinum())
	fmt.Println("Volume:", obatCair.Volume())
	fmt.Println("Satuan:", obatCair.Satuan())

	// =========================
	// DAFTAR PRODUK APOTEK
	// =========================

	fmt.Println("\n=== DAFTAR PRODUK APOTEK ===")
	fmt.Printf("%s | Rp%d | Stok: %d\n",
		paracetamol.Nama(),
		paracetamol.Harga(),
		paracetamol.Stok(),
	)

	fmt.Printf("%s | Rp%d | Stok: %d\n",
		paracetamolSirup.Nama(),
		paracetamolSirup.Harga(),
		paracetamolSirup.Stok(),
	)

	// =========================
	// TRANSAKSI PERTAMA
	// =========================

	fmt.Println("\n=== TRANSAKSI 1 ===")

	transaksi1, err := apotek.NewTransaksi("TRX001")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	item1, err := apotek.NewPermintaanItem(paracetamol, 3)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	item2, err := apotek.NewPermintaanItem(paracetamolSirup, 2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	err = transaksi1.TambahItems(item1, item2)

	if err != nil {
		fmt.Println("Transaksi ditolak:", err)
	} else {
		fmt.Println("Transaksi berhasil!")

		for _, item := range transaksi1.Items() {
			fmt.Printf("%s x%d = Rp%d\n",
				item.NamaProduk(),
				item.Jumlah(),
				item.Subtotal(),
			)
		}

		fmt.Printf("Total pembayaran: Rp%d\n",
			transaksi1.HitungTotal(),
		)

		if err := transaksi1.Selesaikan(); err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Status:", transaksi1.Status())
	}

	// =========================
	// TRANSAKSI KEDUA
	// =========================

	fmt.Println("\n=== TRANSAKSI 2 ===")

	transaksi2, err := apotek.NewTransaksi("TRX002")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	item3, err := apotek.NewPermintaanItem(paracetamol, 2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	item4, err := apotek.NewPermintaanItem(paracetamolSirup, 15)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	err = transaksi2.TambahItems(item3, item4)

	if err != nil {
		fmt.Println("Transaksi ditolak:", err)
	} else {
		fmt.Println("Transaksi berhasil!")
	}

	// =========================
	// STOK AKHIR
	// =========================

	fmt.Println("\n=== STOK AKHIR ===")
	fmt.Printf("%s: %d\n",
		paracetamol.Nama(),
		paracetamol.Stok(),
	)

	fmt.Printf("%s: %d\n",
		paracetamolSirup.Nama(),
		paracetamolSirup.Stok(),
	)
}
