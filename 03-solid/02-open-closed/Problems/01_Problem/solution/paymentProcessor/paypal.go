package paymentprocessor

import "fmt"

type Paypal struct {
	Email string
}

func NewPaypal(email string) *Paypal {
	return &Paypal{
		Email: email,
	}
}

func (p *Paypal) Pay(amount float64) error {
	fmt.Printf("Processing PayPal payment of $%.2f to %s\n", amount, p.Email)
	return nil
}

func (p *Paypal) Name() string { return "PayPal" }
