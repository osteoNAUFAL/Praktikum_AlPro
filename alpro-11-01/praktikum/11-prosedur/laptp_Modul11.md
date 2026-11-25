# <h1 align="center">Tugas Pendahuluan Modul 11 - Prosedur</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

### 1. sekolah.go

```go
package main

import "fmt"

const NMAX = 1001

type tabMurid [NMAX]string

func cariMurid(T tabMurid, n int, nama string, posisi *int, ketemu *bool) {
	*ketemu = false
	*posisi = 0
	for i := 0; i < n; i++ {
		if T[i] == nama {
			*ketemu = true
			*posisi = i + 1
			return
		}
	}
}

func hitungHuruf(T tabMurid, n int, h byte, jumlah *int) {
	*jumlah = 0
	for i := 0; i < n; i++ {
		if len(T[i]) > 0 && T[i][0] == h {
			*jumlah++
		}
	}
}

func main() {
	var T tabMurid
	var n int
	var nama string
	var posisi, jumlah int
	var ketemu bool

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&nama)

	cariMurid(T, n, nama, &posisi, &ketemu)

	var hurufAwal byte
	if len(nama) > 0 {
		hurufAwal = nama[0]
	}
	hitungHuruf(T, n, hurufAwal, &jumlah)

	if ketemu {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", posisi)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}
	fmt.Printf("Jumlah murid dengan huruf awal %c: %d\n", hurufAwal, jumlah)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/11-prosedur/images/sekolah.png)


#### Deskripsi
Program ini menyimpan daftar nama murid ke dalam array tabMurid berkapasitas NMAX = 1001, lalu membaca n nama murid dan nama yang dicari. Prosedur cariMurid memeriksa apakah nama ada pada T[0..n-1] dan mengisi parameter out ketemu serta posisi (urutan absen mulai dari 1, menggunakan kemunculan pertama jika ada yang sama) melalui pointer. Prosedur hitungHuruf menghitung banyaknya nama pada T[0..n-1] yang karakter pertamanya ([0]) sama dengan huruf awal nama yang dicari, lalu di main hasilnya dicetak sesuai format dua baris keluaran.

## Kesimpulan
Berdasarkan pengerjaan tugas pendahuluan Modul 11 mengenai prosedur pada bahasa Go, penggunaan prosedur dengan parameter masukan (in) dan parameter keluaran (out) berbasis pointer terbukti efektif untuk memisahkan logika pencarian data (cariMurid) dan perhitungan frekuensi karakter awal (hitungHuruf) dari alur program utama. Melalui dereferensi pointer (*ketemu, *posisi, *jumlah), perubahan hasil pemrosesan di dalam prosedur dapat dikembalikan secara langsung ke fungsi pemanggil (main) untuk menampilkan status pendaftaran murid, nomor urut absen, serta jumlah nama berawalan huruf yang sama secara tepat.