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