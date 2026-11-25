package main

import "fmt"

func hitungLuas(alas float64, tinggi float64, luas *float64) {
	*luas = 0.5 * alas * tinggi
}

func main() {
	var n int
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		var alas, tinggi, luas float64
		fmt.Scan(&alas, &tinggi)

		hitungLuas(alas, tinggi, &luas)
		fmt.Println(luas)
	}
}