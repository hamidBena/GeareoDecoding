package main

import "fmt"

func printMenu() {
	fmt.Println("  1) List circuits in a save")
	fmt.Println("  2) Remove circuit by name")
	fmt.Println("  3) Copy circuit source -> target")
	fmt.Println("  4) Move circuit source -> target")
	fmt.Println("  5) Export circuit to JSON")
	fmt.Println("  6) Import circuit from JSON")
	fmt.Println("  7) Format Save into readable JSON")
	fmt.Println("  8) Auto Builders")
	fmt.Println("  9) Restore Backup save")
	fmt.Println("  0) Exit")
}

func printAutoBuildersMenu() {
	fmt.Println("  1) Build ROM Circuit")
	fmt.Println("  2) Build Display Faceplate")
	fmt.Println("  3) Build Inner Display")
	fmt.Println("  0) Back to Main Menu")
}
