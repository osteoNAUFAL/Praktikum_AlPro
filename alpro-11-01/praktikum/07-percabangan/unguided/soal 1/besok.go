package main

import "fmt"

func isKabisat(tahun int) bool {
	return (tahun%400 == 0) || (tahun%4 == 0 && tahun%100 != 0)
}

func jumlahHari(bulan, tahun int) int {
	switch bulan {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isKabisat(tahun) {
			return 29
		}
		return 28
	default:
		return 0
	}
}

func main() {
	var tanggal, bulan, tahun int
	fmt.Scan(&tanggal, &bulan, &tahun)

	maxHari := jumlahHari(bulan, tahun)
	if tahun <= 0 || maxHari == 0 || tanggal < 1 || tanggal > maxHari {
		fmt.Println("Tanggal tidak valid")
		return
	}

	besokTgl := tanggal + 1
	besokBln := bulan
	besokThn := tahun

	if besokTgl > maxHari {
		besokTgl = 1
		besokBln++
		if besokBln > 12 {
			besokBln = 1
			besokThn++
		}
	}

	fmt.Println("Tanggal valid")
	fmt.Printf("%d/%d/%d\n", besokTgl, besokBln, besokThn)
}