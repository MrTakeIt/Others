package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)
	cetakBaris(n)
}

func cetakBaris(n int) {
	if n == 2 {
		fmt.Print(2)
	} else if n%2 != 0 {
		cetakBaris(n - 1)
	} else if n%2 == 0 {
		fmt.Print(n, ", ")
		cetakBaris(n - 1)
	}
}