package main

import paymentprocessor "github.com/Sagarmikeylevi/LLD-With-Go/03-solid/02-open-closed/Problems/01_Problem/solution/paymentProcessor"

func main() {
	processors := []*paymentprocessor.PaymentProcessor{
		paymentprocessor.NewPaymentProcessor(paymentprocessor.NewCreditCard("123456789", "09/29")),
		paymentprocessor.NewPaymentProcessor(paymentprocessor.NewPaypal("user@example.com")),
		paymentprocessor.NewPaymentProcessor(paymentprocessor.NewBankTransfer("987654321", "HDFC")),
	}
	for _, pp := range processors {
		pp.Process(200)
	}
}
