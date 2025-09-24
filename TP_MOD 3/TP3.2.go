package main

import "fmt"

func main() {
	var x rune
	fmt.Scanf("%c", &x)
	caps := lowToUpper(x)
	fmt.Printf("%c", caps)
}

func lowToUpper(x rune) rune {
	return x - 32
}
