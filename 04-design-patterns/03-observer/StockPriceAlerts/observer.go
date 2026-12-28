package stockpricealerts

import "fmt"

type AlertObserver struct {
	threshold float64
}

func NewAlertObserver(threshold float64) *AlertObserver {
	return &AlertObserver{
		threshold: threshold,
	}
}

func (o *AlertObserver) OnPriceChange(ticker string, newPrice float64) {
	if newPrice > o.threshold {
		fmt.Printf("ALERT: <%s> crossed <%.2f> at <%.2f>\n", ticker, o.threshold, newPrice)
	}
}

type LogObserver struct{}

func NewLogObserver() *LogObserver {
	return &LogObserver{}
}

func (o *LogObserver) OnPriceChange(ticker string, newPrice float64) {
	fmt.Printf("LOG: <%s> = <%.2f>\n", ticker, newPrice)
}
