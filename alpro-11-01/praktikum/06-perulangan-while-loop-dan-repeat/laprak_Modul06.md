# <h1 align="center">Laporan Praktikum Modul 06 - Perulangan While</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

## Dasar Teori

### A. Konsep Perulangan While dalam Bahasa Go
Perulangan (*looping*) merupakan salah satu kontrol alur (*control flow*) yang digunakan dalam pemrograman untuk mengeksekusi satu atau beberapa baris kode secara berulang selama suatu kondisi bernilai true (benar). Pada bahasa pemrograman Go (Golang), tidak terdapat katakunci khusus `while` seperti halnya pada bahasa C, Java, atau Python. Sebagai gantinya, Go menggunakan katakunci `for` dengan konstruksi tunggal berupa ekspresi kondisi boolean untuk menjalankan fungsi perulangan *while* (Donovan & Kernighan, 2015). Sintaksis ini mengevaluasi kondisi sebelum eksekusi blok kode di dalamnya; jika kondisi bernilai `true`, perulangan akan terus berjalan hingga kondisi bernilai `false`.

### B. Implementasi Perulangan Kondisional pada Go

#### 1. Sintaksis `for` Kondisional (While-style Loop)
Struktur perulangan kondisional pada Go dituliskan cukup dengan mencantumkan kondisi logika setelah katakunci `for`, contohnya `for kondisi { ... }`. Blok perulangan ini sangat berguna ketika jumlah iterasi tidak dapat ditentukan sejak awal, melainkan bergantung pada variabel status, input pengguna, atau perubahan nilai selama program berjalan.

#### 2. Kontrol Alur Iterasi dan Kondisi Berhenti
Untuk mencegah terjadinya perulangan tanpa henti (*infinite loop*), nilai variabel penentu dalam kondisi harus diperbarui di dalam tubuh perulangan (*loop body*). Selain itu, perintah `break` atau pembaharuan nilai variabel boolean dapat digunakan untuk menghentikan perulangan secara eksplisit ketika kriteria tertentu telah terpenuhi.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. terbesar.go

```go
package main

import "fmt"

func main() {
    var batas int
    fmt.Scan(&batas)

    n := 1
    for n*n < batas {
        n++
    }

    fmt.Println(n - 1)
}
```
#### Deskripsi
Pada latihan guided pertama (terbesar.go), program bertujuan untuk mencari nilai kuadrat terbesar dari sebuah bilangan bulat n yang nilainya masih lebih kecil dari nilai batas yang diinputkan pengguna. Program membaca input nilai batas, kemudian melakukan iterasi dimulai dari n = 1. Dalam perulangan for n*n < batas, nilai n terus ditambah 1 selama hasil n*n belum mencapai atau melebihi batas. Setelah perulangan berhenti karena n*n >= batas, program mencetak nilai n - 1, yang merupakan nilai terbesar sebelum melampaui batas tersebut.

### 2. terkecil.go

```go
package main
import "fmt"

func main(){
	var batas int
	fmt.Scan(&batas)

	n := 1
	for n*n*n <= batas {
		n++
	}
	fmt.Println(n)
}
```
#### Deskripsi
Pada latihan guided kedua (terkecil.go), program dirancang untuk menemukan nilai kubik (n^3) pertama yang lebih besar dari nilai batas masukan. Program menggunakan perulangan kondisional for n*n*n <= batas dengan inisialisasi awal n = 1. Selama nilai pangkat tiga dari n masih kurang dari atau sama dengan batas, variabel n terus dinaikkan. Ketika perulangan terhenti, nilai n yang tercetak merupakan bilangan bulat terkecil yang hasil pangkat tiganya telah melampaui nilai batas.

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. atm.go

```go
package main

import "fmt"

func main() {
	var password string
	var salah int = 0
	var loginBerhasil bool = false
	var saldo int = 10000000
	var pilihan int

	// Proses login dengan maksimal 3 kali percobaan
	for salah < 3 && !loginBerhasil {
		fmt.Print("Masukkan password ATM: ")
		fmt.Scan(&password)

		if password == "1234" {
			loginBerhasil = true
			fmt.Println("Login berhasil!")
		} else {
			salah++
			fmt.Println("Password salah. Silakan coba lagi.")
		}
	}

	// Jika salah 3 kali berturut-turut
	if !loginBerhasil {
		fmt.Println("ATM terblokir. Program selesai.")
		return
	}

	// Menu ATM (berulang selama pengguna belum memilih keluar / pilihan 3)
	for pilihan != 3 {
		fmt.Println("Menu ATM:")
		fmt.Println("1. Lihat Saldo")
		fmt.Println("2. Tarik Uang")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			fmt.Printf("Saldo Anda: Rp %d\n", saldo)
		} else if pilihan == 2 {
			var tarik int
			fmt.Print("Masukkan jumlah uang yang ingin ditarik: Rp ")
			fmt.Scan(&tarik)

			if tarik <= saldo {
				saldo -= tarik
				fmt.Printf("Anda berhasil menarik uang sebesar Rp %d\n", tarik)
				fmt.Printf("Saldo tersisa: Rp %d\n", saldo)
			} else {
				fmt.Println("Saldo tidak mencukupi.")
			}
		} else if pilihan == 3 {
			fmt.Println("Keluar dari sistem. Terima kasih!")
		}
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/06-perulangan-while-loop-dan-repeat/images/atm.png)


#### Deskripsi
Pada tugas unguided atm.go, dilakukan perancangan dan pemuatan simulasi sistem ATM interaktif. Program ini menerapkan dua buah struktur perulangan while (menggunakan for kondisi pada Go):

1. Perulangan Otentikasi / Login: Menggunakan perulangan for salah < 3 && !loginBerhasil untuk meminta masukan password "1234". Pengguna diberikan batas maksimal 3 kali percobaan. Apabila pengguna gagal memasukkan password hingga 3 kali, program mencetak status bahwa ATM terblokir dan langsung menghentikan eksekusi menggunakan perintah return.

2. Perulangan Menu Utama: Apabila login berhasil, program menginisialisasi saldo awal sebesar Rp 10.000.000 dan masuk ke menu interaktif dengan perulangan for pilihan != 3. Di dalam menu ini, pengguna dapat memilih opsi 1 untuk mengecek sisa saldo, opsi 2 untuk melakukan penarikan uang (dengan pengecekan kondisi kecukupan saldo), serta opsi 3 untuk mengakhiri transaksi dan keluar dari sistem ATM.


## Kesimpulan
Berdasarkan praktikum Modul 06 mengenai perulangan while, dapat disimpulkan bahwa:

1. Bahasa Go tidak memiliki kata kunci while, namun fungsionalitas perulangan while diimplementasikan secara fleksibel menggunakan katakunci for bersyarat tunggal.

2. Perulangan while sangat cocok digunakan pada kasus-kasus yang tidak memiliki jumlah iterasi tetap, seperti verifikasi login berbasis batas percobaan gagal serta pembuatan antarmuka menu CLI interaktif yang terus berjalan hingga dihentikan pengguna.

3. Pengelolaan kondisi boolean dan pembaharuan nilai variabel kontrol di dalam tubuh loop sangat krusial untuk memastikan perulangan berjalan sesuai skenario serta menghindari infinite loop.

## Referensi
1. [Nama Penulis]. ([Tahun]). *[Judul Buku/Sumber]*. [Kota]: [Penerbit]. Diakses pada [tanggal akses] melalui [tautan/DOI]
2. [Nama Penulis]. ([Tahun]). *[Judul Buku/Sumber]*. [Kota]: [Penerbit]. Diakses pada [tanggal akses] melalui [tautan/DOI]
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
