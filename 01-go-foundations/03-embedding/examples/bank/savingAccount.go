package bank

import "fmt"

type SavingAccount struct {
	*BaseAccount
	interestRate float64
}

func NewSavingAccount(id, holderName string, initialBalance, interestRate float64) (*SavingAccount, error) {
	ba, err := NewBankAccount(id, holderName, initialBalance)
	if err != nil {
		return nil, err
	}

	if interestRate < 0 {
		return nil, fmt.Errorf("interest rate can not be less than zero")
	}

	return &SavingAccount{
		BaseAccount:  ba,
		interestRate: interestRate,
	}, nil
}

func (sa *SavingAccount) CalculateInterest() float64 {
	return sa.balance * (sa.interestRate / 100)
}

func (sa *SavingAccount) ApplyInterest() {
	sa.balance += sa.CalculateInterest()
}
