package main

import "fmt"

func urutDua(a, b int) (int, int) {
	if a > b {
		return b, a
	}
	return a, b
}

func main() {
	var a, b int

	for {
		_, err := fmt.Scan(&a, &b)
		if err != nil {
			break
		}

		if a == b {
			break
		}

		x, y := urutDua(a, b)
		fmt.Println(x, y)
	}
}