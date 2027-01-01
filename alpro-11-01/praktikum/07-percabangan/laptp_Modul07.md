# <h1 align="center">Tugas Pendahuluan Modul 07 - Percabangan</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

### 1. bilangan.go

```go
package main

import "fmt"

func main() {
	var bil int
	fmt.Scan(&bil)

	if bil == 0 {
		fmt.Println("0 adalah bilangan nol")
		return
	}

	var paritas, tanda string
	if bil%2 == 0 {
		paritas = "Genap"
	} else {
		paritas = "Ganjil"
	}

	if bil > 0 {
		tanda = "Positif"
	} else {
		tanda = "Negatif"
	}

	fmt.Printf("%s, %s\n", paritas, tanda)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/images/bilangan.png)


#### Deskripsi
Program memeriksa kasus khusus 0 terlebih dahulu agar langsung mencetak 0 adalah bilangan nol, lalu memisahkan penentuan genap/ganjil (bil%2 == 0) dan positif/negatif (bil > 0) untuk mencetak format Genap, Positif atau Ganjil, Negatif.

### 2. hari.go

```go
package main

import "fmt"

func main() {
	var hari int
	fmt.Scan(&hari)

	switch hari {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	case 3:
		fmt.Println("Rabu")
	case 4:
		fmt.Println("Kamis")
	case 5:
		fmt.Println("Jumat")
	case 6:
		fmt.Println("Sabtu (akhir pekan)")
	case 7:
		fmt.Println("Minggu (akhir pekan)")
	default:
		fmt.Println("Nomor hari tidak valid")
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/images/hari.png)

#### Deskripsi
Program memetakan angka 1–7 ke nama hari menggunakan switch, menambahkan keterangan (akhir pekan) pada 6 dan 7, serta mengarahkan nilai di luar rentang ke

### 3. terbesar.go

```go
package main

import "fmt"

func main() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)

	var terbesar int
	if a >= b && a >= c {
		terbesar = a
	} else if b >= a && b >= c {
		terbesar = b
	} else {
		terbesar = c
	}

	fmt.Println(terbesar)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/images/terbesar.png)


#### Deskripsi
Program membandingkan tiga bilangan bulat menggunakan if-else if-else dengan operator >= tanpa perulangan maupun fungsi bawaan, sehingga nilai negatif maupun kasus dua/tiga angka sama tetap menghasilkan nilai maksimum yang tepat.


## Kesimpulan
Berdasarkan pengerjaan empat soal percabangan pada bahasa Go, pemahaman perbedaan struktur kontrol (if, if-else, else if, dan switch) serta karakteristik switch di Go dibandingkan Java membantu memilih alur keputusan yang paling tepat dan minim bug (terutama karena break otomatis dan dukungan kondisi ekspresi). Pada implementasi program, penanganan kasus batas dan validasi input terbukti krusial: bilangan.go menangani nilai 0 secara terpisah sebelum mengevaluasi paritas dan tanda, hari.go memetakan rentang 1–7 beserta penanda akhir pekan dan default untuk input tidak valid, sedangkan terbesar.go menggunakan perbandingan relasional inklusif (>=) agar nilai negatif maupun angka kembar tetap menghasilkan nilai maksimum yang akurat tanpa perulangan atau fungsi bawaan.