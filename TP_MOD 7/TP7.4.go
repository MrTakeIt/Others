package main

import "fmt"

const NMAX int = 10

type tabInt [NMAX]int

func main() {
	var data tabInt
	var nData int
	baca(&data, &nData)
	cetak(data, nData)
	fmt.Printf("\n%d ",penjumlahan(data, nData))
	fmt.Print(rataRata(data, nData))
}

func baca(A *tabInt, n *int) {
	for *n < NMAX{
		fmt.Scan(&A[*n])
		if A[*n] == 0{
			break
		}
		if A[*n] < 0 {
			A[*n] = -A[*n]
		}
		*n++
	}
}

func cetak(A tabInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%d ", A[i])
	}
}

func penjumlahan(A tabInt, n int) int {
	var total int
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total
}

func rataRata(A tabInt, n int) float64 {
	if n == 0 {
		return 0
	}
	return float64(penjumlahan(A, n)) / float64(n)
}
