package main

import (
	"fmt"
	"soal1-package-nilai/nilai"
)

func main() {
	rataAni := nilai.Rata(90, 85, 88)
	rataBudi := nilai.Rata(60, 72, 55)

	fmt.Printf("Ani : rata-rata %.2f (%s)\n", rataAni, nilai.Predikat(rataAni))
	fmt.Printf("Budi: rata-rata %.2f (%s)\n", rataBudi, nilai.Predikat(rataBudi))
}