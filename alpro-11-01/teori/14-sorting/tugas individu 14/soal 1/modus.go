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

	type mode struct {
		value     int
		frequency int
	}

	modes := make([]mode, 0)
	maxFrequency := 0

	for i := 0; i < n; {
		j := i + 1
		for j < n && data[j] == data[i] {
			j++
		}

		frequency := j - i
		if frequency > maxFrequency {
			maxFrequency = frequency
			modes = []mode{{value: data[i], frequency: frequency}}
		} else if frequency == maxFrequency {
			modes = append(modes, mode{value: data[i], frequency: frequency})
		}

		i = j
	}

	if len(modes) == 1 {
		fmt.Println(modes[0].value)
		return
	}

	for _, m := range modes {
		fmt.Println(m.value, m.frequency)
	}
}