package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/kaharnasyrhan/assignment1/bank"
	"github.com/kaharnasyrhan/assignment1/company"
	"github.com/kaharnasyrhan/assignment1/library"
	"github.com/kaharnasyrhan/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== Assignment 1 - Go Basics ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			library.RunMenu(scanner)
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Please choose 0-4.")
		}
	}
}
