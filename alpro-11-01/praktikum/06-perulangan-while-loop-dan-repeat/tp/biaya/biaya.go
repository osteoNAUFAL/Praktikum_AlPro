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