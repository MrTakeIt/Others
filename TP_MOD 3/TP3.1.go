package main

import "fmt"

func main() {
	var cAwal, cAkhir, step float64
	fmt.Scan(&cAwal, &cAkhir, &step)
	fmt.Println("Celcius	Reamur	Fahrenheit	Kelvin")
	for cAwal <= cAkhir {
		Reamur, Fahrenheit, Kelvin := konversiSuhu(cAwal)
		fmt.Printf("%.2f\t%.2f\t%.2f\t\t%.2f\n", cAwal, Reamur, Fahrenheit, Kelvin)
		cAwal += step
	}
}

func konversiSuhu(cAwal float64) (Reamur float64, Fahrenheit float64, Kelvin float64) {
	Reamur = 4.0 / 5.0 * cAwal
	Fahrenheit = 9.0/5.0*cAwal + 32
	Kelvin = cAwal + 273
	return
}