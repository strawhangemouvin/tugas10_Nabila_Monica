package main

import "fmt"

type pekerja interface {
	nama() string
	gaji() int
}

type tetap struct {
	namaKaryawan string
	gajiPokok    int
	tunjangan    int
}

func (t tetap) nama() string {
	return t.namaKaryawan
}

func (t tetap) gaji() int {
	return t.gajiPokok + t.tunjangan
}

type kontrak struct {
	namaKaryawan string
	upahHarian   int
	hariKerja    int
}

func (k kontrak) nama() string {
	return k.namaKaryawan
}

func (k kontrak) gaji() int {
	return k.upahHarian * k.hariKerja
}

type magang struct {
	namaKaryawan string
	uangSaku     int
}

func (m magang) nama() string {
	return m.namaKaryawan
}

func (m magang) gaji() int {
	return m.uangSaku
}

func main() {
	daftarPekerja := []pekerja{
		tetap{namaKaryawan: "Sinta", gajiPokok: 6000000, tunjangan: 1500000},
		kontrak{namaKaryawan: "Bayu", upahHarian: 250000, hariKerja: 22},
		magang{namaKaryawan: "Dimas", uangSaku: 1500000},
	}

	total := 0
	for _, p := range daftarPekerja {
		g := p.gaji()
		total += g
		fmt.Printf("%s : Rp%d\n", p.nama(), g)
	}

	fmt.Printf("Total : Rp%d\n", total)
}
