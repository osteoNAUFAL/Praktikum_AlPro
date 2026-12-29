# <h1 align="center">Laporan Praktikum Modul 13 - Searching & Sorting</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

## Dasar Teori

### A. Konsep Pencarian (Searching) dan Nilai Ekstrem pada Array
Pencarian (searching) adalah proses menemukan elemen tertentu atau menentukan posisi/indeks elemen yang memenuhi kriteria tertentu di dalam sekumpulan data, seperti array. Selain mencari nilai yang sama persis dengan target, pencarian dalam pemrograman sering digunakan untuk menemukan nilai ekstrem (minimum atau maksimum) maupun nilai ekstrem ke-dua berdasarkan kondisi tertentu. Menurut Donovan & Kernighan (2015), penelusuran array secara berurutan (linear scan) menjadi pendekatan dasar yang efektif untuk memeriksa setiap elemen satu per satu dan memperbarui kandidat terbaik beserta indeksnya sepanjang iterasi.

### B. Teknik Pencarian Indeks Ekstrem dan Kondisi Bersyarat di Go

#### 1. Penyimpanan Indeks Ekstrem dan Nilai Penanda (Sentinel)
Dalam mencari elemen minimum atau maksimum pada array, menyimpan indeks (idx) lebih informatif dibandingkan hanya menyimpan nilainya karena indeks memungkinkan akses langsung ke seluruh atribut elemen atau data terkait pada array tersebut. Apabila pencarian memiliki syarat khusus (misalnya angka ganjil atau genap), inisialisasi awal idx = -1 sering dipakai sebagai penanda bahwa belum ada elemen yang memenuhi syarat, sehingga jika hingga akhir perulangan idx tetap -1, program dapat menangani kondisi data kosong/tidak ditemukan dengan aman.

#### 2. Pencarian Nilai Ekstrem Kedua (Second Minimum / Second Maximum)
Untuk menemukan nilai terkecil kedua atau terbesar kedua, elemen yang diperiksa harus memenuhi batas nilai ekstrem pertama (misalnya lebih besar dari min untuk terkecil kedua, atau lebih kecil dari maks untuk terbesar kedua). Dengan menggunakan flag boolean (seperti ada) yang diinisialisasi false, kandidat pertama yang memenuhi syarat langsung disimpan sebagai nilai awal, dan kandidat berikutnya akan menggantikannya jika lebih kecil (untuk terkecil kedua) atau lebih besar (untuk terbesar kedua).

### C. Konsep Pengurutan (Sorting) dan Pencarian Terurut
Pengurutan (sorting) adalah proses menyusun elemen array ke dalam urutan tertentu, seperti menaik (ascending) atau menurun (descending), baik berdasarkan nilai tunggal maupun atribut tertentu pada struct (misalnya nomor kursi). Menurut Sedgewick & Wayne (2011), pengurutan merupakan prasyarat penting bagi algoritma pencarian berbasis pembagian ruang seperti binary search, serta mempermudah analisis data seperti penentuan median atau peringkat.

### D. Algoritma Insertion Sort, Selection Sort, dan Binary Search
#### 1. Insertion Sort dan Selection Sort
- Insertion Sort membangun bagian array yang terurut secara bertahap dengan menyisipkan elemen aktif ke posisi yang sesuai melalui pergeseran elemen yang lebih besar/kecil di sebelah kirinya (seperti pada insertionSortAsc di urutcari.go).
- Selection Sort memilih elemen ekstrem (minimum atau maksimum) dari sisa bagian array yang belum terurut pada setiap pass, lalu menukarnya ke posisi awal bagian yang belum terurut (seperti pada selectionSortKursi di penonton.go).
#### 2. Binary Search
- Pencarian biner bekerja pada array yang sudah terurut dengan membandingkan target terhadap elemen tengah (tengah), lalu memangkas setengah ruang pencarian di setiap langkah. Pendekatan ini jauh lebih efisien dibanding linear scan untuk banyak kueri pencarian, meskipun membutuhkan array dalam kondisi terurut.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. minmax.go

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```
#### Deskripsi
Pada bagian guided, diimplementasikan program pencarian nilai ekstrem pada array bilangan bulat arrInt berkapasitas MAX = 9999 menggunakan prosedur dan fungsi modular (inputData, printData, idxMin, idxMax, keduaTerkecil, dan keduaTerbesar). Program membaca n elemen array, mencetak isi data, lalu mencari indeks nilai terkecil dan terbesar beserta nilainya, serta menelusuri nilai terkecil kedua dan terbesar kedua menggunakan parameter pointer ada dan nilai. Hasil eksekusi menampilkan nilai beserta indeks minimum/maksimum serta nilai ekstrem kedua (atau pesan "tidak ada" apabila tidak terdapat nilai yang memenuhi syarat).

### 2. urutcari.go

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func insertionSortAsc(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		simpan := A[i]
		j := i - 1
		for j >= 0 && A[j] > simpan {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = simpan
	}
}

func binarySearch(A arrInt, n, x int) (langkah, idx int) {
	kiri, kanan := 0, n-1
	idx = -1

	for kiri <= kanan {
		langkah++
		tengah := (kiri + kanan) / 2

		if A[tengah] == x {
			idx = tengah
			break
		}
		if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return langkah, idx
}

func main() {
	var n, q, x int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	insertionSortAsc(&A, n)

	fmt.Print("Data terurut: ")
	printData(A, n)

	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&x)
		langkah, idx := binarySearch(A, n, x)

		if idx != -1 {
			fmt.Printf("Cari %d: ditemukan (indeks ke-%d, %d langkah)\n", x, idx, langkah)
		} else {
			fmt.Printf("Cari %d: tidak ditemukan (%d langkah)\n", x, langkah)
		}
	}
}

```
#### Deskripsi
Program ini membaca n bilangan bulat ke dalam array arrInt berkapasitas MAX = 9999, mengurutkannya secara ascending menggunakan insertionSortAsc, mencetak data terurut, lalu melayani q kueri pencarian menggunakan binarySearch sambil melaporkan status ditemukan/tidak ditemukan, indeks, serta jumlah langkah iterasi.


<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID         int
	NomorKursi int
	Nama       string
}

type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 != 0 {
			if idx == -1 || T[i].NomorKursi < T[idx].NomorKursi {
				idx = i
			}
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 {
			if idx == -1 || T[i].NomorKursi > T[idx].NomorKursi {
				idx = i
			}
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	idxMinGanjil := idxGanjilMin(T, n)
	idxMaxGenap := idxGenapMax(T, n)

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if idxMinGanjil != -1 {
		cetakPenonton(T[idxMinGanjil])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if idxMaxGenap != -1 {
		cetakPenonton(T[idxMaxGenap])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching&sorting/images/penonton.png)


#### Deskripsi
Program ini menyimpan data penonton (ID, Nama, NomorKursi) ke dalam array arrPenonton berkapasitas NMAX = 100, lalu mencari indeks penonton kursi ganjil bernomor terkecil melalui fungsi idxGanjilMin dan penonton kursi genap bernomor terbesar melalui fungsi idxGenapMax dengan menginisialisasi indeks awal -1 sebagai penanda jika belum ada elemen yang memenuhi syarat. Di dalam main, hasil pencarian dicek apakah bernilai -1 atau valid: jika valid, data penonton ditampilkan menggunakan prosedur cetakPenonton dengan format ID: ... | Nama: ... | Kursi: ..., sedangkan jika tidak ada maka ditampilkan pesan Tidak ada penonton kursi ganjil atau Tidak ada penonton kursi genap sesuai contoh keluaran.




<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
Berdasarkan pelaksanaan praktikum Modul 13 mengenai searching dan sorting pada bahasa pemrograman Go, teknik penelusuran array dengan penyimpanan indeks serta nilai penanda (-1) efektif untuk menemukan nilai ekstrem maupun data bersyarat. Penggabungan algoritma pengurutan (Insertion Sort dan Selection Sort) dengan Binary Search memungkinkan pengolahan data dan kueri pencarian yang lebih terstruktur serta efisien, sementara pemanfaatan struct dan parameter pointer menjaga konsistensi perubahan data di seluruh subprogram.

## Referensi
1. Donovan, A. A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley Professional. Diakses pada 8 Desember 2026 melalui https://www.gopl.io/

2. The Go Authors. (2026). Effective Go: Data and Functions. Google. Diakses pada 8 Desember 2026 melalui https://go.dev/doc/effective_go
3. Sedgewick, R., & Wayne, K. (2011). Algorithms (4th ed.). Upper Saddle River, NJ: Addison-Wesley. Diakses pada 30 Desember 2026 melalui https://algs4.cs.princeton.edu/
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
