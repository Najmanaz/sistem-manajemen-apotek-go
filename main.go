
package main

import (
	"fmt"
	"praktikum/apotek"
)

func main() {
	// Membuat produk obat.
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

	// Membuat jenis obat.
	_, err = apotek.NewObatTablet(paracetamol, "500 mg", 10)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	_, err = apotek.NewObatCair(paracetamolSirup, 60, "ml")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("=== DAFTAR PRODUK APOTEK ===")
	fmt.Printf("%s | Rp%d | Stok: %d\n",
		paracetamol.Nama(), paracetamol.Harga(), paracetamol.Stok())
	fmt.Printf("%s | Rp%d | Stok: %d\n",
		paracetamolSirup.Nama(), paracetamolSirup.Harga(), paracetamolSirup.Stok())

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
				item.Subtotal())
		}

		fmt.Printf("Total pembayaran: Rp%d\n", transaksi1.HitungTotal())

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
	fmt.Printf("%s: %d\n", paracetamol.Nama(), paracetamol.Stok())
	fmt.Printf("%s: %d\n", paracetamolSirup.Nama(), paracetamolSirup.Stok())
}
