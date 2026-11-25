# <h1 align="center">Tugas Pendahuluan Modul 10 - Fungsi</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

### 1. raport.go

```go
package main

import "fmt"

const NMAX = 999

type rapot struct {
	matkul string
	nilai  int
}

type tabRapot [NMAX]rapot

func nilaiHuruf(x int) string {
	if x > 80 {
		return "A"
	} else if x > 70 {
		return "AB"
	} else if x > 65 {
		return "B"
	} else if x > 60 {
		return "BC"
	} else if x > 50 {
		return "C"
	} else if x > 40 {
		return "D"
	}
	return "E"
}

func rataRata(T tabRapot, n int) float64 {
	if n <= 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	return float64(total) / float64(n)
}

func main() {
	var T tabRapot
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].matkul, &T[i].nilai)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %s\n", T[i].matkul, T[i].nilai, nilaiHuruf(T[i].nilai))
	}

	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/10-fungsi/images/raport.png)


#### Deskripsi
Pada soal tugas pendahuluan pertama, diimplementasikan program pengelolaan data rapor mahasiswa menggunakan konstanta NMAX = 999, tipe bentukan rapot (matkul dan nilai), serta array statis tabRapot. Logika konversi nilai angka ke nilai huruf (A hingga E) dipisahkan ke dalam fungsi nilaiHuruf dengan percabangan bertingkat if - else if, sedangkan perhitungan rata-rata nilai seluruh mata kuliah diimplementasikan pada fungsi rataRata bertipe kembalian float64. Hasil eksekusi menunjukkan setiap mata kuliah tampil lengkap dengan nilai angka dan hurufnya serta rata-rata nilai terformat dua angka di belakang koma (%.2f).

### 2. [nama_soal, misal: kalkulator.go]

```go
package main

import "fmt"

const NMAX = 100

type student struct {
	nim, name string
	grade     float64
}

type students [NMAX]student

func cariNIM(T students, n int, nim string) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}
	return -1
}

func rataRata(T students, n int) float64 {
	if n <= 0 {
		return 0
	}
	total := 0.0
	for i := 0; i < n; i++ {
		total += T[i].grade
	}
	return total / float64(n)
}

func main() {
	var T students
	var n int
	var nim, nama string
	var nilai float64

	for {
		fmt.Scan(&nim)
		if nim == "STOP" {
			break
		}
		fmt.Scan(&nama, &nilai)

		if cariNIM(T, n, nim) == -1 && n < NMAX {
			T[n] = student{
				nim:   nim,
				name:  nama,
				grade: nilai,
			}
			n++
		}
	}

	for i := 0; i < n; i++ {
		fmt.Println(T[i].nim, T[i].name, T[i].grade)
	}

	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/10-fungsi/images/inputnilai.png)


#### Deskripsi
Pada soal tugas pendahuluan kedua (inputnilai.go), dibuat program pembersihan data duplikat nilai ujian mahasiswa menggunakan tipe struct student (nim, name, grade) dan array students berkapasitas NMAX = 100. Program membaca data secara berulang hingga menerima NIM "STOP", lalu memanfaatkan fungsi cariNIM untuk mengecek apakah NIM sudah pernah tersimpan sehingga entri duplikat diabaikan dan hanya kemunculan pertama yang dipertahankan. Setelah perulangan berhenti, program mencetak data mahasiswa bersih menggunakan fmt.Println dan menghitung rata-rata nilai data unik tersebut melalui fungsi rataRata dengan format %.2f.

## Kesimpulan
Berdasarkan pengerjaan tugas pendahuluan Modul 10 mengenai fungsi dalam bahasa Go, penggunaan fungsi terbukti membantu memecah logika program menjadi bagian yang modular, terstruktur, dan mudah digunakan kembali, baik untuk konversi data (nilaiHuruf), pencarian data pada array struct (cariNIM), maupun agregasi perhitungan (rataRata). Kombinasi fungsi dengan array bertipe bentukan (struct) juga memudahkan pengelolaan data terstruktur sekaligus menjaga kebersihan data masukan (seperti penyaringan NIM duplikat pada inputnilai.go) sebelum diolah lebih lanjut.