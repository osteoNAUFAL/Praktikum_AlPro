package main

import "fmt"

const NMAX = 100

type book struct {
	code, title string
	borrowed    int
	pages       int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	*n = 0
	var kode string
	for *n < NMAX {
		fmt.Scan(&kode)
		if kode == "SELESAI" {
			break
		}
		T[*n].code = kode
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	i := 0
	for i < *n {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	if n <= 0 {
		return -1
	}
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed || (T[i].borrowed == T[idx].borrowed && T[i].pages < T[idx].pages) {
			idx = i
		}
	}
	return idx
}

func main() {
	var T books
	var n, x int

	bacaData(&T, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(T, n)

	hapusBuku(&T, &n, x)

	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}

	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	cetakData(T, n)

	fmt.Printf("Total peminjaman: %d\n", totalPinjam(T, n))

	fav := idxFavorit(T, n)
	fmt.Println("Buku paling sering dipinjam:")
	fmt.Printf("%s %s %d %d\n", T[fav].code, T[fav].title, T[fav].borrowed, T[fav].pages)
}