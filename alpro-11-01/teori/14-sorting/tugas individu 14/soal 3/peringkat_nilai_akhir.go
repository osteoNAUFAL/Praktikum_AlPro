package main

import (
	"fmt"
	"math"
	"sort"
)

type student struct {
	name       string
	finalGrade float64
}

func main() {
	var n int
	fmt.Scan(&n)

	students := make([]student, n)
	for i := range students {
		var uts, uas, tugas float64
		fmt.Scan(&students[i].name, &uts, &uas, &tugas)
		students[i].finalGrade = 0.3*uts + 0.4*uas + 0.3*tugas
	}

	sort.Slice(students, func(i, j int) bool {
		if math.Abs(students[i].finalGrade-students[j].finalGrade) < 1e-9 {
			return students[i].name < students[j].name
		}
		return students[i].finalGrade > students[j].finalGrade
	})

	for _, s := range students {
		fmt.Printf("%s %g\n", s.name, s.finalGrade)
	}
}