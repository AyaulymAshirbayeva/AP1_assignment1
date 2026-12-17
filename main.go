package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/AyaulymAshirbayeva/AP1_assignment1/bank"
	"github.com/AyaulymAshirbayeva/AP1_assignment1/company"
	"github.com/AyaulymAshirbayeva/AP1_assignment1/library"
	"github.com/AyaulymAshirbayeva/AP1_assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== Main Menu ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {

		case "1":
			library.RunMenu(scanner)

		case "2":
			shapes.PrintShapes()

		case "3":
			company.RunMenu()
		case "4":
			bank.RunMenu(scanner)

		case "0":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}
