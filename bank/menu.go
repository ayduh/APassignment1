package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func ask(in *bufio.Scanner, label string) string {
	fmt.Print(label)
	in.Scan()
	return strings.TrimSpace(in.Text())
}

func askAmount(in *bufio.Scanner) (float64, bool) {
	amount, err := strconv.ParseFloat(ask(in, "Amount: "), 64)
	if err != nil {
		fmt.Println("Error: amount must be a number")
		return 0, false
	}
	return amount, true
}

// RunMenu opens an account and runs the bank console menu until Back.
func RunMenu(in *bufio.Scanner) {
	acc := NewBankAccount(ask(in, "Account number: "), ask(in, "Holder name: "))
	for {
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back")
		fmt.Print("> ")
		if !in.Scan() {
			return
		}
		switch strings.TrimSpace(in.Text()) {
		case "1":
			if amount, ok := askAmount(in); ok {
				if err := acc.Deposit(amount); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Deposited.")
				}
			}
		case "2":
			if amount, ok := askAmount(in); ok {
				if err := acc.Withdraw(amount); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Withdrawn.")
				}
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for i, t := range acc.Transactions {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown choice.")
		}
	}
}
