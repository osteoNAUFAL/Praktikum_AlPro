# <h1 align="center">Tugas Pendahuluan Modul 12 - Array</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

### 1. pelamar.go

```go
package main

import "fmt"

const NMAX = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas && *m < NMAX {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	if m <= 0 {
		return 0
	}
	total := 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func main() {
	var A, B applicants
	var n, m int
	var batas float64
	var id string

	for n < NMAX {
		fmt.Scan(&id)
		if id == "END" {
			break
		}
		A[n].id = id
		fmt.Scan(&A[n].name, &A[n].testGrade, &A[n].testDuration)
		n++
	}
	fmt.Scan(&batas)

	salinLolos(A, n, batas, &B, &m)

	fmt.Println("Data awal:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}

	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
		for i := 0; i < m; i++ {
			fmt.Printf("%s %s %.1f %d\n", B[i].id, B[i].name, B[i].testGrade, B[i].testDuration)
		}
		fmt.Printf("Jumlah pelamar lolos: %d\n", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(B, m))
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-array/images/pelamar.png)


#### Deskripsi
Program ini membaca data pelamar (id, name, testGrade, testDuration) ke dalam array applicants berkapasitas NMAX = 100 sampai input "END", lalu membaca nilai batas kelulusan. Prosedur salinLolos menyalin pelamar dengan testGrade >= batas ke array B dan mengisi jumlahnya lewat pointer m, kemudian fungsi rataDurasi menghitung rata-rata durasi pengerjaan pelamar yang lolos untuk dicetak bersama data awal dan daftar kelulusan.

### 2. nama.go

```go
package main

import "fmt"

const NMAX = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	if p < 1 || p > *n+1 || *n >= NMAX {
		return
	}
	idx := p - 1
	for i := *n; i > idx; i-- {
		A[i] = A[i-1]
	}
	A[idx] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	if q < 1 || q > *n || *n <= 0 {
		return
	}
	idx := q - 1
	for i := idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	bacaData(&A, n)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	fmt.Scan(&p, &x)
	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	fmt.Scan(&q)
	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-array/images/nama.png)


#### Deskripsi
Program ini membaca n nama ke dalam array arrString berkapasitas NMAX = 9999 melalui bacaData dan menampilkan susunan awal menggunakan cetakData dengan pemisah koma serta diakhiri titik. Selanjutnya, sisipData menggeser elemen ke kanan untuk menyisipkan nama x pada posisi ke-p (indeks p - 1) sambil menambah n, lalu hapusData menggeser elemen ke kiri untuk menghapus elemen pada posisi ke-q (indeks q - 1) sambil mengurangi n, dengan mencetak hasil setelah tiap operasi.

## Kesimpulan
Berdasarkan pengerjaan Tugas Pendahuluan Modul 12 mengenai array dan tipe bentukan (struct) pada bahasa Go, penggunaan subprogram berbasis pointer terbukti efektif untuk memanipulasi data terstruktur maupun isi array secara langsung tanpa kehilangan perubahan di fungsi main. Pada pelamar.go, penyaringan data bertipe applicant ke array terpisah (salinLolos) dan perhitungan metrik agregat (rataDurasi) memisahkan logika seleksi dari proses I/O sekaligus menangani kasus kosong. Sementara itu, pada nama.go, operasi penyisipan (sisipData) dan penghapusan (hapusData) dengan pergeseran elemen serta validasi batas indeks menjaga konsistensi panjang array n secara aman.