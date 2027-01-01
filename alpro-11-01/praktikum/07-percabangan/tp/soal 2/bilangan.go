package main

import "fmt"

func main() {
	var bil int
	fmt.Scan(&bil)

	if bil == 0 {
		fmt.Println("0 adalah bilangan nol")
		return
	}

	var paritas, tanda string
	if bil%2 == 0 {
		paritas = "Genap"
	} else {
		paritas = "Ganjil"
	}

	if bil > 0 {
		tanda = "Positif"
	} else {
		tanda = "Negatif"
	}

	fmt.Printf("%s, %s\n", paritas, tanda)
}