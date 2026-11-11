package main
import "fmt"

func digitTidakMenurun(bilangan int) bool {
	digitKanan := 10
	for bilangan > 0 {
		digit := bilangan % 10
		if digit > digitKanan {
			return false
		}
		digitKanan = digit
		bilangan /= 10
	}
	return true
}

func jumlahDigitPrima(bilangan int) bool {
	jumlah := 0
	for bilangan > 0 {
		jumlah += bilangan % 10
		bilangan /= 10
	}

	if jumlah < 2 {
		return false
	}
	for pembagi := 2; pembagi*pembagi <= jumlah; pembagi++ {
		if jumlah%pembagi == 0 {
			return false
		}
	}
	return true
}

func main() {
	var l, r int
	if _, err := fmt.Scan(&l, &r); err != nil {
		return
	}

	banyak := 0
	for bilangan := l; ; bilangan++ {
		if digitTidakMenurun(bilangan) && jumlahDigitPrima(bilangan) {
			banyak++
		}
		if bilangan == r {
			break
		}
	}

	fmt.Println(banyak)
}