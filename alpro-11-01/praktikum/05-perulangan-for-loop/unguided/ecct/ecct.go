package main

import "fmt"

func main() {
    var m int
    fmt.Scan(&m)

    penerimaSertifikat := 0

    // Perulangan untuk memproses data dari m mahasiswa
    for i := 0; i < m; i++ {
        var p, v, ga, fs, ci, tc int
        fmt.Scan(&p, &v, &ga, &fs, &ci, &tc)

        // Menghitung rata-rata nilai tes ECCT
        totalNilai := p + v + ga + fs + ci + tc
        rataRata := float64(totalNilai) / 6.0

        // Mengecek syarat minimal rata-rata 3.33
        if rataRata >= 3.33 {
            fmt.Println("Ya")
            penerimaSertifikat++
        } else {
            fmt.Println("Tidak")
        }
    }

    // Menampilkan total mahasiswa yang mendapat sertifikat
    fmt.Println(penerimaSertifikat)
}