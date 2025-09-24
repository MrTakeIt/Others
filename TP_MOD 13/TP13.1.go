package main

import "fmt"

const NMAX int = 99

type tabINt [NMAX]int

func main() {
	var data tabINt
	var nData int
	fmt.Scan(&nData)
	bacaData(&data, nData)
	cetakData(&data, nData)
	insertionSort(&data, nData)
	cetakData(&data, nData)
}
func insertionSort(A *tabINt, N int) {
	var i, temp, pass int
	for pass < N {
		i = pass
		temp = A[pass]
		for i > 0 && temp < A[i-1] {
			A[i] = A[i-1]
			i--
		}
		A[i] = temp
		pass++
	}
}

func bacaData(A *tabINt, N int) {
	var i int
	for i = 0; i < N; i++ {
		fmt.Scan(&A[i])
	}
}
func cetakData(A *tabINt, N int) {
	var i int
	for i = 0; i < N; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()
}
