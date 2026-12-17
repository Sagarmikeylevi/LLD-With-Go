package paymentprocessingsystem

import (
	"fmt"

	"github.com/google/uuid"
)

type StripeGateway struct{}

func NewPaymentGateway() *StripeGateway {
	return &StripeGateway{}
}

func (p *StripeGateway) Charge(amount float64, token string) (TransactionID, error) {
	fmt.Printf("Charging $%.2f via Stripe with token %s\n", amount, token)
	txID := TransactionID(uuid.NewString())
	return txID, nil
}
