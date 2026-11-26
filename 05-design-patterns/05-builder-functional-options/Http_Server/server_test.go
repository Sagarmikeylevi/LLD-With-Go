package httpserver

import (
	"testing"
	"time"
)

func TestDefaultValues(t *testing.T) {
	s, err := NewServer("localhost")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.Port() != 8000 {
		t.Errorf("expected default port 8000, got %d", s.Port())
	}
	if s.Timeout() != 15*time.Second {
		t.Errorf("expected default timeout 15s, got %v", s.Timeout())
	}
	if s.MaxConns() != 10 {
		t.Errorf("expected default maxConns 10, got %d", s.MaxConns())
	}
	if s.IsReadOnly() != false {
		t.Errorf("expected default readOnly false, got %v", s.IsReadOnly())
	}
}

func TestWithPort(t *testing.T) {
	s, err := NewServer("localhost", WithPort(9090))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.Port() != 9090 {
		t.Errorf("expected port 9090, got %d", s.Port())
	}
	// other fields must remain at defaults
	if s.Timeout() != 15*time.Second {
		t.Errorf("expected timeout unchanged at 15s, got %v", s.Timeout())
	}
	if s.MaxConns() != 10 {
		t.Errorf("expected maxConns unchanged at 10, got %d", s.MaxConns())
	}
}

func TestWithTimeout(t *testing.T) {
	s, err := NewServer("localhost", WithTimeout(60*time.Second))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.Timeout() != 60*time.Second {
		t.Errorf("expected timeout 60s, got %v", s.Timeout())
	}
	// other fields must remain at defaults
	if s.Port() != 8000 {
		t.Errorf("expected port unchanged at 8000, got %d", s.Port())
	}
}

func TestWithMaxConns(t *testing.T) {
	s, err := NewServer("localhost", WithMaxConns(500))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.MaxConns() != 500 {
		t.Errorf("expected maxConns 500, got %d", s.MaxConns())
	}
	// other fields must remain at defaults
	if s.Port() != 8000 {
		t.Errorf("expected port unchanged at 8000, got %d", s.Port())
	}
}

func TestWithReadOnly(t *testing.T) {
	s, err := NewServer("localhost", WithReadOnly())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.IsReadOnly() != true {
		t.Errorf("expected readOnly true, got %v", s.IsReadOnly())
	}
}

func TestMultipleOptions(t *testing.T) {
	s, err := NewServer("localhost",
		WithPort(4000),
		WithTimeout(45*time.Second),
		WithMaxConns(200),
		WithReadOnly(),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.Port() != 4000 {
		t.Errorf("expected port 4000, got %d", s.Port())
	}
	if s.Timeout() != 45*time.Second {
		t.Errorf("expected timeout 45s, got %v", s.Timeout())
	}
	if s.MaxConns() != 200 {
		t.Errorf("expected maxConns 200, got %d", s.MaxConns())
	}
	if s.IsReadOnly() != true {
		t.Errorf("expected readOnly true, got %v", s.IsReadOnly())
	}
}

func TestInvalidPort(t *testing.T) {
	_, err := NewServer("localhost", WithPort(0))
	if err == nil {
		t.Error("expected error for port 0, got nil")
	}

	_, err = NewServer("localhost", WithPort(-1))
	if err == nil {
		t.Error("expected error for port -1, got nil")
	}

	_, err = NewServer("localhost", WithPort(70000))
	if err == nil {
		t.Error("expected error for port 70000, got nil")
	}
}

func TestInvalidTimeout(t *testing.T) {
	_, err := NewServer("localhost", WithTimeout(0))
	if err == nil {
		t.Error("expected error for timeout 0, got nil")
	}

	_, err = NewServer("localhost", WithTimeout(-5*time.Second))
	if err == nil {
		t.Error("expected error for negative timeout, got nil")
	}
}

func TestInvalidMaxConns(t *testing.T) {
	_, err := NewServer("localhost", WithMaxConns(0))
	if err == nil {
		t.Error("expected error for maxConns 0, got nil")
	}

	_, err = NewServer("localhost", WithMaxConns(-10))
	if err == nil {
		t.Error("expected error for negative maxConns, got nil")
	}
}
