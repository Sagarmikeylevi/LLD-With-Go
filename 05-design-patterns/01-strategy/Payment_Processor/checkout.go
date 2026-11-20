package paymentprocessor

type Checkout struct {
	strategy PaymentStrategy
}

func NewCheckout(strategy PaymentStrategy) Checkout {
	return Checkout{strategy: strategy}
}

func (c Checkout) ProcessPayment(amount float64) error {
	return c.strategy.Pay(amount)
}
