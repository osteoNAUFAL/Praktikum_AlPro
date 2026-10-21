package main

import "fmt"

func main() {
    var n int
    fmt.Scan(&n)

    jumlahFaktor := 0

    // Perulangan untuk mencari dan menampilkan seluruh faktor dari n
    for i := 1; i <= n; i++ {
        if n%i == 0 {
            fmt.Print(i, " ")
            jumlahFaktor++
        }
    }
    fmt.Println()

    // Bilangan prima adalah bilangan yang tepat memiliki 2 faktor (1 dan dirinya sendiri)
    if jumlahFaktor == 2 {
        fmt.Println("Ya")
    } else {
        fmt.Println("Tidak")
    }
}