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