package order

type PriceCalculator struct {
	TaxRate float64
}

func NewPriceCalculator(taxRate float64) *PriceCalculator {
	return &PriceCalculator{
		TaxRate: taxRate,
	}
}

func (p *PriceCalculator) calculateTotalPrice(items []OrderItem) float64 {
	var totalPrice float64
	for _, item := range items {
		totalPrice += (item.Price * float64(item.Quantity))
	}
	return totalPrice
}

func (p *PriceCalculator) ApplyTax(price float64) float64 {
	return price + (price * p.TaxRate)
}
