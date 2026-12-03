package main

import "fmt"

func main() {
	data := []any{10, "go", 2.5, true, "lang", 7, false, nil, 0.5, true}

	totalAngka := 0.0
	gabungan := ""
	jumlahTrue := 0
	lainnya := 0

	for _, item := range data {
		switch v := item.(type) {
		case int:
			totalAngka += float64(v)
		case float64:
			totalAngka += v
		case string:
			gabungan += v
		case bool:
			if v {
				jumlahTrue++
			}
		default:
			lainnya++
		}
	}

	fmt.Printf("Total angka: %.1f\n", totalAngka)
	fmt.Printf("Gabungan : %s\n", gabungan)
	fmt.Printf("Jumlah true: %d\n", jumlahTrue)
	fmt.Printf("Lainnya : %d\n", lainnya)
}