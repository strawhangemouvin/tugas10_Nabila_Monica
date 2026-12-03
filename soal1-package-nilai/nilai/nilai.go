package nilai

func jumlah(daftar []int) int {
	total := 0
	for _, n := range daftar {
		total += n
	}
	return total
}

func Rata(daftar ...int) float64 {
	if len(daftar) == 0 {
		return 0
	}
	return float64(jumlah(daftar)) / float64(len(daftar))
}

func Predikat(r float64) string {
	if r >= 85 {
		return "A"
	} else if r >= 70 {
		return "B"
	} else if r >= 55 {
		return "C"
	}
	return "D"
}