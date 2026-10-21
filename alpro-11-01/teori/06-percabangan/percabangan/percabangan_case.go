package main
import "fmt"

func main(){
	lamp_status := "Kuning"

	if lamp_status == "Merah"{
		fmt.Println("Lampu Merah, Silahkan Berhenti")
	} else if lamp_status == "Kuning"{
		fmt.Println("Lampu Kuning, Harap Hati-hati")
	} else if lamp_status == "Hijau"{
		fmt.Println("Lampu Hijau, Silahkan Jalan")
	}
}