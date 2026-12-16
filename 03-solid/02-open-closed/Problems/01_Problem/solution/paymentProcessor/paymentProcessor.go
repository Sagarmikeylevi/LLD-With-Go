package paymentprocessor

import "fmt"

type PaymentMethod interface {
	Pay(amount float64) error
	Name() string
}

type PaymentProcessor struct {
	method PaymentMethod
}

func NewPaymentProcessor(method PaymentMethod) *PaymentProcessor {
	return &PaymentProcessor{
		method: method,
	}
}

func (p *PaymentProcessor) Process(amount float64) error {
	fmt.Println(p.method.Name() + ":")
	return p.method.Pay(amount)
}
