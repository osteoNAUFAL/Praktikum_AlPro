package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func insertionSortAsc(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		simpan := A[i]
		j := i - 1
		for j >= 0 && A[j] > simpan {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = simpan
	}
}

func binarySearch(A arrInt, n, x int) (langkah, idx int) {
	kiri, kanan := 0, n-1
	idx = -1

	for kiri <= kanan {
		langkah++
		tengah := (kiri + kanan) / 2

		if A[tengah] == x {
			idx = tengah
			break
		}
		if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return langkah, idx
}

func main() {
	var n, q, x int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	insertionSortAsc(&A, n)

	fmt.Print("Data terurut: ")
	printData(A, n)

	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&x)
		langkah, idx := binarySearch(A, n, x)

		if idx != -1 {
			fmt.Printf("Cari %d: ditemukan (indeks ke-%d, %d langkah)\n", x, idx, langkah)
		} else {
			fmt.Printf("Cari %d: tidak ditemukan (%d langkah)\n", x, langkah)
		}
	}
}
