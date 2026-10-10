package bank

import "fmt"

type BankAccount struct {
	ID      string
	Owner   string
	balance float64
}

func NewBankAccount(id, owner string, initialBalance float64) (*BankAccount, error) {
	if initialBalance < 0 {
		return nil, ErrInvalidAmount
	}

	return &BankAccount{
		ID:      id,
		Owner:   owner,
		balance: initialBalance,
	}, nil
}

type Bank struct {
	bankAccount map[string]*BankAccount
}

func NewBank() *Bank {
	return &Bank{
		bankAccount: make(map[string]*BankAccount),
	}
}

func (b *Bank) AddAccount(id, owner string, balance float64) error {
	ba, err := NewBankAccount(id, owner, balance)
	if err != nil {
		return err
	}

	b.bankAccount[id] = ba
	return nil
}

func (b *Bank) Exists(id string) bool {
	if _, ok := b.bankAccount[id]; ok {
		return true
	}

	return false
}

func (b *Bank) Withdraw(id string, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	exists := b.Exists(id)
	if !exists {
		return ErrAccountNotFound
	}

	ba := b.bankAccount[id]

	if ba.balance < amount {

		return &InsufficientFundsError{
			AccountID: ba.ID,
			Requested: amount,
			Available: ba.balance,
		}
	}

	b.bankAccount[id].balance -= amount
	return nil
}

func (b *Bank) Deposit(id string, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	exists := b.Exists(id)
	if !exists {
		return ErrAccountNotFound
	}

	b.bankAccount[id].balance += amount
	return nil
}

func (b *Bank) Display(id string) (string, error) {
	exists := b.Exists(id)
	if !exists {
		return "", ErrAccountNotFound
	}

	ba := b.bankAccount[id]

	return fmt.Sprintf("Account ID: %s | Owner: %s | Balance: %.2f", ba.ID, ba.Owner, ba.balance), nil
}
