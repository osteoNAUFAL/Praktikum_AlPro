package main
import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	var daun, min int
	fmt.Scan(&daun)
	min = daun

	for i := 2; i <= n; i++ {
		fmt.Scan(&daun)
		if daun < min {
			min = daun
		}
	}
	fmt.Println(min)

}