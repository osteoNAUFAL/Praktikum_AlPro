package main

import "fmt"

const NMAX = 50

type pengajuan struct {
	idAjuan    int
	organisasi string
	kapasitas  int
	status     string
}

type tabPengajuan [NMAX]pengajuan

func sortByID(T *tabPengajuan, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].idAjuan < T[idxMin].idAjuan {
				idxMin = j
			}
		}

		if idxMin != i {
			T[i], T[idxMin] = T[idxMin], T[i]
		}
	}
}

func cetakDaftar(T tabPengajuan, n int) {
	fmt.Println("Daftar Pengajuan")
	for i := 0; i < n; i++ {
		fmt.Printf("%d %s %d orang - %s\n",
			T[i].idAjuan, T[i].organisasi, T[i].kapasitas, T[i].status)
	}
}

func binarySearchID(T tabPengajuan, n, idCari int) int {
	kiri := 0
	kanan := n - 1

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].idAjuan == idCari {
			return tengah
		} else if idCari < T[tengah].idAjuan {
			kanan = tengah - 1
		} else {
			kiri = tengah + 1
		}
	}

	return -1
}

func prosesQuery(T tabPengajuan, n, q int) {
	fmt.Println("Hasil Pencarian")
	for i := 0; i < q; i++ {
		var idCari int
		fmt.Scan(&idCari)

		idx := binarySearchID(T, n, idCari)
		if idx == -1 {
			fmt.Printf("%d: ID pengajuan tidak ditemukan\n", idCari)
		} else {
			fmt.Printf("%d %s: Kap.%d - %s\n",
				T[idx].idAjuan, T[idx].organisasi, T[idx].kapasitas, T[idx].status)
		}
	}
}

func main() {
	var T tabPengajuan
	var n, q int

	fmt.Scan(&n, &q)
	if n < 1 || n > NMAX || q < 0 {
		return
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].idAjuan, &T[i].organisasi, &T[i].kapasitas, &T[i].status)
	}

	sortByID(&T, n)
	cetakDaftar(T, n)
	prosesQuery(T, n, q)
}