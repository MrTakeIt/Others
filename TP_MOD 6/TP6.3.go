package main

import "fmt"

const Ubin int = 30 * 30

func main() {
	var l, w int
	fmt.Scan(&l, &w)
	conversionToCm(&l, &w)
	rA := calRoom(l, w)
	tN := countTiles(rA)
	updateTiles(&tN, rA)
	fmt.Printf("You need: %d tiles", tN)
}

func conversionToCm(l, w *int) {
	*l = *l * 100
	*w = *w * 100
}

func countTiles(roomArea int) int {
	return roomArea / Ubin
}
func calRoom(l, w int) int {
	return l * w
}
func isMore(roomArea int) bool {
	if roomArea%Ubin != 0 {
		return true
	} else {
		return false
	}
}
func updateTiles(tilesNeeded *int, rA int) {
	if isMore(rA) {
		*tilesNeeded = *tilesNeeded + 1
	}
}
