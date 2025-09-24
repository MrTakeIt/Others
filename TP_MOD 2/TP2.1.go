package main

import "fmt"

type sisi struct {
	s, keliling, luas int
}

func main() {
	var persegi sisi
	var n, i int
	fmt.Scan(&n)
	for i = 1; i <= n; i++ {
		fmt.Scan(&persegi.s)
		persegi.keliling = 4 * persegi.s
		persegi.luas = persegi.s * persegi.s
		fmt.Println(persegi.keliling, persegi.luas)
	}
}