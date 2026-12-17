package paymentprocessingsystem

type PaymentGateway interface {
	Charge(amount float64, token string) (TransactionID, error)
}

type ReceiptSender interface {
	SendReceipt(email string, txId TransactionID) error
}

type Payment struct {
	paymentGateway PaymentGateway
	receiptSender  ReceiptSender
}

func NewPayment(paymentGateway PaymentGateway, receiptSender ReceiptSender) *Payment {
	return &Payment{
		paymentGateway: paymentGateway,
		receiptSender:  receiptSender,
	}
}

func (p *Payment) Checkout(amount float64, token string, email string) error {
	txId, err := p.paymentGateway.Charge(amount, token)

	if err != nil {
		return err
	}

	return p.receiptSender.SendReceipt(email, txId)
}
