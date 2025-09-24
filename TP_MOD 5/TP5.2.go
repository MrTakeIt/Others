package main

import "fmt"

func main() {
	var x, y int
	fmt.Scanln(&x, &y)
	fmt.Println(fungsi(x, y))
}

func fungsi(a, b int) int {
	if b == 0 {
		return a
	} else {
		return (fungsi(b, a%b))
	}
}
