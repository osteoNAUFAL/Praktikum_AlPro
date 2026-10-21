# <h1 align="center">Laporan Praktikum Modul 05 - Perulangan For</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

## Dasar Teori

### A. Konsep Perulangan For dalam Bahasa Go
Struktur perulangan (*looping*) merupakan sintaks yang digunakan untuk mengeksekusi blok kode secara berulang selama suatu kondisi tertentu bernilai benar (*true*). Menurut Donovan & Kernighan (2015), bahasa pemrograman Go hanya memiliki satu jenis konstruksi perulangan yaitu `for`, yang dapat difungsikan untuk berbagai pola perulangan seperti perulangan standar dengan tiga komponen (*initialization*, *condition*, dan *post statement*) maupun perulangan berbasis kondisi tunggal layaknya perulangan `while`.
### B. Komponen dan Penerapan Perulangan di Go

#### 1. Komponen Utama Perulangan For
Perulangan `for` standar terdiri atas tiga bagian utama yang dipisahkan oleh tanda titik koma, yaitu statement inisialisasi untuk menyiapkan variabel pencacah (*counter*), ekspresi kondisi boolean yang dievaluasi sebelum setiap iterasi dijalankan, serta *post statement* yang dieksekusi di akhir tiap iterasi untuk memperbarui nilai variabel pencacah.

#### 2. Akumulasi dan Pencarian Nilai Ekstrem
Dalam penerapannya, perulangan sering dikombinasikan dengan teknik akumulasi nilai untuk melakukan penjumlahan berulang maupun struktur percabangan `if` untuk membandingkan serta mencari nilai maksimum (*max*) atau minimum dari sekumpulan data masukan.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. tabungan.go

```go
package main

import "fmt"

func main() {
	var a, b, n int
	fmt.Scan(&a, &b, &n)

	total := 0
	tabunganHariIni := a

	for i := 1; i <= n; i++ {
		total = total + tabunganHariIni
		tabunganHariIni = tabunganHariIni + b
	}
	fmt.Println(total)
}

```
#### Deskripsi
Program ini bertujuan untuk menghitung akumulasi total simpanan selama n hari dengan nilai setoran awal sebesar a yang mengalami kenaikan konstan sebesar b setiap harinya melalui perulangan for dari hari pertama hingga hari ke-n.
### 2. terbesar.go

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	var angka, max int
	fmt.Scan(&angka)
	max = angka

	for i := 2; i <= n; i++ {
		fmt.Scan(&angka)
		if angka > max {
			max = angka
		}
	}
	fmt.Println(max)
}
```
#### Deskripsi
Program ini digunakan untuk mencari dan menampilkan nilai terbesar dari sebanyak n bilangan bulat yang diinputkan pengguna dengan cara menginisialisasi nilai maksimum awal dari data pertama lalu membandingkannya menggunakan kondisi if pada setiap iterasi perulangan.
### 3. bioskop.go

```go
package main

import "fmt"

func main() {
	var t int
	fmt.Println("Input t (jumlah transaksi): ")
	fmt.Scan(&t)

	totalPendapatan := 0
	for i := 1; i <= t; i++ {
		var jenisFilm, hari string
		var jumlahTiket int
		var totalHarga int
		var hargaSatuan int
		var diskon int

		fmt.Println("Input transaksi ke-%d (jenis, hari ,tiket) ", i)
		fmt.Scan(&jenisFilm, &hari, &jumlahTiket)

		if hari == "Senin" || hari == "Selasa" || hari == "Rabu" || hari == "Kamis" || hari == "Jumat" {
			if jenisFilm == "Reguler" {
				hargaSatuan = 30000
			} else if jenisFilm == "3D" {
				hargaSatuan = 35000
			} else if jenisFilm == "IMAX" {
				hargaSatuan = 40000
			}
		}
		if hari == "Sabtu" || hari == "Minggu" {
			if jenisFilm == "Reguler" {
				hargaSatuan = 40000
			} else if jenisFilm == "3D" {
				hargaSatuan = 45000
			} else if jenisFilm == "IMAX" {
				hargaSatuan = 50000
			}
		}
		totalHarga = hargaSatuan * jumlahTiket

		if jumlahTiket >= 5 {
			diskon = (totalHarga * 10) / 100
			totalHarga = totalHarga - diskon
		}
		fmt.Printf("Total harga transaksi ke-%d: %d\n", i, totalHarga)
		totalPendapatan = totalPendapatan + totalHarga
	}
	fmt.Printf("Total pendapatan: %d\n", totalPendapatan)
}
```
#### Deskripsi
Program ini mensimulasikan perhitungan total pendapatan bioskop dari sebanyak t transaksi dengan menentukan harga satuan tiket berdasarkan kombinasi hari dan jenis film, memperhitungkan diskon 10% untuk pembelian minimal 5 tiket, serta menjumlahkan seluruh total transaksi.
<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. prima.go

```go
package main

import "fmt"

func main() {
    var n int
    fmt.Scan(&n)

    jumlahFaktor := 0

    // Perulangan untuk mencari dan menampilkan seluruh faktor dari n
    for i := 1; i <= n; i++ {
        if n%i == 0 {
            fmt.Print(i, " ")
            jumlahFaktor++
        }
    }
    fmt.Println()

    // Bilangan prima adalah bilangan yang tepat memiliki 2 faktor (1 dan dirinya sendiri)
    if jumlahFaktor == 2 {
        fmt.Println("Ya")
    } else {
        fmt.Println("Tidak")
    }
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/05-perulangan-for-loop/images/prima.png)


#### Deskripsi
Program ini menerima masukan bilangan bulat positif n lalu menggunakan perulangan for untuk mencetak seluruh faktor pembaginya secara berurutan serta menghitung jumlah faktor tersebut guna menentukan apakah n merupakan bilangan prima ("Ya" jika memiliki tepat 2 faktor) atau bukan ("Tidak").
### 2. ecct.go

```go
package main

import "fmt"

func main() {
    var m int
    fmt.Scan(&m)

    penerimaSertifikat := 0

    // Perulangan untuk memproses data dari m mahasiswa
    for i := 0; i < m; i++ {
        var p, v, ga, fs, ci, tc int
        fmt.Scan(&p, &v, &ga, &fs, &ci, &tc)

        // Menghitung rata-rata nilai tes ECCT
        totalNilai := p + v + ga + fs + ci + tc
        rataRata := float64(totalNilai) / 6.0

        // Mengecek syarat minimal rata-rata 3.33
        if rataRata >= 3.33 {
            fmt.Println("Ya")
            penerimaSertifikat++
        } else {
            fmt.Println("Tidak")
        }
    }

    // Menampilkan total mahasiswa yang mendapat sertifikat
    fmt.Println(penerimaSertifikat)
}
```

##### Output
![Screenshot Output Unguided](/alpro-11-01/praktikum/05-perulangan-for-loop/images/ecct.png)

#### Deskripsi
Program ini memproses data nilai tes ECCT dari m mahasiswa dengan menghitung rata-rata 6 komponen nilai pada tiap mahasiswa untuk mengevaluasi kelayakan penerimaan sertifikat (minimal rata-rata 3.33) serta menampilkan akumulasi total mahasiswa yang berhak menerima sertifikat.
<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
Melalui praktikum Modul 05 ini dapat disimpulkan bahwa perulangan for dalam bahasa Go merupakan instrumen iteratif tunggal yang sangat fleksibel untuk menyelesaikan berbagai macam permasalahan algoritmik seperti akumulasi nilai, pencarian nilai ekstrem, perhitungan deret, hingga pengolahan data berulang secara terstruktur.
## Referensi
1. [Nama Penulis]. ([Tahun]). *[Judul Buku/Sumber]*. [Kota]: [Penerbit]. Diakses pada [tanggal akses] melalui [tautan/DOI]
2. [Nama Penulis]. ([Tahun]). *[Judul Buku/Sumber]*. [Kota]: [Penerbit]. Diakses pada [tanggal akses] melalui [tautan/DOI]
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
