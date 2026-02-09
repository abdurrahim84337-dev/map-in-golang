package main

import "fmt"

// Transaction struct
type Transaction struct {
	Type   string
	Amount float64
}

// Account struct
type Account struct {
	AccountNumber string
	Balance       float64
	Transactions  []Transaction
}

// Method: Deposit money
func (a *Account) Deposit(amount float64) {
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{"Deposit", amount})
}

// Method: Withdraw money
func (a *Account) Withdraw(amount float64) {
	if amount > a.Balance {
		fmt.Println("Insufficient balance!")
		return
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{"Withdraw", amount})
}

// Customer struct
type Customer struct {
	Name    string
	Age     int
	Account Account
}

func main() {

	customer := Customer{
		Name: "Rahim",
		Age:  25,
		Account: Account{
			AccountNumber: "PK1001",
			Balance:       1000,
		},
	}

	// Perform operations
	customer.Account.Deposit(500)
	customer.Account.Withdraw(300)
	customer.Account.Withdraw(1500) // should fail

	// Print details
	fmt.Println("Customer:", customer.Name)
	fmt.Println("Account Number:", customer.Account.AccountNumber)
	fmt.Println("Balance:", customer.Account.Balance)

	fmt.Println("Transactions:")
	for _, t := range customer.Account.Transactions {
		fmt.Println(t.Type, "-", t.Amount)
	}
}
