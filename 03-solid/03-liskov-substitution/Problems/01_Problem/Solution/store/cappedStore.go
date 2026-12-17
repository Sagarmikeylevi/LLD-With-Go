package store

import "errors"

// CappedStore is an LSP VIOLATION.
//
// It implements the Store interface but silently drops entries once it exceeds
// its capacity. Put returns nil (success) even when nothing was stored.
//
// This breaks contract rule 1: "Put stores the value; a subsequent Get with
// the same key returns it." A caller that trusts Put's nil return and then
// calls Get will get "key not found" — the contract was silently broken.
//
// CappedStore is not a valid substitute for Store.
type CappedStore struct {
	data     map[string]string
	capacity int
}

func NewCappedStore(capacity int) *CappedStore {
	return &CappedStore{
		data:     make(map[string]string),
		capacity: capacity,
	}
}

func (cs *CappedStore) Put(key, value string) error {
	if len(cs.data) >= cs.capacity {
		return nil // silent drop — lies to the caller
	}
	cs.data[key] = value
	return nil
}

func (cs *CappedStore) Get(key string) (string, error) {
	val, ok := cs.data[key]
	if !ok {
		return "", errors.New("key not found")
	}
	return val, nil
}
