# <h1 align="center">Laporan Praktikum Modul 11 - Prosedur</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

## Dasar Teori

### A. Konsep Prosedur dalam Bahasa Pemrograman Go
Prosedur adalah subprogram atau blok kode yang dikelompokkan untuk melakukan suatu aksi atau urutan operasi tertentu tanpa mengembalikan nilai secara langsung melalui ekspresi kembalian seperti fungsi. Dalam bahasa Go, prosedur direpresentasikan sebagai fungsi (func) yang tidak memiliki tipe nilai kembalian eksplisit pada deklarasinya, sehingga fokus utamanya adalah menjalankan tugas seperti membaca masukan, memodifikasi data, atau menampilkan keluaran. Menurut Donovan & Kernighan (2015), pemisahan aksi berulang ke dalam subprogram membantu meningkatkan keterbacaan kode, mengurangi duplikasi logika, serta mempermudah pemeliharaan program.

### B. Parameter Masukan, Keluaran, dan Pointer di Go

#### 1. Parameter Masukan (In) dan Keluaran/Modifikasi (Out / In-Out)
Dalam spesifikasi algoritma maupun praktikum pemrograman, parameter in berperan sebagai data masukan yang dibaca oleh prosedur untuk memproses logika, sedangkan parameter out atau in-out digunakan ketika prosedur perlu mengirimkan hasil proses atau mengubah nilai data yang berasal dari luar prosedur. Karena Go secara bawaan mengirimkan argumen secara pass-by-value (menyalin nilai), perubahan langsung pada parameter biasa tidak akan mengubah variabel asli di fungsi pemanggil (main).

#### 2. Penggunaan Pointer (*) dan Dereferensi (&)
Agar prosedur di Go dapat mengubah nilai variabel atau array milik pemanggil secara langsung (meniru perilaku parameter out atau in-out), digunakan tipe pointer (*TipeData) pada parameter prosedur dan operator alamat & saat memanggilnya. Di dalam tubuh prosedur, operator dereferensi * dipakai untuk membaca atau memperbarui nilai yang ditunjuk oleh alamat memori tersebut (sedangkan pada array statis bertipe [NMAX]Tipe, ekspresi seperti T[idx] dan T[i] pada pointer array secara otomatis diakses oleh Go tanpa perlu menuliskan (*T)[idx]).

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. sapi.go

```go
package main

import "fmt"

const NMAX = 10000

type Arr [NMAX]int

func mengisiSapi(T *Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
}

func geserKanan(T *Arr, n int) {
	var temp int = T[n-1]

	for i := n - 1; i > 0; i-- {
		T[i] = T[i-1]
	}

	T[0] = temp
}

func cetak(T Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Print(T[i], " ")
	}
	fmt.Println()
}

func main() {
	var n, k int
	fmt.Scan(&n, &k)

	var T Arr
	mengisiSapi(&T, n)

	k = k % n

	for i := 0; i < k; i++ {
		geserKanan(&T, n)
	}

	cetak(T, n)

}
```
#### Deskripsi
Pada program guided (sapi.go), diimplementasikan pergeseran elemen array ke kanan sebanyak k langkah menggunakan konstanta NMAX = 10000, tipe array Arr [NMAX]int, serta tiga prosedur/fungsi bantu (mengisiSapi, geserKanan, dan cetak). Prosedur mengisiSapi menerima pointer array *Arr untuk mengisi n elemen dari masukan pengguna, prosedur geserKanan menggeser seluruh elemen ke kanan satu posisi dengan menyimpan elemen terakhir ke variabel sementara temp lalu menempatkannya di indeks 0, dan cetak menampilkan isi array secara horizontal. Di main(), nilai k dinormalisasi dengan k = k % n sebelum memanggil geserKanan sebanyak k kali, sehingga hasil pergeseran tampil tepat sesuai jumlah langkah rotasi yang diminta.

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. NIM.go

```go
package main

import "fmt"

const NMAX = 2002

type tabNIM [NMAX]int

func cariNIM(T tabNIM, n, x int, idx *int) {
	*idx = -1
	for i := 0; i < n; i++ {
		if T[i] == x {
			*idx = i
			return
		}
	}
}

func ubahNIM(T *tabNIM, idx, baru int) {
	T[idx] = baru
}

func cetak(T tabNIM, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main() {
	var T tabNIM
	var n, x, idx, baru int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&x)

	cariNIM(T, n, x, &idx)
	if idx != -1 {
		fmt.Scan(&baru)
		ubahNIM(&T, idx, baru)
		fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n", x, idx+1)
		fmt.Println("Daftar NIM setelah terjadi perubahan data:")
		cetak(T, n)
	} else {
		fmt.Println("NIM tidak ditemukan dalam sistem")
	}
}

```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/11-prosedur/images/NIM.png)


#### Deskripsi
Pada tugas unguided (NIM.go), diimplementasikan program pencarian dan pembaruan data NIM mahasiswa dalam array statis tabNIM berukuran NMAX = 2002 menggunakan prosedur cariNIM, ubahNIM, dan cetak. Prosedur cariNIM menelusuri elemen array dari indeks 0 hingga n-1 untuk mencari NIM x dan menyimpan indeksnya ke parameter pointer idx (atau -1 jika tidak ditemukan); jika ditemukan (idx != -1), program membaca NIM pengganti baru, memanggil ubahNIM(&T, idx, baru) untuk memperbarui elemen pada indeks tersebut, mencetak posisi ke-idx+1, lalu menampilkan seluruh daftar NIM terbaru lewat cetak, sedangkan jika tidak ditemukan program mencetak NIM tidak ditemukan dalam sistem.

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
Berdasarkan pelaksanaan praktikum Modul 11 mengenai prosedur pada bahasa pemrograman Go, dapat disimpulkan bahwa prosedur efektif digunakan untuk mengorganisasi aksi-aksi terstruktur seperti pengisian data, manipulasi elemen array, pencarian indeks, pengubahan nilai data, dan pencetakan keluaran. Pemanfaatan pointer (*) dan operator alamat (&) memungkinkan prosedur mengubah isi variabel maupun array pada fungsi pemanggil secara langsung sehingga proses pembaruan data (seperti pada sapi.go dan NIM.go) dapat berjalan modular dan terukur.

## Referensi
1. Donovan, A. A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley Professional. Diakses pada 25 November 2026 melalui https://www.gopl.io/
2. The Go Authors. (2026). Effective Go: Pointers and Functions. Google. Diakses pada 25 November 2026 melalui https://go.dev/doc/effective_go#pointers_vs_values
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
