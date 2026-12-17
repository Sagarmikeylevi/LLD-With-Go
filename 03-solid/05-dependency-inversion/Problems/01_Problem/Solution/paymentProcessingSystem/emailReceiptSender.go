package paymentprocessingsystem

import "fmt"

type EmailReceiptSender struct{}

func NewEmailReceiptSender() *EmailReceiptSender {
	return &EmailReceiptSender{}
}

func (e *EmailReceiptSender) SendReceipt(email string, txId TransactionID) error {
	fmt.Printf("Sending email receipt to %s for transaction %s\n", email, txId)
	return nil
}
