package bank

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// BankAccount represents a single bank account with a transaction history.
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

// Deposit adds a positive amount to the account balance and records the transaction.
func (b *BankAccount) Deposit(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("deposit amount must be a finite number")
	}
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	if math.IsInf(b.Balance+amount, 0) {
		return fmt.Errorf("deposit would overflow the balance")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposit: +%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

// Withdraw subtracts a valid amount from the account balance and records the transaction.
func (b *BankAccount) Withdraw(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("withdrawal amount must be a finite number")
	}
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > b.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f, requested %.2f", b.Balance, amount)
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Withdraw: -%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

// GetBalance returns the current account balance.
func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

// RunMenu runs the interactive console menu for the Bank Account exercise.
func RunMenu(scanner *bufio.Scanner) {
	account := &BankAccount{
		AccountNumber: "KZ123456789",
		HolderName:    "Student",
		Balance:       0,
	}

	for {
		fmt.Println("\n=== Bank Account ===")
		fmt.Printf("Account: %s (%s)\n", account.AccountNumber, account.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Amount to deposit: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Deposited %.2f. New balance: %.2f\n", amount, account.GetBalance())
			}

		case "2":
			fmt.Print("Amount to withdraw: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Withdrew %.2f. New balance: %.2f\n", amount, account.GetBalance())
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())

		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			} else {
				fmt.Println("Transaction history:")
				for i, tx := range account.Transactions {
					fmt.Printf("%d. %s\n", i+1, tx)
				}
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}
