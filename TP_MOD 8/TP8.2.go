package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)
	fmt.Print(sumNumSeq(n))
}

func numSeq(n int) int {
	var hasilFaktorial int
	hasilFaktorial = 1
	for i := n; i >= 1; i-- {
		hasilFaktorial *= i
	}
	return hasilFaktorial
}

func sumNumSeq(n int) int {
	var hasilPenjumlahan int
	for i := 1; i <= n; i++ {
		hasilPenjumlahan += numSeq(i)
	}
	return hasilPenjumlahan
}
