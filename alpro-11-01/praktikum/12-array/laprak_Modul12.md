# <h1 align="center">Laporan Praktikum Modul 12 - Array</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

## Dasar Teori

### A. Konsep Array dan Tipe Bentukan (Struct) pada Bahasa Go
Array pada bahasa Go adalah struktur data berukuran tetap (fixed-size) yang menyimpan elemen-elemen bertipe sama secara berurutan di memori. Menurut Donovan & Kernighan (2015), panjang array merupakan bagian dari tipenya sehingga pengiriman array ke fungsi atau prosedur secara default melakukan penyalinan nilai (pass-by-value). Untuk memodifikasi isi array secara langsung dari subprogram, digunakan parameter pointer (*arrReal atau *books), sedangkan untuk data kompleks yang terdiri dari beberapa atribut berbeda (seperti book dengan code, title, borrowed, dan pages), Go menyediakan tipe bentukan struct.

### B. Struktur Program dan Pengolahan Data Berbasis Subprogram di Go

#### 1. Package main dan Fungsi main()
Setiap program Go yang dapat dieksekusi berada di dalam package main dan memiliki fungsi main() sebagai titik masuk utama. Di dalam main(), variabel array, jumlah elemen aktif n, serta alur pemanggilan prosedur dan fungsi diatur secara terpusat.
#### 2. Operasi Dasar Array (Traversal, Ekstrem, Reversal, dan Penghapusan)
Pengolahan array mencakup penelusuran berurutan (traversal) untuk menampilkan data atau menghitung agregat, pencarian nilai ekstrem beserta indeksnya, pembalikan urutan elemen in-place tanpa array tambahan, serta penghapusan elemen berdasarkan kondisi dengan pergeseran elemen (shifting) agar urutan tetap terjaga dan jumlah elemen n diperbarui.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. curah.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}
```
#### Deskripsi
Pada praktikum Modul 12 ini, dikerjakan implementasi pengolahan array dalam bahasa Go yang terbagi menjadi bagian guided (curah.go) dan unguided (perpustakaan.go). Pada bagian guided, curah.go membaca N data curah hujan bertipe float64 ke dalam arrReal berkapasitas NMAX = 9999, mencetak data awal, mencari indeks nilai tertinggi dan terendah dengan aturan tie-break indeks pertama (> dan <), menghitung rata-rata dua angka di belakang koma, serta membalik urutan elemen secara in-place melalui balikData. Pada bagian unguided, perpustakaan.go mengelola array struct books (NMAX = 100) hingga sentinel "SELESAI", menghapus buku dengan borrowed < x melalui pergeseran elemen ke kiri pada hapusBuku, serta menampilkan data tersisa, total peminjaman (totalPinjam), dan buku favorit (idxFavorit) dengan tie-breaker jumlah halaman terkecil (atau menampilkan "Tidak ada buku tersisa" bila kosong).

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. perpustakaan.go

```go
package main

import "fmt"

const NMAX = 100

type book struct {
	code, title string
	borrowed    int
	pages       int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	*n = 0
	var kode string
	for *n < NMAX {
		fmt.Scan(&kode)
		if kode == "SELESAI" {
			break
		}
		T[*n].code = kode
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	i := 0
	for i < *n {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	if n <= 0 {
		return -1
	}
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed || (T[i].borrowed == T[idx].borrowed && T[i].pages < T[idx].pages) {
			idx = i
		}
	}
	return idx
}

func main() {
	var T books
	var n, x int

	bacaData(&T, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(T, n)

	hapusBuku(&T, &n, x)

	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}

	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	cetakData(T, n)

	fmt.Printf("Total peminjaman: %d\n", totalPinjam(T, n))

	fav := idxFavorit(T, n)
	fmt.Println("Buku paling sering dipinjam:")
	fmt.Printf("%s %s %d %d\n", T[fav].code, T[fav].title, T[fav].borrowed, T[fav].pages)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-array/images/perpustakaan.png)


#### Deskripsi
Program ini membaca data buku (code, title, borrowed, pages) ke dalam array books berkapasitas NMAX = 100 sampai kode "SELESAI", lalu membaca batas peminjaman x. Prosedur hapusBuku menghapus semua elemen dengan borrowed < x melalui pergeseran ke kiri tanpa mengubah urutan sisanya, lalu totalPinjam menjumlahkan peminjaman tersisa dan idxFavorit mencari indeks buku dengan borrowed tertinggi (tie-breaker pages terkecil).


<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
Berdasarkan pelaksanaan praktikum Modul 12 mengenai array pada bahasa Go, penggunaan subprogram berbasis pointer terbukti efektif untuk membaca, memodifikasi, dan memelihara konsistensi jumlah elemen aktif n pada array berukuran tetap maupun array struct. Pada curah.go, pemisahan tugas antara pembacaan, pencarian ekstrem, perhitungan rata-rata, dan pembalikan in-place menghasilkan keluaran yang rapi tanpa array bantuan, sedangkan pada perpustakaan.go, penghapusan bersyarat dengan shifting serta penentuan buku favorit dengan aturan tie-breaker halaman memenuhi seluruh kebutuhan kasus uji termasuk kondisi tanpa data tersisa.

## Referensi
1. Donovan, A. A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley Professional. Diakses pada 29 Desember 2026 melalui https://www.gopl.io/
2. The Go Authors. (2026). Effective Go: Arrays, Slices, and Data Structures. Google. Diakses pada 29 Desember 2026 melalui https://go.dev/doc/effective_go
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
