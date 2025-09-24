package main

import (
	"fmt"
)

func main() {
	var x int
	fmt.Scan(&x)
	printNum(x)
}

func printNum(x int) {
	if x > 1 {
		printNum(x - 1)
	}
	fmt.Print(x, " ")
}
