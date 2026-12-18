package bank

import (
	"errors"
	"fmt"
)

// Transaction is one successful deposit or withdrawal.
type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

// Deposit adds money; the amount must be greater than 0.
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "deposit", Amount: amount})
	return nil
}

// Withdraw removes money; the amount must be positive and not above the balance.
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance %.2f, requested %.2f", a.Balance, amount)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "withdraw", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
