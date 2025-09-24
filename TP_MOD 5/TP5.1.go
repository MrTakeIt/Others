package main

import "fmt"

func main() {
	var num int
	fmt.Scan(&num)
	fmt.Print(fibonacci(num))
}

func fibonacci(number int) int {
	if number == 1 || number == 2 {
		return 1
	} else {
		return fibonacci(number-1) + fibonacci(number-2)
	}
}
