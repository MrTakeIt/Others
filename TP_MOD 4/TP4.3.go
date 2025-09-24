package main

import "fmt"

func menu() {
	fmt.Println("-----------------------")
	fmt.Println("	M E N U")
	fmt.Println("-----------------------")
	fmt.Println("1. Hitung Penjumlahan")
	fmt.Println("2. Hitung Perkalian")
	fmt.Println("3. Hitung Pembagian")
	fmt.Println("4. Exit")
	fmt.Println("-----------------------")
	fmt.Print("Pilih (1/2/3/4)? ")
}

func main() {
	var pilih int
	menu()
	fmt.Scan(&pilih)
	if pilih == 1 {
		hitungJumlah()
	} else if pilih == 2 {
		hitungKali()
	} else if pilih == 3 {
		hitungBagi()
	} else {

	}
}

func hitungJumlah() {
	var x, y, hasil float64
	fmt.Print("Masukkan dua bilangan yang akan dijumlahkan: ")
	fmt.Scan(&x, &y)
	hasil = x + y
	fmt.Printf("Hasil penjumlahan: %.f", hasil)
}

func hitungKali() {
	var x, y, hasil float64
	fmt.Print("Masukkan dua bilangan yang akan dikalikan: ")
	fmt.Scan(&x, &y)
	hasil = x * y
	fmt.Printf("Hasil perkalian: %.f", hasil)
}

func hitungBagi() {
	var x, y, hasil float64
	fmt.Print("Masukkan dua bilangan yang akan dibagikan: ")
	fmt.Scan(&x, &y)
	hasil = x / y
	fmt.Printf("Hasil pembagian: %.1f", hasil)
}
