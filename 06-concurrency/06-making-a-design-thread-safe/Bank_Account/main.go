package main

import (
	"errors"
	"fmt"
	"sync"
)

type BankAccount struct {
	mu      sync.Mutex
	balance float64
}

func NewBankAccount() *BankAccount {
	return &BankAccount{}
}

func (b *BankAccount) Deposit(amount float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.balance += amount
}

func (b *BankAccount) Withdraw(amount float64) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if amount > b.balance {
		return errors.New("insufficient funds")
	}
	b.balance -= amount
	return nil
}

func (b *BankAccount) Balance() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.balance
}

func main() {
	account := NewBankAccount()
	var wg sync.WaitGroup

	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			account.Deposit(10.00)
		}()
	}

	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			account.Withdraw(5.00)
		}()
	}

	wg.Wait()
	fmt.Println(account.Balance())
}
