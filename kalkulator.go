package main

import (
	"fmt"
)

func main() {
	var angka1, angka2 float64
	var operator string

	fmt.Println("Selamat datang di kalkulator sederhana!")

	fmt.Print("Masukan angka pertama: ")
	fmt.Scan(&angka1)

	fmt.Print("Masukan angka kedua: ")
	fmt.Scan(&angka2)

	fmt.Print("Masukan Operator (+, -, *, /): ")
	fmt.Scan(&operator)

	var hasilTambah, hasilKurang, hasilKali, hasilBagi float64

	hasilTambah = angka1 + angka2
	hasilKurang = angka1 - angka2
	hasilKali = angka1 * angka2

	switch operator {
	case "+":
		fmt.Println("Hasil penjumlahan:", hasilTambah)
	case "-":
		fmt.Println("Hasil pengurangan:", hasilKurang)
	case "*":
		fmt.Println("Hasil perkalian:", hasilKali)
	case "/":
		if angka2 != 0 {
			hasilBagi = angka1 / angka2
			fmt.Println("Hasil pembagian:", hasilBagi)
		} else {
			fmt.Println("Error: Pembagian dengan nol tidak diperbolehkan.")
		}
	default:
		fmt.Println("Operator tidak valid. Silakan gunakan +, -, *, atau /.")
	}
}
