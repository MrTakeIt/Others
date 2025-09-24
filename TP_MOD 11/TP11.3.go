package main

import "fmt"

const NMAX int = 10

type tabInt [NMAX]int

func main() {
	var data tabInt
	var nData, x1 int

	fmt.Scan(&nData)
	bacaData(&data, nData)
	fmt.Scan(&x1)
	x := binarySearch(data, nData, x1)
	cetakData(data, nData)
	if x != -1 {
		fmt.Printf("\nData ditemukan pada indeks ke-%d", x)
	} else {
		fmt.Printf("\nData tidak ditemukan")
	}
}

func bacaData(A *tabInt, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A tabInt, n int) {
	var i int
	fmt.Println("Data dalam array:")
	for i = 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
}

func binarySearch(A tabInt, n, x int) int {
	var left, right, mid, index int
	left = 0
	right = n - 1
	index = -1
	for left <= right && index == -1 {
		mid = (left + right) / 2
		if x < A[mid] {
			right = mid - 1
		} else if x > A[mid] {
			left = mid + 1
		} else {
			index = mid
		}
	}
	return index
}
