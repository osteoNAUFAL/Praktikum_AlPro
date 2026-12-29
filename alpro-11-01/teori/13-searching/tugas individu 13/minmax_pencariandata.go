package main

import "fmt"

const NMAX = 100

type Monster struct {
	nama                       string
	hp, attack, defense, speed int
}

func cariMinMax(data []Monster) (string, string) {
	idxMax, idxMin := 0, 0

	for i := 1; i < len(data); i++ {
		if data[i].hp > data[idxMax].hp {
			idxMax = i
		}
		if data[i].hp < data[idxMin].hp {
			idxMin = i
		}
	}

	return data[idxMax].nama, data[idxMin].nama
}

func cariMonster(data []Monster, nama string) (Monster, bool) {
	for _, monster := range data {
		if monster.nama == nama {
			return monster, true
		}
	}
	return Monster{}, false
}

func main() {
	var n int
	fmt.Scan(&n)

	monsters := make([]Monster, n)
	for i := 0; i < n; i++ {
		fmt.Scan(
			&monsters[i].nama,
			&monsters[i].hp,
			&monsters[i].attack,
			&monsters[i].defense,
			&monsters[i].speed,
		)
	}

	var namaDicari string
	fmt.Scan(&namaDicari)

	namaMax, namaMin := cariMinMax(monsters)
	fmt.Println(namaMax)
	fmt.Println(namaMin)

	monster, ditemukan := cariMonster(monsters, namaDicari)
	if ditemukan {
		fmt.Printf(
			"%s %d %d %d %d\n",
			monster.nama,
			monster.hp,
			monster.attack,
			monster.defense,
			monster.speed,
		)
	} else {
		fmt.Println("Monster tidak ditemukan")
	}
}
