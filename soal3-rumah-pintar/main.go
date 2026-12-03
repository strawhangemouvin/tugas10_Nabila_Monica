package main

import "fmt"

type perangkat interface {
	nyalakan()
	status() string
}

type lampu struct {
	nama  string
	nyala bool
}

func (l *lampu) nyalakan() {
	l.nyala = true
}

func (l lampu) status() string {
	if l.nyala {
		return fmt.Sprintf("%s: nyala", l.nama)
	}
	return fmt.Sprintf("%s: mati", l.nama)
}

type kipas struct {
	nama       string
	kecepatan int
}

func (k *kipas) nyalakan() {
	k.kecepatan = 1
}

func (k kipas) status() string {
	return fmt.Sprintf("%s: kecepatan %d", k.nama, k.kecepatan)
}

func main() {
	lampuTamu := lampu{nama: "Lampu tamu"}
	lampuDapur := lampu{nama: "Lampu dapur"}
	kipasKamar := kipas{nama: "Kipas kamar"}

	// Elemen slice ditulis dengan & karena method nyalakan() memakai pointer receiver sehingga tipe *lampu dan *kipas yang memenuhi interface perangkat serta mengubah data aslinya.
	daftarPerangkat := []perangkat{
		&lampuTamu,
		&lampuDapur,
		&kipasKamar,
	}

	fmt.Println("Sebelum:")
	for _, p := range daftarPerangkat {
		fmt.Println(p.status())
	}

	for _, p := range daftarPerangkat {
		p.nyalakan()
	}

	fmt.Println("Sesudah:")
	for _, p := range daftarPerangkat {
		fmt.Println(p.status())
	}
}