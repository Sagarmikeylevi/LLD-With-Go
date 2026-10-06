package bank

import "fmt"

type CurrentAccount struct {
	*BaseAccount
	overdraftLimit float64
}

func NewCurrentAccount(id, holderName string, initialBalance, overdraftLimit float64) (*CurrentAccount, error) {
	ba, err := NewBankAccount(id, holderName, initialBalance)
	if err != nil {
		return nil, err
	}

	if overdraftLimit < 0 {
		return nil, fmt.Errorf("overdraft limit can not be less than zero")
	}

	return &CurrentAccount{
		BaseAccount:    ba,
		overdraftLimit: overdraftLimit,
	}, nil
}

func (ca *CurrentAccount) Withdraw(amount float64) error {
	if amount < 0 {
		return fmt.Errorf("amount can not be less than zero")
	}

	if ca.balance-amount < -ca.overdraftLimit {
		return fmt.Errorf("overdraft limit exceeded")
	}

	ca.balance -= amount
	return nil
}
