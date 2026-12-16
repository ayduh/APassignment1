package library

import (
	"bufio"
	"fmt"
	"sort"
	"strings"
)

func ask(in *bufio.Scanner, label string) string {
	fmt.Print(label)
	in.Scan()
	return strings.TrimSpace(in.Text())
}

// RunMenu runs the library console menu until the user chooses Back.
func RunMenu(in *bufio.Scanner) {
	lib := NewLibrary()
	for {
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		fmt.Print("> ")
		if !in.Scan() {
			return
		}
		switch strings.TrimSpace(in.Text()) {
		case "1":
			b := Book{ID: ask(in, "ID: ")}
			if lib.HasBook(b.ID) {
				fmt.Println("Error:", lib.AddBook(b))
				continue
			}
			b.Title = ask(in, "Title: ")
			b.Author = ask(in, "Author: ")
			if err := lib.AddBook(b); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			if err := lib.BorrowBook(ask(in, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			if err := lib.ReturnBook(ask(in, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			sort.Slice(books, func(i, j int) bool { return books[i].ID < books[j].ID })
			for _, b := range books {
				fmt.Printf("%s: %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown choice.")
		}
	}
}
