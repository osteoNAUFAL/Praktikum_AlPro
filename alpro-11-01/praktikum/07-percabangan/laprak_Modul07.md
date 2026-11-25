# <h1 align="center">Laporan Praktikum Modul 07 - Percabangan</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

## Dasar Teori

### A. Struktur Kontrol Percabangan dalam Bahasa Pemrograman Go
Struktur kontrol percabangan (conditional branching) adalah mekanisme fundamental dalam pemrograman yang memungkinkan program mengambil keputusan dan mengeksekusi blok kode tertentu berdasarkan terpenuhi atau tidaknya suatu kondisi logika bernilai boolean (true atau false). Menurut Donovan & Kernighan (2015), struktur percabangan pada bahasa Go dirancang untuk tetap ringkas tanpa memerlukan tanda kurung di sekitar ekspresi kondisional, namun mewajibkan penggunaan tanda kurung kurawal ({}) untuk membatasi blok pernyataan. Dengan adanya percabangan, alur eksekusi program tidak lagi berjalan secara sekuensial dari atas ke bawah saja, melainkan dapat bercabang secara dinamis menyesuaikan data masukan yang diterima.

### B. Jenis-Jenis Pernyataan Percabangan di Go

#### 1. Percabangan if, else if, dan else
Pernyataan if digunakan untuk mengevaluasi satu kondisi tunggal; jika kondisi bernilai true, blok kode di dalamnya akan dijalankan. Apabila terdapat lebih dari dua kemungkinan kondisi yang saling eksklusif, digunakan rantai else if untuk memeriksa kondisi berikutnya secara berurutan, serta blok else sebagai jalur cadangan (fallback) apabila seluruh kondisi sebelumnya bernilai false. Go juga mendukung short statement di dalam deklarasi if untuk menginisialisasi variabel lokal yang hanya berlaku di dalam cakupan percabangan tersebut.

#### 2. Percabangan switch-case
Pernyataan switch merupakan alternatif yang lebih terstruktur dan mudah dibaca dibandingkan rangkaian if-else if yang panjang, terutama ketika membandingkan satu variabel atau ekspresi terhadap banyak nilai konstanta sekaligus. Menurut Dokumentasi Resmi Bahasa Go (2026), berbeda dengan bahasa pemrograman C atau Java, setiap blok case pada Go secara otomatis berhenti (break) setelah selesai dieksekusi tanpa perlu menuliskan kata kunci break secara eksplisit, serta mendukung pengecekan banyak nilai dalam satu case yang dipisahkan dengan tanda koma.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. kabisat.go

```go
package main

import "fmt"

func main() {
	var tahun int

	fmt.Print("Masukkan tahun: ")
	fmt.Scanln(&tahun)

	if tahun%4 == 0 && tahun%100 != 0 || tahun%400 == 0 {
		fmt.Println("ya")
	} else {
		fmt.Println("tidak")
	}
}
```
#### Deskripsi
Pada program pertama bagian guided, diimplementasikan pengecekan tahun kabisat menggunakan struktur percabangan if-else dan operator logika majemuk (&&, ||, serta modulo %). Program menerima masukan satu bilangan bulat berupa tahun, kemudian memeriksa apakah tahun tersebut habis dibagi 4 tetapi tidak habis dibagi 100, atau habis dibagi 400. Hasil pengujian menunjukkan bahwa program mampu membedakan tahun kabisat dan tahun biasa secara akurat dengan menampilkan keluaran "ya" untuk tahun kabisat dan "tidak" untuk tahun biasa.

### 2. segitiga.go

```go
package main
import "fmt"

func main(){
	var a, b, c int

	fmt.Print("Masukkan panjang sisi pertama: ")
	fmt.Scanln(&a)
	fmt.Print("Masukkan panjang sisi kedua: ")
	fmt.Scanln(&b)
	fmt.Print("Masukkan panjang sisi ketiga: ")
	fmt.Scanln(&c)

	if a == b && b == c {
		fmt.Println("Segitiga sama sisi")
	} else if a == b || b == c || a == c {
		fmt.Println("Segitiga sama kaki")
	} else {
		fmt.Println("Segitiga sembarang")
	}
}
```
#### Deskripsi
Pada program kedua bagian guided, diimplementasikan klasifikasi jenis segitiga berdasarkan panjang ketiga sisinya menggunakan percabangan bertingkat if - else if - else. Program membaca tiga nilai bilangan bulat (a, b, c) lalu membandingkan kesamaan panjang sisinya secara berurutan mulai dari kondisi paling spesifik (ketiga sisi sama panjang untuk segitiga sama sisi), dilanjutkan kondisi dua sisi sama panjang (segitiga sama kaki), hingga kondisi sisa (segitiga sembarang). Hasil eksekusi membuktikan program berhasil mengidentifikasi jenis segitiga dengan tepat sesuai aturan geometri dasar.

### 3. kalkulator

```go
package main

import "fmt"

func main() {
	var a, b int
	var op string

	fmt.Scan(&a, &op, &b)

	switch op {
	case "+":
		fmt.Println(a + b)
	case "-":
		fmt.Println(a - b)
	case "*":
		fmt.Println(a * b)
	case "/":
		if b == 0 {
			fmt.Println("Error: pembagian dengan nol")
		} else {
			fmt.Printf("%.2f\n", float64(a)/float64(b))
		}
	case "%":
		if b == 0 {
			fmt.Println("Error: pembagian dengan nol")
		} else {
			fmt.Println(a % b)
		}
	default:
		fmt.Println("Operator tidak valid")
	}
}
```
#### Deskripsi
[Tuliskan ringkasan proses praktikum: apa yang dikerjakan, bagian guided dan unguided yang diimplementasikan, serta hasil yang diperoleh.]Pada program ketiga bagian guided, dibuat kalkulator aritmatika sederhana menggunakan struktur percabangan switch-case untuk memilih operasi berdasarkan simbol operator (+, -, *, /, %) serta percabangan bersarang (nested if) untuk validasi pembagian dengan nol. Program membaca dua operand bertipe int dan satu operator bertipe string, lalu mengeksekusi perhitungan yang sesuai serta menampilkan pesan kesalahan apabila terjadi pembagian dengan nol atau input operator yang tidak dikenali.

### 4. ongkir.go

```go
package main
import "fmt"

package main

import (
	"fmt"
	"math"
)

func main() {
	var berat float64
	var zona int
	var layanan string

	fmt.Scan(&berat, &zona, &layanan)

	if berat > 30 {
		fmt.Println("Error: Berat melebihi batas maksimal (30 kg)")
		return
	}

	var tarifPerKg int

	switch zona {
	case 1:
		tarifPerKg = 10000
	case 2:
		tarifPerKg = 15000
	case 3:
		tarifPerKg = 25000
	default:
		fmt.Println("Error: Zona tidak valid")
		return
	}

	beratBulat := int(math.Ceil(berat))
	total := beratBulat * tarifPerKg
	if layanan == "Express" {
		total += total / 2
	} else if layanan != "Reguler" {
		fmt.Println("Layanan gada kocak")
		return
	}

	fmt.Println(beratBulat)
	fmt.Println(total)
}
```
#### Deskripsi
Pada program keempat bagian guided, dibangun sistem perhitungan biaya pengiriman barang yang memadukan validasi batas berat menggunakan if, penentuan tarif dasar berdasarkan zona pengiriman menggunakan switch-case, serta perhitungan biaya tambahan layanan menggunakan if-else if. Program membulatkan berat paket ke atas menggunakan fungsi math.Ceil(), mengalikan dengan tarif zona, menambahkan biaya 50% khusus untuk layanan "Express", dan menolak masukan apabila berat melebihi 30 kg, zona di luar 1–3, atau nama layanan tidak valid.

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. besok.go

```go
package main

import "fmt"

func isKabisat(tahun int) bool {
	return (tahun%400 == 0) || (tahun%4 == 0 && tahun%100 != 0)
}

func jumlahHari(bulan, tahun int) int {
	switch bulan {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isKabisat(tahun) {
			return 29
		}
		return 28
	default:
		return 0
	}
}

func main() {
	var tanggal, bulan, tahun int
	fmt.Scan(&tanggal, &bulan, &tahun)

	maxHari := jumlahHari(bulan, tahun)
	if tahun <= 0 || maxHari == 0 || tanggal < 1 || tanggal > maxHari {
		fmt.Println("Tanggal tidak valid")
		return
	}

	besokTgl := tanggal + 1
	besokBln := bulan
	besokThn := tahun

	if besokTgl > maxHari {
		besokTgl = 1
		besokBln++
		if besokBln > 12 {
			besokBln = 1
			besokThn++
		}
	}

	fmt.Println("Tanggal valid")
	fmt.Printf("%d/%d/%d\n", besokTgl, besokBln, besokThn)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/images/besok.png)


#### Deskripsi
Pada tugas unguided pertama, diimplementasikan program penentu tanggal keesokan harinya dengan mengombinasikan fungsi pembantu (isKabisat dan jumlahHari) serta struktur percabangan switch-case dan if bertingkat. Program memvalidasi apakah masukan tanggal, bulan, dan tahun berada dalam rentang kalender yang sah (termasuk pengecekan 28 atau 29 hari pada bulan Februari), lalu menghitung tanggal berikutnya dengan memperhitungkan pergantian akhir bulan maupun akhir tahun sebelum menampilkannya dalam format tanggal/bulan/tahun.

### 2. bmi.go

```go
package main

import "fmt"

func main() {
	var berat, tinggiCm float64
	fmt.Scan(&berat, &tinggiCm)

	tinggiM := tinggiCm / 100.0
	bmi := berat / (tinggiM * tinggiM)

	var kategori string
	if bmi < 18.5 {
		kategori = "Kurus"
	} else if bmi < 25 {
		kategori = "Normal"
	} else if bmi < 30 {
		kategori = "Gemuk"
	} else {
		kategori = "Obesitas"
	}

	fmt.Printf("%.2f\n", bmi)
	fmt.Println(kategori)
}
```

##### Output
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/images/bmi.png)

#### Deskripsi
Pada tugas unguided kedua, dibuat program penghitung Indeks Massa Tubuh (BMI) yang mengonversi masukan tinggi badan dari satuan sentimeter ke meter, menghitung nilai BMI dengan tipe data float64, serta mengklasifikasikannya menggunakan percabangan if - else if - else. Program menampilkan hasil perhitungan BMI dengan ketelitian dua angka di belakang koma (%.2f) diikuti kategori status berat badan (Kurus, Normal, Gemuk, atau Obesitas) sesuai ambang batas yang ditetapkan pada soal.

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
Berdasarkan pelaksanaan praktikum Modul 07 mengenai struktur percabangan pada bahasa Go, dapat disimpulkan bahwa mekanisme pengambilan keputusan menggunakan pernyataan if, else if, else, dan switch-case berhasil diterapkan untuk menyelesaikan berbagai permasalahan logika dan validasi data. Penggunaan if-else terbukti efektif untuk mengevaluasi rentang nilai numerik dan kondisi logika majemuk (seperti penentuan tahun kabisat, validasi tanggal, dan klasifikasi BMI), sedangkan switch-case memberikan struktur kode yang lebih rapi dan mudah dibaca untuk pencocokan nilai diskrit (seperti pemilihan operator kalkulator, jumlah hari dalam bulan, dan tarif zona pengiriman).

## Referensi
1. Donovan, A. A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley Professional. Diakses pada 19 November 2026 melalui https://www.gopl.io/
2. The Go Authors. (2026). Effective Go: Control Structures. Google. Diakses pada 19 November 2026 melalui https://go.dev/doc/effective_go#control-structures
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
