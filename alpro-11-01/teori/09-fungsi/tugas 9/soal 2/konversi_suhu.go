package main
import "fmt"

func konversi(C float64) (float64, float64, float64) {
	R := C * 4/5
	F := C * 9/5 + 32
	K := C + 273.15
	return R, F, K
}

func main() {
	var C float64
	fmt.Print("Masukkan suhu dalam Celcius: ")
	fmt.Scanln(&C)
	R, F, K := konversi(C)
	fmt.Println(R, F, K)
}