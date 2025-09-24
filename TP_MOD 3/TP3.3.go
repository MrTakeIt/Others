package main

import "fmt"

func main() {
	var N, M int
	fmt.Scan(&N, &M)
	benar := cekBilangan(N, M)
	fmt.Print(benar)
}

func cekBilangan(N int, M int) (benar string) {
	var x int
	benar = "TIDAK"
	for N > 0 {
		x = N
		x %= 10
		N /= 10
		if x == M {
			benar = "YA"
		}
	}
	return
}