package main

import "fmt"

const NMAX = 100

type himpunan struct {
	tab [NMAX]int
	n   int
}

func ada(H himpunan, x int) bool {
	for i := 0; i < H.n; i++ {
		if H.tab[i] == x {
			return true
		}
	}
	return false
}

func irisan(A, B himpunan) himpunan {
	var C himpunan
	C.n = 0

	for i := 0; i < A.n; i++ {
		if ada(B, A.tab[i]) {
			C.tab[C.n] = A.tab[i]
			C.n++
		}
	}
	return C
}

func cetakHimpunan(nama string, H himpunan) {
	fmt.Printf("%s = {", nama)
	for i := 0; i < H.n; i++ {
		fmt.Print(H.tab[i])
		if i < H.n-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println("}")
}

func main() {
	A := himpunan{tab: [NMAX]int{11, 28, 33, 64, 95, 16, 100, 15}, n: 8}
	B := himpunan{tab: [NMAX]int{3, 11, 7, 28, 33, 6}, n: 6}

	hasil := irisan(A, B)
	cetakHimpunan("Irisan A dan B", hasil) // {11, 28, 33}
}