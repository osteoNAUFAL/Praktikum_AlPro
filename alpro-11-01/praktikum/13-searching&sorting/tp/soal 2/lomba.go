package main

import "fmt"

const MAX = 100

type Peserta struct {
	id     string
	nama   string
	nilai  int
	durasi int
}

type TabPeserta [MAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func diAtasRataRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rataRata := float64(total) / float64(n)

	jumlah := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rataRata {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	var n int
	var T TabPeserta

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	terbaik := idxTerbaik(T, n)
	terendah := idxTerendah(T, n)

	fmt.Printf("Peserta terbaik: %s %s %d %d\n", T[terbaik].id, T[terbaik].nama, T[terbaik].nilai, T[terbaik].durasi)
	fmt.Printf("Peserta dengan nilai terendah: %s %s %d %d\n", T[terendah].id, T[terendah].nama, T[terendah].nilai, T[terendah].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", diAtasRataRata(T, n))
}