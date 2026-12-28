package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func tampilkanQRIS(total int) {
	fmt.Println("\n=== PEMBAYARAN QRIS ===")
	fmt.Printf("Total pembayaran: Rp%d\n", total)
	fmt.Println("Membuka gambar QRIS...")
	fmt.Println("Pastikan nama merchant yang muncul adalah GONDRONG TOPUP.")
	fmt.Println("Masukkan nominal sesuai total jika aplikasi pembayaran memintanya.")
	fmt.Println("Jangan lanjutkan jika nama merchant atau detail pembayaran tidak sesuai.")
	fmt.Println("Program ini belum memverifikasi pembayaran secara otomatis.")

	// Letakkan qris.webp di folder yang sama dengan main.go.
	qrisPath, err := filepath.Abs("qris.webp")
	if err != nil {
		fmt.Println("Tidak dapat menentukan lokasi gambar QRIS:", err)
		return
	}
	if _, err := os.Stat(qrisPath); err != nil {
		fmt.Println("Gambar QRIS tidak ditemukan. Pastikan qris.webp ada di folder proyek.")
		return
	}

	// Membuka gambar QRIS dengan aplikasi foto bawaan Windows.
	if err := exec.Command("cmd", "/c", "start", "", qrisPath).Start(); err != nil {
		fmt.Println("Gagal membuka gambar QRIS:", err)
		fmt.Println("Silakan buka qris.webp secara manual.")
	}
}

func main() {
	var username string
	var choice int
	var amount int
	var price int
	var robux int
	var total int
	var payment int
	var repeat string
	var valid bool

	fmt.Println("========================================")
	fmt.Println("          ROBLOX TOP UP APP")
	fmt.Println("========================================")

	fmt.Print("Enter your Roblox username: ")
	fmt.Scan(&username)

	repeat = "y"

	for repeat == "y" || repeat == "Y" {
		fmt.Println("\n=== SELECT A ROBUX PACKAGE ===")
		fmt.Println("1. 80 Robux - Rp15.000")
		fmt.Println("2. 400 Robux - Rp75.000")
		fmt.Println("3. 800 Robux - Rp149.000")
		fmt.Println("4. 1700 Robux - Rp299.000")

		fmt.Print("Select a package (1-4): ")
		fmt.Scan(&choice)

		valid = true
		switch choice {
		case 1:
			robux, price = 80, 15000
		case 2:
			robux, price = 400, 75000
		case 3:
			robux, price = 800, 149000
		case 4:
			robux, price = 1700, 299000
		default:
			fmt.Println("Invalid package selection!")
			valid = false
		}

		if valid {
			fmt.Print("Enter the number of packages: ")
			fmt.Scan(&amount)

			if amount > 0 {
				total = price * amount
				fmt.Println("\n=== ORDER DETAILS ===")
				fmt.Println("Username :", username)
				fmt.Println("Robux    :", robux*amount)
				fmt.Println("Amount   :", amount)
				fmt.Printf("Total    : Rp%d\n", total)

				fmt.Println("\n=== PAYMENT METHOD ===")
				fmt.Println("1. QRIS")
				fmt.Println("2. Bank Transfer")
				fmt.Print("Select payment method (1-2): ")
				fmt.Scan(&payment)

				switch payment {
				case 1:
					tampilkanQRIS(total)
				case 2:
					fmt.Println("\n=== BANK TRANSFER ===")
					fmt.Println("Account Number: 67076067")
					fmt.Printf("Transfer amount: Rp%d\n", total)
					fmt.Println("Pastikan nama penerima dan nomor rekening benar sebelum transfer.")
					fmt.Println("Program ini belum memverifikasi pembayaran secara otomatis.")
				default:
					fmt.Println("Invalid payment method!")
				}
			} else {
				fmt.Println("Number of packages must be more than 0!")
			}
		}

		fmt.Print("\nTop up again? (y/n): ")
		fmt.Scan(&repeat)
	}

	fmt.Println("\nThank you for using Roblox Top Up App!")
}
