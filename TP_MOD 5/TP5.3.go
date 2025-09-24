package main

import "fmt"

func main() {
	var num int
	fmt.Scan(&num)
	fmt.Println(faktorial(num))
}
	
func faktorial(number int) int {
	if number == 1 || number == 0 {
		return 1
	} else {
		return number * faktorial(number-1)
	}
}
