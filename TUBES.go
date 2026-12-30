package main

import "fmt"

func main() {
	// Tipe data: bool, string, int
	var berjalan bool = true
	var pilihan int
	var beratKg int
	var hargaPerKg int
	var totalHargaAwal int
	var keuntungan int
	var totalKeseluruhan int = 0
	var totalKeuntungan int = 0
	var namaHasil string
	var lanjut string
	var jumlahTransaksi int = 0

	fmt.Println("=======================================================")
	fmt.Println("   APLIKASI PENGELOLAAN PENJUALAN HASIL PERTANIAN")
	fmt.Println("         DAN PERHITUNGAN KEUNTUNGAN PETANI")
	fmt.Println("=======================================================")

	// While loop (di Golang menggunakan 'for kondisi')
	for berjalan {
		fmt.Println("\nDaftar Hasil Pertanian:")
		fmt.Println("1. Padi     (Rp 6.000 / kg)")
		fmt.Println("2. Jagung   (Rp 5.000 / kg)")
		fmt.Println("3. Kedelai  (Rp 10.000 / kg)")
		fmt.Println("4. Cabai    (Rp 30.000 / kg)")
		fmt.Println("5. Tomat    (Rp 8.000 / kg)")
		fmt.Println("6. Keluar")
		fmt.Print("Pilih nomor hasil pertanian (1-6): ")
		fmt.Scan(&pilihan)

		// While if / If else & Nested if untuk menentukan pilihan dan harga
		if pilihan == 6 {
			berjalan = false
			fmt.Println("\nKeluar dari menu transaksi...")
		} else if pilihan >= 1 && pilihan <= 5 {
			// Menentukan nama dan harga per kg
			if pilihan == 1 {
				namaHasil = "Padi"
				hargaPerKg = 6000
			} else if pilihan == 2 {
				namaHasil = "Jagung"
				hargaPerKg = 5000
			} else if pilihan == 3 {
				namaHasil = "Kedelai"
				hargaPerKg = 10000
			} else if pilihan == 4 {
				namaHasil = "Cabai"
				hargaPerKg = 30000
			} else {
				namaHasil = "Tomat"
				hargaPerKg = 8000
			}

			// Validasi input berat dengan while loop
			beratKg = 0
			for beratKg <= 0 {
				fmt.Print("Masukkan jumlah hasil panen ", namaHasil, " (dalam kg): ")
				fmt.Scan(&beratKg)

				if beratKg <= 0 {
					fmt.Println("Error: Berat harus lebih dari 0 kg! Silakan input ulang.")
				}
			}

			// Perhitungan harga awal & keuntungan 20% (pakai int: * 20 / 100)
			totalHargaAwal = beratKg * hargaPerKg
			keuntungan = (totalHargaAwal * 20) / 100

			// Nested if: memberikan keterangan kategori penjualan
			var kategori string
			if beratKg >= 100 {
				if totalHargaAwal >= 1000000 {
					kategori = "Grosir Besar"
				} else {
					kategori = "Grosir Menengah"
				}
			} else {
				kategori = "Eceran / Standar"
			}

			// Simpan ke rekap akhir
			totalKeseluruhan = totalKeseluruhan + totalHargaAwal
			totalKeuntungan = totalKeuntungan + keuntungan
			jumlahTransaksi = jumlahTransaksi + 1

			// Output per transaksi
			fmt.Println("\n--- STRUK PENJUALAN ---")
			fmt.Println("Hasil Pertanian : ", namaHasil)
			fmt.Println("Kategori        : ", kategori)
			fmt.Println("Jumlah (kg)     : ", beratKg, "kg")
			fmt.Println("Harga per kg    : Rp", hargaPerKg)
			fmt.Println("Total Harga     : Rp", totalHargaAwal)
			fmt.Println("Keuntungan (20%): Rp", keuntungan)
			fmt.Println("-----------------------")

			// Tanya apakah ingin lanjut transaksi lain
			fmt.Print("\nInput penjualan lagi? (y/n): ")
			fmt.Scan(&lanjut)

			if lanjut == "n" || lanjut == "N" {
				berjalan = false
			}
		} else {
			fmt.Println("Pilihan tidak valid! Masukkan angka 1 sampai 6.")
		}
	}

	// For loop + For if untuk menampilkan rekap akhir (hanya jika ada transaksi)
	if jumlahTransaksi > 0 {
		fmt.Println("\n=======================================================")
		fmt.Println("            REKAPITULASI AKHIR PENJUALAN")
		fmt.Println("=======================================================")

		// For loop sederhana untuk cetak garis pemisah / daftar nomor transaksi
		for i := 1; i <= jumlahTransaksi; i++ {
			if i == jumlahTransaksi {
				fmt.Println("Total Transaksi Selesai :", i, "transaksi")
			}
		}

		fmt.Println("Total Harga Awal Semua  : Rp", totalKeseluruhan)
		fmt.Println("Total Keuntungan (20%)  : Rp", totalKeuntungan)
		fmt.Println("=======================================================")
	} else {
		fmt.Println("\nTidak ada transaksi yang dilakukan.")
	}

	fmt.Println("Terima kasih telah menggunakan aplikasi ini!")
}
