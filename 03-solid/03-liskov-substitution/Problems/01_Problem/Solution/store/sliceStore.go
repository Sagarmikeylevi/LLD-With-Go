package store

import "errors"

type KV struct {
	Key   string
	Value string
}

type SliceStore struct {
	data []*KV
}

func NewSliceStore() *SliceStore {
	return &SliceStore{
		data: []*KV{},
	}
}

func (ss *SliceStore) Put(key, value string) error {
	for _, kv := range ss.data {
		if kv.Key == key {
			kv.Value = value
			return nil
		}
	}

	newElem := &KV{
		Key:   key,
		Value: value,
	}
	ss.data = append(ss.data, newElem)
	return nil
}

func (ss *SliceStore) Get(key string) (string, error) {
	for _, kv := range ss.data {
		if kv.Key == key {
			return kv.Value, nil
		}
	}

	return "", errors.New("key not found")
}
