package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/aidarmurat/assignment1/bank"
	"github.com/aidarmurat/assignment1/company"
	"github.com/aidarmurat/assignment1/library"
	"github.com/aidarmurat/assignment1/shapes"
)

func main() {
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("=== Assignment 1 ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		if !in.Scan() {
			return
		}
		switch strings.TrimSpace(in.Text()) {
		case "1":
			library.RunMenu(in)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.RunMenu(in)
		case "0":
			fmt.Println("Bye.")
			return
		default:
			fmt.Println("Unknown choice.")
		}
	}
}
