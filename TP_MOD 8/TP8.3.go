package main

import "fmt"

func main() {
	var n, i, angkatan int
	var nama, status string
	fmt.Scan(&n)
	fmt.Println("			DATA")
	fmt.Println("___________________________________________________")
	for i < n {
		inpData(&nama, &status, &angkatan)
		outputData(nama, status, angkatan)
		i++
	}
}

func inpData(nama, status *string, angkatan *int) {
	fmt.Scan(nama, status, angkatan)
}

func outputData(nama, status string, angkatan int) {
	fmt.Printf("| %s\t| %s\t| %d\t|\n", nama, status, angkatan)
}
