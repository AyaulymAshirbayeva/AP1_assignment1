package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// b1
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func NewBankAccount(number string, name string, balance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    name,
		Balance:       balance,
		Transactions:  []string{},
	}
}

// b2
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(
		a.Transactions,
		fmt.Sprintf("Deposit: +%.2f", amount),
	)
	return nil
}

// b3
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}

	if amount > a.Balance {
		return fmt.Errorf("insufficient funds")
	}
	a.Balance -= amount
	a.Transactions = append(
		a.Transactions,
		fmt.Sprintf("Withdrawal: -%.2f", amount),
	)

	return nil
}

// b4
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

// b5
func (a *BankAccount) ShowTransactions() {
	fmt.Println("=== Transaction History ===")

	if len(a.Transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}

	for i, transaction := range a.Transactions {
		fmt.Printf("%d. %s\n", i+1, transaction)
	}
}

// b6
func RunMenu(scanner *bufio.Scanner) {
	account := NewBankAccount("123456789", "Ayaulym", 10000)

	for {
		fmt.Println("\n=== Bank Account Menu ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter deposit amount: ")

			if !scanner.Scan() {
				return
			}

			amount, err := strconv.ParseFloat(
				strings.TrimSpace(scanner.Text()), 64,
			)

			if err != nil {
				fmt.Println("Error: enter a valid number.")
				continue
			}

			err = account.Deposit(amount)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful!")
			}

		case "2":
			fmt.Print("Enter withdrawal amount: ")

			if !scanner.Scan() {
				return
			}

			amount, err := strconv.ParseFloat(
				strings.TrimSpace(scanner.Text()), 64,
			)

			if err != nil {
				fmt.Println("Error: enter a valid number.")
				continue
			}

			err = account.Withdraw(amount)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful!")
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())

		case "4":
			account.ShowTransactions()

		case "0":
			fmt.Println("Returning to Main Menu...")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}
