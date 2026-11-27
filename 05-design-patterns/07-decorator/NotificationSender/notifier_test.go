package notificationsender

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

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

// failingNotifier fails for the first failTimes calls, then succeeds.
type failingNotifier struct {
	failTimes int
	calls     int
}

func (f *failingNotifier) Send(to, message string) error {
	f.calls++
	if f.calls <= f.failTimes {
		return errors.New("send failed")
	}
	return nil
}

// --- LoggingNotifier ---

func TestLoggingNotifier_LogsBeforeSend(t *testing.T) {
	email := NewEmailNotifier()
	logger := NewLoggingNotifier(email)

	output := captureOutput(func() {
		logger.Send("user@example.com", "Hello!")
	})

	if !strings.Contains(output, "Sending to user@example.com") {
		t.Errorf("expected log line before send, got: %q", output)
	}
}

func TestLoggingNotifier_LogsOnError(t *testing.T) {
	inner := &failingNotifier{failTimes: 1}
	logger := NewLoggingNotifier(inner)

	output := captureOutput(func() {
		logger.Send("user@example.com", "Hello!")
	})

	if !strings.Contains(output, "Send failed") {
		t.Errorf("expected 'Send failed' log on error, got: %q", output)
	}
}

func TestLoggingNotifier_ReturnsNilOnSuccess(t *testing.T) {
	logger := NewLoggingNotifier(NewEmailNotifier())

	err := logger.Send("user@example.com", "Hello!")

	if err != nil {
		t.Errorf("expected nil error, got: %v", err)
	}
}

func TestLoggingNotifier_ReturnsErrorOnFailure(t *testing.T) {
	logger := NewLoggingNotifier(&failingNotifier{failTimes: 1})

	err := logger.Send("user@example.com", "Hello!")

	if err == nil {
		t.Error("expected error to be returned, got nil")
	}
}

// --- RetryNotifier ---

func TestRetryNotifier_ReturnsNilOnFirstSuccess(t *testing.T) {
	inner := &failingNotifier{failTimes: 0}
	retry := NewRetryNotifier(inner, 3)

	err := retry.Send("user@example.com", "Hello!")

	if err != nil {
		t.Errorf("expected nil, got: %v", err)
	}
	if inner.calls != 1 {
		t.Errorf("expected inner called 1 time, got %d", inner.calls)
	}
}

func TestRetryNotifier_RetriesOnFailureThenSucceeds(t *testing.T) {
	inner := &failingNotifier{failTimes: 2}
	retry := NewRetryNotifier(inner, 3)

	err := retry.Send("user@example.com", "Hello!")

	if err != nil {
		t.Errorf("expected nil after retry succeeds, got: %v", err)
	}
	if inner.calls != 3 {
		t.Errorf("expected inner called 3 times, got %d", inner.calls)
	}
}

func TestRetryNotifier_ReturnsErrorAfterMaxAttempts(t *testing.T) {
	inner := &failingNotifier{failTimes: 5}
	retry := NewRetryNotifier(inner, 3)

	err := retry.Send("user@example.com", "Hello!")

	if err == nil {
		t.Error("expected error after max attempts, got nil")
	}
	if inner.calls != 3 {
		t.Errorf("expected inner called 3 times, got %d", inner.calls)
	}
}

// --- RateLimitedNotifier ---

func TestRateLimitedNotifier_AllowsSendsUnderLimit(t *testing.T) {
	email := NewEmailNotifier()
	rateLimit := NewRateLimitedNotifier(email, 3)

	for i := 0; i < 3; i++ {
		err := rateLimit.Send("user@example.com", "Hello!")
		if err != nil {
			t.Errorf("send %d: expected nil, got: %v", i+1, err)
		}
	}
}

func TestRateLimitedNotifier_BlocksSendsAtLimit(t *testing.T) {
	rateLimit := NewRateLimitedNotifier(NewEmailNotifier(), 2)

	rateLimit.Send("user@example.com", "Hello!")
	rateLimit.Send("user@example.com", "Hello!")
	err := rateLimit.Send("user@example.com", "Hello!")

	if err == nil {
		t.Error("expected rate limit error on third send, got nil")
	}
	if !strings.Contains(err.Error(), "rate limit exceeded") {
		t.Errorf("expected 'rate limit exceeded' error, got: %v", err)
	}
}

func TestRateLimitedNotifier_DelegatesWhenUnderLimit(t *testing.T) {
	email := NewEmailNotifier()
	rateLimit := NewRateLimitedNotifier(email, 3)

	rateLimit.Send("user@example.com", "Hello!")
	rateLimit.Send("user@example.com", "World!")

	if len(email.sent) != 2 {
		t.Errorf("expected 2 emails sent, got %d", len(email.sent))
	}
}

// --- Full stacked chain ---

func TestFullChain_StackedDecorators(t *testing.T) {
	email := NewEmailNotifier()

	// stack: RateLimit → Retry → Logging → Email
	var notifier Notifier
	notifier = email
	notifier = NewLoggingNotifier(notifier)
	notifier = NewRetryNotifier(notifier, 3)
	notifier = NewRateLimitedNotifier(notifier, 2)

	var output string

	output = captureOutput(func() {
		err := notifier.Send("a@example.com", "first")
		if err != nil {
			t.Errorf("first send: expected nil, got: %v", err)
		}
	})
	if !strings.Contains(output, "Sending to a@example.com") {
		t.Errorf("expected log output on first send, got: %q", output)
	}

	notifier.Send("b@example.com", "second")

	err := notifier.Send("c@example.com", "third")
	if err == nil {
		t.Error("expected rate limit error on third send, got nil")
	}

	if len(email.sent) != 2 {
		t.Errorf("expected 2 emails delivered, got %d", len(email.sent))
	}
}
