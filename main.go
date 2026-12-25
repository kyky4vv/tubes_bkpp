package main

import (
	"fmt"
	"strings"
)

func main() {
	var nama string
	var jabatan string

	var hariKerja int
	var hariHadir int
	var jamLembur int
	var nilaiKinerja int
	var hariTidakHadir int

	var gajiPokok float64
	var tunjanganJabatan float64
	var tunjanganKehadiran float64
	var uangLembur float64
	var bonus float64
	var potongan float64
	var gajiBersih float64

	
	var valid bool

	for {
		fmt.Println("\n--- INPUT DATA KARYAWAN ---")

		nama = inputTeks("Masukan nama: ")
		jabatan = strings.ToLower(inputTeks("Masukan jabatan (direktur | manajer | supervisor | staf): "))

		gajiPokok, tunjanganJabatan, valid = getGajiDanTunjangan(jabatan)
		if !valid {
			fmt.Println("Jabatan tidak valid, ulangi dari awal.")
			continue
		}

		hariKerja, valid = inputAngka("Masukan hari kerja: ")
		if !valid || hariKerja <= 0 {
			fmt.Println("Hari kerja harus berupa angka lebih dari 0! ulangi dari awal.")
			continue
		}

		hariHadir, valid = inputAngka("Masukan hari hadir: ")
		if !valid || hariHadir < 0 || hariHadir > hariKerja {
			fmt.Println("Hari hadir tidak valid, ulangi dari awal.")
			continue
		}

		jamLembur, valid = inputAngka("Masukan jam lembur: ")
		if !valid || jamLembur < 0 {
			fmt.Println("Jam lembur tidak valid, ulangi dari awal.")
			continue
		}

		nilaiKinerja, valid = inputAngka("Masukan nilai kinerja: ")
		if !valid {
			fmt.Println("Nilai kinerja harus berupa angka, ulangi dari awal.")
			continue
		}

		hariTidakHadir, valid = inputAngka("Masukan hari tidak hadir: ")
		if !valid || hariTidakHadir < 0 || hariTidakHadir > (hariKerja - hariHadir) {
			fmt.Println("Hari tidak hadir tidak valid, ulangi dari awal.")
			continue
		}

		
		tunjanganKehadiran = (float64(hariHadir) / float64(hariKerja)) * 500000
		uangLembur = hitungLembur(gajiPokok, jamLembur)
		bonus = hitungBonus(gajiPokok, nilaiKinerja)
		potongan = (gajiPokok / float64(hariKerja)) * float64(hariTidakHadir)
		gajiBersih = gajiPokok + tunjanganJabatan + tunjanganKehadiran + uangLembur + bonus - potongan

		break 
	}
  	fmt.Println("\n=== RINCIAN GAJI ===")
	fmt.Printf("Nama Karyawan       : %s\n", nama)
	fmt.Printf("Jabatan             : %s\n", jabatan)
	fmt.Printf("Gaji Pokok          : Rp%.0f\n", gajiPokok)
	fmt.Printf("Tunjangan Jabatan   : Rp%.0f\n", tunjanganJabatan)
	fmt.Printf("Tunjangan Kehadiran : Rp%.0f\n", tunjanganKehadiran)
	fmt.Printf("Uang Lembur         : Rp%.0f\n", uangLembur)
	fmt.Printf("Bonus               : Rp%.0f\n", bonus)
	fmt.Printf("Potongan            : Rp%.0f\n", potongan)
	fmt.Printf("Total Gaji Bersih   : Rp%.0f\n", gajiBersih)
}

func inputTeks(pesan string) string {
	var teks string
	fmt.Print(pesan)
	fmt.Scan(&teks)
	return strings.TrimSpace(teks)
}

func inputAngka(pesan string) (int, bool) {
	var angka int
	var err error
	var buang string

	fmt.Print(pesan)
	_, err = fmt.Scan(&angka)
	if err != nil {
		fmt.Scan(&buang)
		return 0, false
	}
	return angka, true
}

func getGajiDanTunjangan(jabatan string) (float64, float64, bool) {
	switch jabatan {
	case "direktur":
		return 10000000, 2000000, true
	case "manajer":
		return 8000000, 1500000, true
	case "supervisor":
		return 6000000, 1000000, true
	case "staff", "staf":
		return 4500000, 500000, true
	default:
		return 0, 0, false
	}
}

func hitungLembur(gajiPokok float64, jamLembur int) float64 {
	var upahPerJam float64

	if jamLembur <= 0 {
		return 0
	}
	upahPerJam = gajiPokok / 173
	return (1.5 + float64(jamLembur-1)*2) * upahPerJam
}

func hitungBonus(gajiPokok float64, nilai int) float64 {
	switch {
	case nilai >= 90:
		return gajiPokok * 0.10
	case nilai >= 80:
		return gajiPokok * 0.07
	case nilai >= 70:
		return gajiPokok * 0.05
	default:
		return 0
	}
}
