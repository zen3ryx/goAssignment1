package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	b.Balance += amount
	b.transactions = append(b.transactions, Transaction{Type: "deposit", Amount: amount})
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdraw amount must be greater than 0")
	}
	if amount > b.Balance {
		return fmt.Errorf("insufficient funds: balance %.2f, requested %.2f", b.Balance, amount)
	}
	b.Balance -= amount
	b.transactions = append(b.transactions, Transaction{Type: "withdraw", Amount: amount})
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) History() []Transaction {
	return b.transactions
}

func RunMenu() {
	acc := NewBankAccount("KZ001", "Zhursin")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\nBank")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. History  0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			amount, ok := readAmount(scanner)
			if !ok {
				continue
			}
			if err := acc.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit done.")
			}

		case "2":
			amount, ok := readAmount(scanner)
			if !ok {
				continue
			}
			if err := acc.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdraw done.")
			}

		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())

		case "4":
			history := acc.History()
			if len(history) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for i, t := range history {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option.")
		}
	}
}

func readAmount(scanner *bufio.Scanner) (float64, bool) {
	fmt.Print("Amount: ")
	scanner.Scan()
	amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil {
		fmt.Println("Error: please enter a number")
		return 0, false
	}
	return amount, true
}
