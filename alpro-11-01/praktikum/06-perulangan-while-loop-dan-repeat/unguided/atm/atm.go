package main

import "fmt"

func main() {
	var password string
	var salah int = 0
	var loginBerhasil bool = false
	var saldo int = 10000000
	var pilihan int

	// Proses login dengan maksimal 3 kali percobaan
	for salah < 3 && !loginBerhasil {
		fmt.Print("Masukkan password ATM: ")
		fmt.Scan(&password)

		if password == "1234" {
			loginBerhasil = true
			fmt.Println("Login berhasil!")
		} else {
			salah++
			fmt.Println("Password salah. Silakan coba lagi.")
		}
	}

	// Jika salah 3 kali berturut-turut
	if !loginBerhasil {
		fmt.Println("ATM terblokir. Program selesai.")
		return
	}

	// Menu ATM (berulang selama pengguna belum memilih keluar / pilihan 3)
	for pilihan != 3 {
		fmt.Println("Menu ATM:")
		fmt.Println("1. Lihat Saldo")
		fmt.Println("2. Tarik Uang")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			fmt.Printf("Saldo Anda: Rp %d\n", saldo)
		} else if pilihan == 2 {
			var tarik int
			fmt.Print("Masukkan jumlah uang yang ingin ditarik: Rp ")
			fmt.Scan(&tarik)

			if tarik <= saldo {
				saldo -= tarik
				fmt.Printf("Anda berhasil menarik uang sebesar Rp %d\n", tarik)
				fmt.Printf("Saldo tersisa: Rp %d\n", saldo)
			} else {
				fmt.Println("Saldo tidak mencukupi.")
			}
		} else if pilihan == 3 {
			fmt.Println("Keluar dari sistem. Terima kasih!")
		}
	}
}
