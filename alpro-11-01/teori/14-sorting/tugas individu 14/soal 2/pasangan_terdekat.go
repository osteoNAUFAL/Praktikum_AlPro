package main

import (
	"fmt"
	"sort"
)

func main() {
	var n int
	fmt.Scan(&n)

	data := make([]int, n)
	for i := range data {
		fmt.Scan(&data[i])
	}

	sort.Ints(data)

	first, second := data[0], data[1]
	minDistance := second - first

	for i := 1; i < n-1; i++ {
		distance := data[i+1] - data[i]
		if distance < minDistance {
			first, second = data[i], data[i+1]
			minDistance = distance
		}
	}

	fmt.Println(first, second, minDistance)
}