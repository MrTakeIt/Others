package main

import "fmt"

type belanja struct {
	nama, status               string
	harga, hargadiskon, diskon float64
	stok                       int
}

func main() {
	var produk belanja
	for produk.nama != "#" {
		fmt.Scan(&produk.nama)
		if produk.nama != "#" {
			fmt.Scan(&produk.harga, &produk.stok)
			if produk.stok > 0 {
				produk.status = "Produk tersedia"
			} else {
				produk.status = "Produk habis"
			}
			if produk.harga >= 1000000 {
				produk.diskon = 10
			} else if produk.harga >= 500000 && produk.harga < 1000000 {
				produk.diskon = 5
			} else {
				produk.diskon = 0
			}
			produk.hargadiskon = produk.harga * (100 - produk.diskon) / 100
			fmt.Printf("Detail Produk:\nNama: %s\nHarga Asli: RP.%.f\nDiskon: %.f%%\nHarga Setelah Diskon: Rp.%.f\nStok: %d\nStatus: %s\n", produk.nama, produk.harga, produk.diskon, produk.hargadiskon, produk.stok, produk.status)
		}
	}
}
