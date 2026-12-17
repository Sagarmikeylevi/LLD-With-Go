package store

import "testing"

func RunStoreContractTests(t *testing.T, s Store) {
	t.Helper()

	// Test 1: Put then Get returns the saved value
	err := s.Put("name", "alice")
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	val, err := s.Get("name")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "alice" {
		t.Fatalf("expected alice, got %s", val)
	}

	// Test 2: Get on a missing key returns an error
	_, err = s.Get("nonexistent")
	if err == nil {
		t.Fatal("expected error for missing key, got nil")
	}

	// Test 3: Put on an existing key overwrites the value
	err = s.Put("name", "bob")
	if err != nil {
		t.Fatalf("Put (overwrite) failed: %v", err)
	}
	val, err = s.Get("name")
	if err != nil {
		t.Fatalf("Get after overwrite failed: %v", err)
	}
	if val != "bob" {
		t.Fatalf("expected bob after overwrite, got %s", val)
	}
}

func TestMemoryStore(t *testing.T) {
	RunStoreContractTests(t, NewMemoryStore())
}

func TestSliceStore(t *testing.T) {
	RunStoreContractTests(t, NewSliceStore())
}

// TestCappedStore_LSPViolation intentionally fails the contract test.
// CappedStore.Put returns nil even when it silently drops the entry.
// A caller that trusts the nil return and calls Get will get "key not found".
// This proves CappedStore is not a valid substitute for Store — it violates LSP.
func TestCappedStore_LSPViolation(t *testing.T) {
	RunStoreContractTests(t, NewCappedStore(0)) // capacity 0 — every Put is silently dropped
}
