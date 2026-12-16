package paymentprocessor

import "fmt"

type CreditCard struct {
	CardNumber string
	ExpiryDate string
}

func NewCreditCard(cardNumber, expiryDate string) *CreditCard {
	return &CreditCard{
		CardNumber: cardNumber,
		ExpiryDate: expiryDate,
	}
}

func (c *CreditCard) Pay(amount float64) error {
	fmt.Printf("Processing credit card payment of $%.2f on card ending %s\n", amount, c.CardNumber[len(c.CardNumber)-4:])
	return nil
}

func (c *CreditCard) Name() string { return "CreditCard" }
