package stockpricealerts

type StockObserver interface {
	OnPriceChange(ticker string, newPrice float64)
}

type StockTicker struct {
	ticker    string
	price     float64
	observers []StockObserver
}

func NewStockTicker(ticker string) *StockTicker {
	return &StockTicker{
		ticker: ticker,
	}
}

func (s *StockTicker) Subscribe(o StockObserver) {
	s.observers = append(s.observers, o)
}

func (s *StockTicker) Unsubscribe(o StockObserver) {
	updated := make([]StockObserver, 0, len(s.observers))
	for _, obs := range s.observers {
		if obs != o {
			updated = append(updated, obs)
		}
	}

	s.observers = updated
}

func (s *StockTicker) notify(ticker string, newPrice float64) {
	for _, obs := range s.observers {
		obs.OnPriceChange(ticker, newPrice)
	}
}

func (s *StockTicker) SetPrice(price float64) {
	s.price = price
	s.notify(s.ticker, s.price)
}
