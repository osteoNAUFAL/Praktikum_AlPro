package main

import "fmt"

func main() {
	var nilai int

	// Perulangan while menggunakan for kondisi untuk input berulang sampai bernilai -1
	for {
		fmt.Print("Masukkan nilai Anda: ")
		fmt.Scan(&nilai)

		if nilai < 0 {
			fmt.Println("Program selesai.")
			break
		}

		if nilai >= 60 {
			fmt.Println("Anda lulus ujian.")
		} else {
			fmt.Println("Anda tidak lulus ujian.")
		}
	}
}
