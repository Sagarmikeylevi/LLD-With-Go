package store

import "errors"

type MemoryStore struct {
	data map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]string),
	}
}

func (ms *MemoryStore) Put(key string, value string) error {
	ms.data[key] = value
	return nil
}

func (ms *MemoryStore) Get(key string) (string, error) {
	value, ok := ms.data[key]
	if !ok {
		return "", errors.New("key not found")
	}
	return value, nil
}
