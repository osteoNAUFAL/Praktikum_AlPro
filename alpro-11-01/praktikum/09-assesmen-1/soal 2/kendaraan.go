package main
import "fmt"

func main() {
	jumlahMotor := 0
	jumlahMobil := 0
	jumlahTrukBus := 0

baca:
	for {
		var tipe string
		if _, err := fmt.Scan(&tipe); err != nil {
			break
		}

		switch tipe {
		case "M":
			jumlahMotor++
		case "K":
			jumlahMobil++
		case "T":
			jumlahTrukBus++
		default:
			break baca
		}
	}

	fmt.Printf("Tipe M = %d\nTipe K = %d\nTipe T = %d\n", jumlahMotor, jumlahMobil, jumlahTrukBus)
}