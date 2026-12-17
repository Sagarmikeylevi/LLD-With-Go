package main

import (
	"fmt"

	paymentprocessingsystem "github.com/Sagarmikeylevi/LLD-With-Go/03-solid/05-dependency-inversion/Problems/01_Problem/Solution/paymentProcessingSystem"
)

func main() {
	payment := paymentprocessingsystem.NewPayment(
		paymentprocessingsystem.NewPaymentGateway(),
		paymentprocessingsystem.NewEmailReceiptSender(),
	)

	if err := payment.Checkout(1000, "Y", "sagar@gmail.com"); err != nil {
		fmt.Println(err)
	}
}
