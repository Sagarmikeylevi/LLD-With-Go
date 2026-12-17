package store

type Store interface {
	Put(key, value string) error
	Get(key string) (string, error)
}
