package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)
	fmt.Print(fibolagifibolagi(n))
}

func fibolagifibolagi(n int) int {
	if n == 1 {
		return 6
	} else if n == 2 {
		return 7
	}
	return fibolagifibolagi(n-1) + fibolagifibolagi(n-2)
}