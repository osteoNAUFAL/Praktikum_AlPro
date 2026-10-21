# <h1 align="center">Tugas Pendahuluan Modul 06 - Perulangan WHILE</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

### 1. 2terendah.go

```go
package main

import "fmt"

func main() {
    var n int
    fmt.Scan(&n)

    var namaMin1, namaMin2 string
    var min1, min2 int

    i := 1
    for i <= n {
        var nama string
        var nilai int
        fmt.Scan(&nama, &nilai)

        if i == 1 {
            min1 = nilai
            namaMin1 = nama
            min2 = 999999 // Inisialisasi nilai tinggi sementara
            namaMin2 = ""
        } else if i == 2 {
            if nilai < min1 {
                min2 = min1
                namaMin2 = namaMin1
                min1 = nilai
                namaMin1 = nama
            } else {
                min2 = nilai
                namaMin2 = nama
            }
        } else {
            if nilai < min1 {
                min2 = min1
                namaMin2 = namaMin1
                min1 = nilai
                namaMin1 = nama
            } else if nilai < min2 {
                min2 = nilai
                namaMin2 = nama
            }
        }
        i++
    }

    fmt.Println(namaMin1)
    fmt.Println(namaMin2)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/06-perulangan-while-loop-dan-repeat/images/2terendah.pngg)


#### Deskripsi
Program ini menerima masukan jumlah siswa $n$ diikuti data nama serta nilai masing-masing, lalu menggunakan perulangan gaya while (for i <= n) untuk membandingkan dan melacak dua nilai serta nama siswa terendah pertama dan kedua secara dinamis, sehingga di akhir program dapat menampilkan nama siswa dengan nilai paling rendah dan peringkat kedua terendah dengan tepat.

### 2. biaya.go

```go
package main

import "fmt"

func main() {
    var n int
    fmt.Scan(&n)

    biaya := 10000000.0
    i := 1

    // Perulangan while untuk menghitung kenaikan biaya kuliah setiap tahun
    for i < n {
        biaya = biaya + (biaya * 0.06)
        i++
    }

    fmt.Printf("%.0f\n", biaya)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/06-perulangan-while-loop-dan-repeat/images/biaya.png)


#### Deskripsi
Program ini membaca tahun ke-$n$ sebagai masukan dan menggunakan perulangan berbasis kondisi for untuk mensimulasikan kenaikan biaya kuliah awal sebesar Rp 10.000.000 yang bertambah secara majemuk sebesar 6% dari tahun sebelumnya pada setiap tahun berjalan, lalu menampilkan hasil estimasi biaya akhir pada tahun ke-$n$ yang telah dibulatkan ke rupiah terdekat menggunakan format %.0f.

### 3. deret.go

```go
package main

import "fmt"

func main() {
    var n int
    fmt.Scan(&n)

    jumlah := 0
    i := 1

    // Perulangan while untuk menjumlahkan deret dari 1 hingga n
    for i <= n {
        jumlah += i
        i++
    }

    fmt.Println(jumlah)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/06-perulangan-while-loop-dan-repeat/images/deret.png)


#### Deskripsi
Program ini membaca sebuah bilangan bulat positif $n$ sebagai batas deret, kemudian memanfaatkan struktur perulangan gaya for kondisi (sebagai pengganti while) yang berjalan dari 1 hingga $n$ untuk menghitung total akumulasi penjumlahan deret bilangan bulat tersebut secara berurutan ($S = 1 + 2 + \dots + n$) dan mencetak hasil akhirnya.

### 4. lulus.go

```go
package main

import "fmt"

func main() {
    var nilai int

    // Perulangan while menggunakan for kondisi untuk input berulang sampai bernilai -1
    for {
        fmt.Print("Masukkan nilai Anda: ")
        fmt.Scan(&nilai)

        if nilai == -1 {
            fmt.Println("Program selesai.")
            break
        }

        if nilai >= 60 {
            fmt.Println("Anda lulus ujian.")
        } else {
            fmt.Println("Anda tidak lulus ujian.")
        }
    }
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/06-perulangan-while-loop-dan-repeat/images/lulus.png)


#### Deskripsi
Program ini menggunakan struktur perulangan for tanpa henti (infinite loop berbasis kondisi di dalam) untuk meminta pengguna memasukkan nilai ujian secara berulang, di mana program akan mengevaluasi apakah nilai tersebut memenuhi batas kelulusan minimal 60 untuk mencetak pesan kelulusan atau tidak lulus, serta otomatis menghentikan perulangan dan mencetak pesan selesai ketika pengguna memasukkan angka -1.


## Kesimpulan
Berdasarkan keempat program tugas pendahuluan yang telah dikerjakan, dapat disimpulkan bahwa struktur perulangan berbasis kondisi (*while-style for*) dalam bahasa Go sangat andal dan fleksibel untuk menyelesaikan berbagai pola kasus komputasi iteratif, mulai dari pengolahan kontrol alur berbasis masukan dinamis tak tentu seperti pengecekan kelulusan berulang pada `lulus.go`, perhitungan akumulasi deret bilangan bulat $1$ hingga $n$ pada `deret.go`, pencarian nilai minimum jamak untuk menyeleksi peringkat data terendah siswa pada `duaterendah.go`, hingga simulasi proyeksi keuangan majemuk kenaikan biaya kuliah tahunan menggunakan tipe data pecahan pada `biaya.go`.