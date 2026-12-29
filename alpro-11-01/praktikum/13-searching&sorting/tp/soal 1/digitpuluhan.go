package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		digitI := puluhan(A[i])
		digitIdx := puluhan(A[idx])
		if digitI > digitIdx || (digitI == digitIdx && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		digitI := puluhan(A[i])
		digitIdx := puluhan(A[idx])
		if digitI < digitIdx || (digitI == digitIdx && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	idxMax := idxPuluhanMax(A, n)
	idxMin := idxPuluhanMin(A, n)

	fmt.Println("Digit puluhan terbesar:", A[idxMax])
	fmt.Println("Digit puluhan terkecil:", A[idxMin])
}