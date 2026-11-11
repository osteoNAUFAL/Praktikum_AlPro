package main

import "fmt"

func denom(n int) (int, int, int) {
	lembar10k := n / 10000
	sisa := n % 10000

	lembar2k := sisa / 2000
	sisa = sisa % 2000

	lembar1k := sisa / 1000

	return lembar10k, lembar2k, lembar1k
}

func main() {
	var n int

	fmt.Println("Masukkan nominal uang: ")
	fmt.Scanln(&n)

	lembar10k, lembar2k, lembar1k := denom(n)
	
	fmt.Println(lembar10k, lembar2k, lembar1k)
}