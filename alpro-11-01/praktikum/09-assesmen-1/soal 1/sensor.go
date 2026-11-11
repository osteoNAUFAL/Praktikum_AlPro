package main
import "fmt"

func main() {
	var sebelumnya int
	if _, err := fmt.Scan(&sebelumnya); err != nil {
		return
	}

	tertinggi := sebelumnya
	terendah := sebelumnya
	jumlah := float64(sebelumnya)
	banyakData := 1

	for {
		var kelembapan int
		if _, err := fmt.Scan(&kelembapan); err != nil {
			break
		}
		if kelembapan == sebelumnya {
			break
		}

		if kelembapan > tertinggi {
			tertinggi = kelembapan
		}
		if kelembapan < terendah {
			terendah = kelembapan
		}
		jumlah += float64(kelembapan)
		banyakData++
		sebelumnya = kelembapan
	}

	fmt.Printf("%d %d %.2f\n", tertinggi, terendah, jumlah/float64(banyakData))
}