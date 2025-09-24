package main

import "fmt"

func hitungLuasKelilingLingkaran(r float64, ll, kl *float64) {
	const pi = 3.14
	*ll = pi * r * r
	*kl = 2 * pi * r
}
func hitungLuasKelilingPersegi(s float64, lp, kp *float64) {
	*lp = s * s
	*kp = 4 * s
}
func hitungTotal(lp, kp, ll, kl float64, totLuas, totKeliling *float64) {
	*totLuas = lp + ll
	*totKeliling = kp + kl
}
func main() {
	var r, s float64
	var lPersegi, lLingkaran, kPersegi, kLingkaran, tLuas, tKeliling float64
	fmt.Scan(&r, &s)
	for r != 0.0 {
		hitungLuasKelilingLingkaran(r, &lLingkaran, &kLingkaran)
		hitungLuasKelilingPersegi(s, &lPersegi, &kPersegi)
		hitungTotal(lPersegi, kPersegi, lLingkaran, kLingkaran, &tLuas, &tKeliling)
		fmt.Printf("%.2f %.2f %.2f %.2f %.2f %.2f %.2f %.2f\n", r, s, lLingkaran, lPersegi, kLingkaran, kPersegi, tLuas, tKeliling)
		fmt.Scan(&r, &s)
	}
}
