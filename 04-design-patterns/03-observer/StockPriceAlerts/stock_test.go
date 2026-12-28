package stockpricealerts

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// spy implements StockObserver and records every call it receives.
type spy struct {
	calls []struct {
		ticker   string
		newPrice float64
	}
}

func (s *spy) OnPriceChange(ticker string, newPrice float64) {
	s.calls = append(s.calls, struct {
		ticker   string
		newPrice float64
	}{ticker, newPrice})
}

func (s *spy) callCount() int { return len(s.calls) }

// captureOutput redirects stdout during f() and returns what was printed.
func captureOutput(f func()) string {
	r, w, _ := os.Pipe()
	old := os.Stdout
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

// --- StockTicker core behaviour ---

func TestSetPrice_NotifiesAllSubscribers(t *testing.T) {
	ticker := NewStockTicker("AAPL")
	a, b := &spy{}, &spy{}
	ticker.Subscribe(a)
	ticker.Subscribe(b)

	ticker.SetPrice(150.0)

	if a.callCount() != 1 {
		t.Errorf("expected observer a to be called 1 time, got %d", a.callCount())
	}
	if b.callCount() != 1 {
		t.Errorf("expected observer b to be called 1 time, got %d", b.callCount())
	}
}

func TestSetPrice_PassesCorrectValues(t *testing.T) {
	ticker := NewStockTicker("GOOG")
	s := &spy{}
	ticker.Subscribe(s)

	ticker.SetPrice(200.0)

	if s.calls[0].ticker != "GOOG" {
		t.Errorf("expected ticker GOOG, got %s", s.calls[0].ticker)
	}
	if s.calls[0].newPrice != 200.0 {
		t.Errorf("expected price 200.0, got %.2f", s.calls[0].newPrice)
	}
}

func TestLogObserver_CalledOnEverySetPrice(t *testing.T) {
	ticker := NewStockTicker("AAPL")
	s := &spy{}
	ticker.Subscribe(s)

	ticker.SetPrice(100.0)
	ticker.SetPrice(110.0)
	ticker.SetPrice(120.0)

	if s.callCount() != 3 {
		t.Errorf("expected 3 calls, got %d", s.callCount())
	}
}

func TestUnsubscribe_StopsNotifications(t *testing.T) {
	ticker := NewStockTicker("TSLA")
	s := &spy{}
	ticker.Subscribe(s)

	ticker.SetPrice(300.0)
	ticker.Unsubscribe(s)
	ticker.SetPrice(350.0)

	if s.callCount() != 1 {
		t.Errorf("expected 1 call before unsubscribe, got %d after unsubscribe", s.callCount())
	}
}

func TestUnsubscribe_OtherObserversStillNotified(t *testing.T) {
	ticker := NewStockTicker("TSLA")
	a, b := &spy{}, &spy{}
	ticker.Subscribe(a)
	ticker.Subscribe(b)

	ticker.Unsubscribe(a)
	ticker.SetPrice(400.0)

	if a.callCount() != 0 {
		t.Errorf("unsubscribed observer should not be called")
	}
	if b.callCount() != 1 {
		t.Errorf("remaining observer should still be called")
	}
}

// --- AlertObserver behaviour ---

func TestAlertObserver_FiresWhenPriceCrossesThreshold(t *testing.T) {
	ticker := NewStockTicker("AAPL")
	ticker.Subscribe(NewAlertObserver(150.0))

	output := captureOutput(func() {
		ticker.SetPrice(160.0)
	})

	if !strings.Contains(output, "ALERT") {
		t.Errorf("expected ALERT output when price exceeds threshold, got: %q", output)
	}
}

func TestAlertObserver_SilentWhenPriceBelowThreshold(t *testing.T) {
	ticker := NewStockTicker("AAPL")
	ticker.Subscribe(NewAlertObserver(150.0))

	output := captureOutput(func() {
		ticker.SetPrice(140.0)
	})

	if strings.Contains(output, "ALERT") {
		t.Errorf("expected no ALERT output when price is below threshold, got: %q", output)
	}
}

func TestAlertObserver_SilentWhenPriceEqualsThreshold(t *testing.T) {
	ticker := NewStockTicker("AAPL")
	ticker.Subscribe(NewAlertObserver(150.0))

	output := captureOutput(func() {
		ticker.SetPrice(150.0)
	})

	if strings.Contains(output, "ALERT") {
		t.Errorf("expected no ALERT at exactly threshold, got: %q", output)
	}
}

// --- LogObserver behaviour ---

func TestLogObserver_PrintsEveryPriceChange(t *testing.T) {
	ticker := NewStockTicker("MSFT")
	ticker.Subscribe(NewLogObserver())

	output := captureOutput(func() {
		ticker.SetPrice(300.0)
		ticker.SetPrice(310.0)
	})

	if strings.Count(output, "LOG") != 2 {
		t.Errorf("expected 2 LOG lines, got output: %q", output)
	}
}
