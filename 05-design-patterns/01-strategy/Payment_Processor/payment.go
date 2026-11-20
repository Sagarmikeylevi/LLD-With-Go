package paymentprocessor

import (
	"errors"
	"fmt"
)

type PaymentStrategy interface {
	Pay(amount float64) error
}

type CreditCardPayment struct {
	cardNumber string
}

func (cc CreditCardPayment) Pay(amount float64) error {
	fmt.Printf("Paid $%.2f via credit card ending with %s", amount, cc.cardNumber[len(cc.cardNumber)-4:])
	return nil
}

type UPIPayment struct {
	upiID string
}

func (up UPIPayment) Pay(amount float64) error {
	fmt.Printf("Paid $%.2f via UPI ending with %s", amount, up.upiID[len(up.upiID)-4:])
	return nil
}

type WalletPayment struct {
	balance float64
}

func (wp *WalletPayment) Pay(amount float64) error {
	if amount > wp.balance {
		return errors.New("insufficient balance")
	}

	wp.balance -= amount
	return nil
}
