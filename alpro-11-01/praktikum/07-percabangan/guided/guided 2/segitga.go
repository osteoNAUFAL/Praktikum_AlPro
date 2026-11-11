package main
import "fmt"

func main(){
	var a, b, c int

	fmt.Print("Masukkan panjang sisi pertama: ")
	fmt.Scanln(&a)
	fmt.Print("Masukkan panjang sisi kedua: ")
	fmt.Scanln(&b)
	fmt.Print("Masukkan panjang sisi ketiga: ")
	fmt.Scanln(&c)

	if a == b && b == c {
		fmt.Println("Segitiga sama sisi")
	} else if a == b || b == c || a == c {
		fmt.Println("Segitiga sama kaki")
	} else {
		fmt.Println("Segitiga sembarang")
	}
}