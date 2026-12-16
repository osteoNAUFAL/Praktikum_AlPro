package main

import "fmt"

const NMAX = 1000

type barang struct {
	nama  string
	harga int
}

type tabBarang [NMAX]barang

func inputBarang(A *tabBarang, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].nama, &A[i].harga)
	}
}

func selectionSort(A *tabBarang, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			panjangNama := len(A[j].nama)
			panjangMin := len(A[idxMin].nama)

			if panjangNama < panjangMin ||
				(panjangNama == panjangMin && A[j].nama < A[idxMin].nama) {
				idxMin = j
			}
		}

		if idxMin != i {
			A[i], A[idxMin] = A[idxMin], A[i]
		}
	}
}

func tampilBarang(A tabBarang, n int) {
	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Println(A[i].nama, A[i].harga)
	}
}

func main() {
	var n int
	var barangRumah tabBarang

	fmt.Scan(&n)
	if n < 1 || n > NMAX {
		return
	}

	inputBarang(&barangRumah, n)
	selectionSort(&barangRumah, n)
	tampilBarang(barangRumah, n)
}