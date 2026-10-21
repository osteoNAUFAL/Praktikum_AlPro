# <h1 align="center">Tugas Pendahuluan Modul 5 - Perulangan for</h1>
<p align="center">Osteo Naufal Al Badi - 109092600010</p>

### 1. ganjil.go

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	var jumlah int = 0

	for i := 1; i <= n; i += 2 {
		fmt.Print(i, " ")
		jumlah += i
	}

	fmt.Println()
	fmt.Println(jumlah)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/05-perulangan-for-loop/images/bilanganganjil.png)


#### Deskripsi
Program ini menggunakan perulangan for dengan langkah penambahan 2 (i += 2) untuk menampilkan deret bilangan ganjil secara berurutan mulai dari 1 hingga $n$, sekaligus menghitung dan mencetak jumlah total keseluruhan bilangan ganjil tersebut.  

### 2. perkalian.go

```go
package main

import "fmt"

func main() {
    var a, b int
    fmt.Scan(&a, &b)

    for i := 1; i <= b; i++ {
        fmt.Printf("%d x %d = %d\n", a, i, a*i)
    }
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/05-perulangan-for-loop/images/perkalian.png)


#### Deskripsi
Program ini memanfaatkan struktur perulangan for yang berjalan dari 1 hingga batas $b$ untuk menampilkan tabel perkalian bilangan $a$ secara terstruktur dalam format perkalian standar dari $a \times 1$ sampai $a \times b$.

## Kesimpulan
Kesimpulannya, struktur perulangan for dalam bahasa Go sangat fleksibel digunakan baik dengan tiga komponen lengkap maupun hanya kondisi untuk menggantikan fungsi while, serta terbukti efektif dalam menyelesaikan berbagai permasalahan komputasi iteratif seperti mencetak deret bilangan ganjil beserta jumlah totalnya dan menyusun tabel perkalian secara terstruktur.