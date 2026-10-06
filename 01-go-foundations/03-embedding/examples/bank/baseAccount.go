package bank

import "fmt"

type BaseAccount struct {
	ID         string
	HolderName string
	balance    float64
}

func NewBankAccount(id, holderName string, initialBalance float64) (*BaseAccount, error) {
	if initialBalance < 0 {
		return nil, fmt.Errorf("initial balance can not be less than zero")
	}

	return &BaseAccount{
		ID:         id,
		HolderName: holderName,
		balance:    initialBalance,
	}, nil
}

func (ba *BaseAccount) Deposit(amount float64) error {
	if amount < 0 {
		return fmt.Errorf("amount can not be less than zero")
	}

	ba.balance += amount
	return nil
}

func (ba *BaseAccount) Withdraw(amount float64) error {
	if amount < 0 {
		return fmt.Errorf("amount can not be less than zero")
	}

	if ba.balance < amount {
		return fmt.Errorf("insufficient balance")
	}

	ba.balance -= amount
	return nil
}

func (ba *BaseAccount) GetBalance() float64 {
	return ba.balance
}
