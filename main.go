package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/zen3ryx/assignment1/bank"
	"github.com/zen3ryx/assignment1/company"
	"github.com/zen3ryx/assignment1/library"
	"github.com/zen3ryx/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n1 Library  2 Shapes  3 Company  4 Bank  0 Exit")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			library.RunMenu()
		case "2":
			shapes.PrintAll()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu()
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
