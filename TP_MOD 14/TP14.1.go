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
	bacaData(&data, &nData)
	bacaData(&data, &nData)
	bacaData(&data, &nData)
	bacaData(&data, &nData)
	cetakData(data, nData)
}

func bacaData(data *tabInt, nData *int) {
	var temp int
	fmt.Scan(&temp)
	if *nData < NMAX {
		data[*nData] = temp
		*nData++
	} else {
		fmt.Println("Array penuh")
	}
}

func cetakData(data tabInt, nData int) {
	for i := 0; i < *&nData; i++ {
		fmt.Print(data[i], " ")
	}
	fmt.Println()
}
