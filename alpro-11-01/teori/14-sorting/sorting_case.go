package main

import "fmt"

const NMAX = 100

type tabInt [NMAX]int

func mengurutkan(A *tabInt, N int) {
	pass := 1
	for pass <= N-1 {
		idx := pass - 1
		i := pass
		for i < N {
			if A[idx] < A[i] {
				idx = i
			}
			i++
		}
		temp := A[pass-1]
		A[pass-1] = A[idx]
		A[idx] = temp
		pass++
	}
}

func cetakArray(A tabInt, N int) {
	for i := 0; i < N; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func main() {
	var A tabInt
	var N int

	fmt.Scan(&N)
	for i := 0; i < N; i++ {
		fmt.Scan(&A[i])
	}

	mengurutkan(&A, N)
	cetakArray(A, N)
}
