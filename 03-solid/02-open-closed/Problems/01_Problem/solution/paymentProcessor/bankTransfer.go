package paymentprocessor

import "fmt"

type BankTransfer struct {
	AccountNumber string
	BankCode      string
}

func NewBankTransfer(accountNumber, bankCode string) *BankTransfer {
	return &BankTransfer{
		AccountNumber: accountNumber,
		BankCode:      bankCode,
	}
}

func (b *BankTransfer) Pay(amount float64) error {
	fmt.Printf("Processing bank transfer of $%.2f to account %s at %s\n", amount, b.AccountNumber, b.BankCode)
	return nil
}

func (b *BankTransfer) Name() string { return "BankTransfer" }
