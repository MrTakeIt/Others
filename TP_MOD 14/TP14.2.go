package main

import "fmt"

const NMAX int = 5

type tabInt [NMAX]int

func main() {
	var data tabInt
	var nData int
	nData = 0
	bacaData(&data, &nData)
	bacaData(&data, &nData)
	cetakData(data, nData)
	hapusData(&data, &nData)
	cetakData(data, nData)
	hapusData(&data, &nData)
	cetakData(data, nData)
	hapusData(&data, &nData)
	cetakData(data, nData)
}

func bacaData(A *tabInt, n *int) {
	var temp int
	fmt.Scan(&temp)
	if *n < NMAX {
		A[*n] = temp
		*n++
	} else {
		fmt.Println("Array penuh")
	}
}

func cetakData(A tabInt, n int) {
	if n == 0 {
		fmt.Println("Array kosong")
	} else {
		for i := 0; i < n; i++ {
			fmt.Print(A[i], " ")
		}
		fmt.Println()
	}
}

func hapusData(A *tabInt, n *int) {
	if *n == 0 {
		fmt.Println("Array tidak bisa dihapus")
	} else {
		*n--
	}

}
