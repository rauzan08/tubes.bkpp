package main

import "fmt"

func main() {

	var Jumlah_Mahasiswa, Jumlah_Mata_Kuliah, i, j, sks, totalSks int
	var nilai, bobot, totalMutu, ip float64
	var Nama_Mahasiswa, Nama_Mata_Kuliah, grade, GradeAkhir, status, ulang, keterangan string
	var lulus bool

	ulang = "y"

	
	for ulang == "y" {
		fmt.Println("=== PENGOLAHAN NILAI MAHASISWA ===")
		fmt.Print("Masukkan jumlah mahasiswa: ")
		fmt.Scan(&Jumlah_Mahasiswa)

		if Jumlah_Mahasiswa <= 0 {
			fmt.Println("Error: Jumlah mahasiswa harus lebih dari 0.")
		} else {
			i = 1
			
			for i <= Jumlah_Mahasiswa {
				fmt.Println("\n--- Mahasiswa ke-", i, "---")
				fmt.Print("Nama mahasiswa: ")
				fmt.Scan(&Nama_Mahasiswa)
				fmt.Print("Jumlah mata kuliah: ")
				fmt.Scan(&Jumlah_Mata_Kuliah)

				if Jumlah_Mata_Kuliah <= 0 {
					fmt.Println("Error: Jumlah mata kuliah harus lebih dari 0.")
				} else {
					totalSks = 0
					totalMutu = 0.0
					j = 1

					for j <= Jumlah_Mata_Kuliah {
						fmt.Println("\nMata kuliah ke-", j)
						fmt.Print("Nama Mata Kuliah: ")
						fmt.Scan(&Nama_Mata_Kuliah)
						fmt.Print("Jumlah SKS: ")
						fmt.Scan(&sks)
						fmt.Print("Nilai Angka (0-100): ")
						fmt.Scan(&nilai)

						if sks <= 0 {
							fmt.Println("Error: SKS harus lebih dari 0. Ulangi input MK!")
						} else if nilai < 0 {
							fmt.Println("Error: Nilai tidak boleh kurang dari 0. Ulangi input MK!")
						} else if nilai > 100 {
							fmt.Println("Error: Nilai tidak boleh lebih dari 100. Ulangi input MK!")
						} else {
							
							if nilai >= 85 {
								grade = "A"
								bobot = 4.0
								keterangan = "Istemewa"
							} else if nilai <85 && nilai > 75 {
								grade = "AB"
								bobot = 3.5
								keterangan = "Baik Sekali"
							} else if nilai <= 75 && nilai > 65 {
								grade = "B"
								bobot = 3.0
								keterangan = "Baik"
							} else if nilai <= 65 && nilai > 60 {
								grade = "BC"
								bobot = 2.5
								keterangan = "Cukup Baik"
							} else if nilai <= 60 && nilai > 50 {
								grade = "C"
								bobot = 2.0
								keterangan = "Cukup"
							} else if nilai <= 50 && nilai > 40 {
								grade = "D"
								bobot = 1.0
								keterangan = "Kurang"
							} else if nilai <= 40 {
								grade = "E"
								bobot = 0.0
								keterangan = "Tidak Lulus Mata Kuliah"
							}

							fmt.Println("Grade", Nama_Mata_Kuliah, ":", grade, "(", keterangan, ")")

							totalSks = totalSks + sks
							totalMutu = totalMutu + (bobot * float64(sks))
							j = j + 1
						}
					}

					
					ip = totalMutu / float64(totalSks)

					if ip == 4.0 {
						GradeAkhir = "A"
					} else if ip >= 3.5 {
						GradeAkhir = "AB"
					} else if ip >= 3.0 {
						GradeAkhir = "B"
					} else if ip >= 2.5 {
						GradeAkhir = "BC"
					} else if ip >= 2.0 {
						GradeAkhir = "C"
					} else if ip >= 1.0 {
						GradeAkhir = "D"
					} else {
						GradeAkhir = "E"
					} 
					
					lulus = ip >= 2.80
					if lulus {
						status = "LULUS"
					} else {
						status = "TIDAK LULUS"
					}
					
					fmt.Println("\n=== HASIL AKHIR===")
					fmt.Println("Nama      :", Nama_Mahasiswa)
					fmt.Println("Total SKS :", totalSks)
					fmt.Println("IP        :", ip)
					fmt.Println("Grade Akhir :", GradeAkhir)
					fmt.Println("Status    :", status)
				}

				i = i + 1
			}
		}

		fmt.Print("\nHitung lagi? (y/n): ")
		fmt.Scan(&ulang)
	}

	fmt.Println("Selesai.")
}