# <h1 align="center">Tugas Pendahuluan Modul 13 - Searching & Sorting</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		digitI := puluhan(A[i])
		digitIdx := puluhan(A[idx])
		if digitI > digitIdx || (digitI == digitIdx && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		digitI := puluhan(A[i])
		digitIdx := puluhan(A[idx])
		if digitI < digitIdx || (digitI == digitIdx && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	idxMax := idxPuluhanMax(A, n)
	idxMin := idxPuluhanMin(A, n)

	fmt.Println("Digit puluhan terbesar:", A[idxMax])
	fmt.Println("Digit puluhan terkecil:", A[idxMin])
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching&sorting/images/digitpuluhan.png)


#### Deskripsi
Program ini membaca n bilangan bulat ke dalam array arrInt berkapasitas 100, lalu mengekstrak digit puluhan setiap elemen menggunakan fungsi puluhan. Pencarian indeks ekstrem dilakukan oleh idxPuluhanMax dan idxPuluhanMin dengan aturan tie-breaker memilih nilai bilangan yang lebih besar jika digit puluhannya sama, kemudian hasilnya dicetak di main.

### 2. lomba.go

```go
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
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching&sorting/images/lomba.png)


#### Deskripsi
Program ini menyimpan data n peserta lomba (id, nama, nilai, durasi) ke dalam array struct TabPeserta berkapasitas MAX = 100. Fungsi idxTerbaik mencari nilai tertinggi dengan tie-breaker durasi tercepat, idxTerendah mencari nilai terendah dengan tie-breaker durasi terlama, dan diAtasRataRata menghitung banyaknya peserta yang nilainya melampaui rata-rata kelas.

## Kesimpulan
Berdasarkan pengerjaan Tugas Pendahuluan Modul 13 pada bahasa Go, pencarian ekstrem berbasis indeks dengan kriteria majemuk dan aturan tie-breaker efektif untuk menyeleksi data baik pada array primitif (digitpuluhan.go) maupun array struct (lomba.go). Selain itu, pemisahan logika komparasi dan agregasi ke dalam fungsi khusus membuat hasil evaluasi—seperti digit puluhan ekstrem, peringkat peserta, serta jumlah peserta di atas rata-rata—lebih terstruktur dan mudah diverifikasi.