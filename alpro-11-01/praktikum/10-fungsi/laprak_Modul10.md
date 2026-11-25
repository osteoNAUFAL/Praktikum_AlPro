# <h1 align="center">Laporan Praktikum Modul 10 - Fungsi</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

## Dasar Teori

### A. Konsep Fungsi dalam Bahasa Pemrograman Go
Fungsi (*function*) adalah blok kode terpisah dan terstruktur yang dirancang untuk menjalankan satu tugas spesifik dan dapat dipanggil berulang kali dari bagian program lain maupun dari dalam fungsi lainnya. Menurut Donovan & Kernighan (2015), fungsi memungkinkan pengembang memecah permasalahan pemrograman yang besar menjadi sub-masalah yang lebih kecil, terkelola, serta terisolasi dari detail implementasi bagian lain. Dalam bahasa Go, fungsi merupakan warga kelas satu (*first-class citizens*) yang memiliki tanda tangan (*signature*) berupa nama fungsi, daftar parameter beserta tipe datanya, serta tipe nilai kembalian (*return value*).

### B. Struktur, Parameter, dan Nilai Kembalian Fungsi di Go

#### 1. Deklarasi Fungsi dan Parameter
Sebuah fungsi di Go dideklarasikan menggunakan kata kunci `func` diikuti nama fungsi, daftar parameter masukan di dalam tanda kurung `()`, dan tipe data keluarannya. Apabila terdapat beberapa parameter berurutan dengan tipe data yang sama (seperti `T tabPlayer, n int` atau parameter bertipe sama seperti `a, b int`), penulisan tipe datanya dapat disingkat. Secara bawaan (*default*), Go menerapkan mekanisme *pass-by-value*, artinya salinan nilai argumen dikirim ke dalam parameter fungsi sehingga perubahan nilai di dalam fungsi tidak memengaruhi variabel asli di pemanggil, kecuali jika yang dikirimkan berupa pointer atau tipe referensi.

#### 2. Nilai Kembalian (*Return Value*) dan Komposisi Fungsi
Berbeda dengan prosedur yang tidak mengembalikan nilai secara langsung, fungsi di Go mengembalikan satu atau lebih nilai ke pemanggilnya menggunakan pernyataan `return` sesuai tipe keluaran yang dideklarasikan pada header fungsi. Menurut Dokumentasi Resmi Bahasa Go (2026), nilai kembalian dari suatu fungsi dapat langsung disimpan ke dalam variabel, digunakan dalam ekspresi aritmatika maupun kondisi percabangan, atau dipanggil kembali di dalam fungsi lain (*function composition*), seperti pemanggilan fungsi `kategori()` di dalam fungsi `hitungKategori()`.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. player.go

```go
package main

import "fmt"

const NMAX = 999

type player struct {
	nickname string
	score    int
}

type tabPlayer [NMAX]player

func rataRata(T tabPlayer, n int) float64 {
	if n <= 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].score
	}
	return float64(total) / float64(n)
}

func idxTertinggi(T tabPlayer, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if T[i].score > T[idxMax].score {
			idxMax = i
		}
	}
	return idxMax
}

func hitungDiAtas(T tabPlayer, n int, batas float64) int {
	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].score) > batas {
			count++
		}
	}
	return count
}

func main() {
	var T tabPlayer
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nickname, &T[i].score)
	}

	avg := rataRata(T, n)
	idxBest := idxTertinggi(T, n)
	aboveAvg := hitungDiAtas(T, n, avg)

	fmt.Printf("Rata-rata skor: %.2f\n", avg)
	fmt.Printf("Player terbaik: %s (%d)\n", T[idxBest].nickname, T[idxBest].score)
	fmt.Printf("Jumlah player di atas rata-rata: %d\n", aboveAvg)
}
```
#### Deskripsi
Pada bagian guided (player.go), diimplementasikan program pengolahan data skor turnamen game menggunakan tipe bentukan player (nickname dan score) serta array statis tabPlayer berkapasitas NMAX = 999. Seluruh proses pengolahan data dipisahkan ke dalam tiga fungsi bernilai kembalian: rataRata untuk menghitung rata-rata skor bertipe float64, idxTertinggi untuk mencari indeks pemain dengan skor tertinggi menggunakan perbandingan ketat > agar memilih kemunculan pertama saat terjadi seri, serta hitungDiAtas untuk menghitung banyaknya pemain yang memiliki skor melebihi nilai rata-rata. Hasil eksekusi menunjukkan ketiga fungsi berhasil dipanggil dari main() dan menampilkan rata-rata skor terformat dua angka di belakang koma (%.2f), identitas pemain terbaik, serta jumlah pemain di atas rata-rata secara akurat.


<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. gempa.go

```go
package main

import "fmt"

const NMAX = 999

type gempa struct {
	nama      string
	tahun     int
	magnitudo float64
}

type tabGempa [NMAX]gempa

func kategori(m float64) string {
	if m < 4.0 {
		return "Minor"
	} else if m < 6.0 {
		return "Sedang"
	} else if m < 7.0 {
		return "Kuat"
	}
	return "Besar"
}

func rataMagnitudo(T tabGempa, n int) float64 {
	if n <= 0 {
		return 0
	}
	total := 0.0
	for i := 0; i < n; i++ {
		total += T[i].magnitudo
	}
	return total / float64(n)
}

func idxTerkuat(T tabGempa, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if T[i].magnitudo > T[idxMax].magnitudo {
			idxMax = i
		}
	}
	return idxMax
}

func hitungKategori(T tabGempa, n int, k string) int {
	count := 0
	for i := 0; i < n; i++ {
		if kategori(T[i].magnitudo) == k {
			count++
		}
	}
	return count
}

func main() {
	var T tabGempa
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].magnitudo)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %.1f %s\n", T[i].nama, T[i].tahun, T[i].magnitudo, kategori(T[i].magnitudo))
	}

	avg := rataMagnitudo(T, n)
	idxStrongest := idxTerkuat(T, n)
	besarCount := hitungKategori(T, n, "Besar")

	fmt.Printf("Rata-rata magnitudo: %.2f\n", avg)
	fmt.Printf("Gempa terkuat: %s %d %.1f\n", T[idxStrongest].nama, T[idxStrongest].tahun, T[idxStrongest].magnitudo)
	fmt.Printf("Jumlah gempa kategori Besar: %d\n", besarCount)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/10-fungsi/images/gempa.png)


#### Deskripsi
Pada bagian unguided (gempa.go), dibuat program klasifikasi dan analisis data gempa bumi menggunakan tipe struct gempa (nama, tahun, magnitudo) serta array tabGempa berkapasitas NMAX = 999. Program menerapkan empat fungsi modular: kategori untuk mengklasifikasikan magnitudo ke dalam kategori Minor, Sedang, Kuat, atau Besar; rataMagnitudo untuk menghitung rata-rata seluruh magnitudo gempa; idxTerkuat untuk menemukan indeks gempa dengan magnitudo terbesar pertama; serta hitungKategori yang memanggil fungsi kategori di dalamnya untuk menghitung banyaknya gempa berkategori "Besar". Berdasarkan hasil pengujian, program berhasil mencetak daftar gempa beserta kategorinya dengan format magnitudo satu angka di belakang koma (%.1f), rata-rata magnitudo (%.2f), informasi gempa terkuat, dan total gempa kategori Besar dengan tepat.


<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
Berdasarkan praktikum Modul 10 mengenai fungsi pada bahasa pemrograman Go, dapat disimpulkan bahwa penerapan fungsi dengan parameter dan nilai kembalian (return value) mampu memecah logika pengolahan data terstruktur (array of struct) menjadi modul-modul kecil yang jelas, terisolasi, dan mudah digunakan ulang. Penggunaan fungsi untuk kalkulasi agregat (rataRata, rataMagnitudo), pencarian indeks ekstrem (idxTertinggi, idxTerkuat), klasifikasi nilai (kategori), hingga pemanggilan fungsi di dalam fungsi lain (hitungKategori yang memanggil kategori) menjadikan struktur program utama (main) jauh lebih ringkas, mudah dibaca, dan mudah diuji.

## Referensi
1. Donovan, A. A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley Professional. Diakses pada 25 November 2026 melalui https://www.gopl.io/
2. The Go Authors. (2026). Effective Go: Functions. Google. Diakses pada 25 November 2026 melalui https://go.dev/doc/effective_go#functions
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
