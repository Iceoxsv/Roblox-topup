package main

import "fmt"

func main() {
	var username string
	var choice int
	var amount int
	var price int
	var robux int
	var total int
	var repeat string
	var valid bool

	fmt.Println("========================================")
	fmt.Println("          ROBLOX TOP UP APP")
	fmt.Println("========================================")

	fmt.Println("Enter your Roblox username: ")
	fmt.Scan(&username)

	repeat = "y"

	for repeat == "y" || repeat == "Y" {

		fmt.Println("\n=== SELECT A ROBUX PACKAGE ===")
		fmt.Println("1. 80 Robux - Rp15.000")
		fmt.Println("2. 400 Robux - Rp75.000")
		fmt.Println("3. 800 Robux - Rp149.000")
		fmt.Println("4. 1700 Robux - Rp299.000")

		fmt.Println("Select a package (1-4): ")
		fmt.Scan(&choice)

		valid = true

		switch choice {
		case 1:
			robux = 80
			price = 15000

		case 2:
			robux = 400
			price = 75000

		case 3:
			robux = 800
			price = 149000

		case 4:
			robux = 1700
			price = 299000

		default:
			fmt.Println("Invalid package selection!")
			valid = false
		}

		if valid {
			fmt.Println("Enter the number of packages: ")
			fmt.Scan(&amount)

			if amount > 0 {
				total = price * amount

				fmt.Println("\n=== ORDER DETAILS ===")
				fmt.Println("Username :", username)
				fmt.Println("Robux	  :", robux*amount)
				fmt.Println("Amount	  :", amount)
				fmt.Println("Total	  :", total)

			} else {
				fmt.Println("Number of the packages must be more than 0!")
			}
		}
		fmt.Println("\nTop up again? (y/n): ")
		fmt.Scan(&repeat)
	}
	fmt.Println("\nThank you for using Roblox Top Up App!")
}
