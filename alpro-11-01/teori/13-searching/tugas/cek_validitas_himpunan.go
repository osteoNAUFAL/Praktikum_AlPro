package main

import "fmt"

const NMAX = 100

type himpunan struct {
	tab [NMAX]int
	n   int
}

func valid(H himpunan) bool {
	var frek [1001]int

	for i := 0; i < H.n; i++ {
		val := H.tab[i]
		frek[val]++
		if frek[val] > 1 {
			return false
		}
	}
	return true
}

func main() {
	A := himpunan{tab: [NMAX]int{11, 28, 33, 64, 95, 16}, n: 6}
	B := himpunan{tab: [NMAX]int{11, 28, 33, 64, 95, 16, 100, 28, 33, 64, 95, 16}, n: 12}

	fmt.Println("A valid?", valid(A)) 
	fmt.Println("B valid?", valid(B)) 
}