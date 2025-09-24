package main

import "fmt"

func hitungMenang(g, k int, jm *int) {
	if g > k {
		*jm++
	}
}

func hitungDraw(g, k int, jd *int) {
	if g == k {
		*jd++
	}
}
func hitungKalah(g, k int, jk *int) {
	if g < k {
		*jk++
	}
}
func hitungJumGolKegolanSelisih(g, k int, jg, jk, jsg *int) {
	*jg += g
	*jk += k
	*jsg = *jg - *jk
}
func hitungJumPoint(jm, jd, jp *int) {
	*jp = (*jm * 3) + *jd
}
func main() {
	var n, i, gol, kegolan, jMenang, jDraw, jKalah, jPoint, jGol, jKegolan, jGolSelisih int
	fmt.Scan(&n)
	for i < n {
		fmt.Scan(&gol, &kegolan)
		hitungDraw(gol, kegolan, &jDraw)
		hitungMenang(gol, kegolan, &jMenang)
		hitungKalah(gol, kegolan, &jKalah)
		hitungJumGolKegolanSelisih(gol, kegolan, &jGol, &jKegolan, &jGolSelisih)
		hitungJumPoint(&jMenang, &jDraw, &jPoint)
		i++
	}
	fmt.Println(n, jMenang, jDraw, jKalah, jGol, jKegolan, jGolSelisih, jPoint)
}
