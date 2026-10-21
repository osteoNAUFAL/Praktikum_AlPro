package main

import "fmt"

func main() {
	var t int
	fmt.Println("Input t (jumlah transaksi): ")
	fmt.Scan(&t)

	totalPendapatan := 0
	for i := 1; i <= t; i++ {
		var jenisFilm, hari string
		var jumlahTiket int
		var totalHarga int
		var hargaSatuan int
		var diskon int

		fmt.Println("Input transaksi ke-%d (jenis, hari ,tiket) ", i)
		fmt.Scan(&jenisFilm, &hari, &jumlahTiket)

		if hari == "Senin" || hari == "Selasa" || hari == "Rabu" || hari == "Kamis" || hari == "Jumat" {
			if jenisFilm == "Reguler" {
				hargaSatuan = 30000
			} else if jenisFilm == "3D" {
				hargaSatuan = 35000
			} else if jenisFilm == "IMAX" {
				hargaSatuan = 40000
			}
		}
		if hari == "Sabtu" || hari == "Minggu" {
			if jenisFilm == "Reguler" {
				hargaSatuan = 40000
			} else if jenisFilm == "3D" {
				hargaSatuan = 45000
			} else if jenisFilm == "IMAX" {
				hargaSatuan = 50000
			}
		}
		totalHarga = hargaSatuan * jumlahTiket

		if jumlahTiket >= 5 {
			diskon = (totalHarga * 10) / 100
			totalHarga = totalHarga - diskon
		}
		fmt.Printf("Total harga transaksi ke-%d: %d\n", i, totalHarga)
		totalPendapatan = totalPendapatan + totalHarga
	}
	fmt.Printf("Total pendapatan: %d\n", totalPendapatan)
}
