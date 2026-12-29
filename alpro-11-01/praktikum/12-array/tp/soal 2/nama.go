package main

import "fmt"

const NMAX = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	if p < 1 || p > *n+1 || *n >= NMAX {
		return
	}
	idx := p - 1
	for i := *n; i > idx; i-- {
		A[i] = A[i-1]
	}
	A[idx] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	if q < 1 || q > *n || *n <= 0 {
		return
	}
	idx := q - 1
	for i := idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	bacaData(&A, n)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	fmt.Scan(&p, &x)
	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	fmt.Scan(&q)
	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}