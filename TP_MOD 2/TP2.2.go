package main

import "fmt"

type nabung struct {
	nama                     string
	persen, pendapatan, sisa float64
}

func main() {
	var tabung nabung
	fmt.Scan(&tabung.nama, &tabung.persen, &tabung.pendapatan, &tabung.sisa)
	if tabung.sisa == tabung.pendapatan*((100-tabung.persen)/100) {
		fmt.Printf("%s, kamu berhasil menabung sesuai target, %.f%% dari pendapatan kamu", tabung.nama, tabung.persen)
	} else if tabung.sisa > tabung.pendapatan*((100-tabung.persen)/100) {
		fmt.Printf("%s, kamu berhasil menabung melebihi target, %.f%% dari pendapatan kamu", tabung.nama, tabung.persen)
	} else {
		fmt.Printf("%s, kamu gagal menabung sesuai target, %.f%% dari pendapatan kamu", tabung.nama, tabung.persen)
	}
}