package main

import "fmt"

const nMax = 1000

type TabInt [nMax]int

func main() {
	data := TabInt{18, 7, 25, 7, 12, 31}
	n := 6
	aktif :=data[:n]

	fmt.Println("JUmlah data pada Variabel Aktif adalah : ", len(aktif))
	fmt.Println("Data aktif : ", aktif)
	fmt.Println("Data Aktif0 : ", aktif[0:len(aktif)])
}