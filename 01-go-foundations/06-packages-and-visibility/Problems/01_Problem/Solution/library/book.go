package library

import (
	"errors"
	"strings"
)

type Book struct {
	id         string
	title      string
	author     string
	isBorrowed bool
}

func NewBook(title, author string) (*Book, error) {
	if len(strings.TrimSpace(title)) == 0 || len(strings.TrimSpace(author)) == 0 {
		return nil, errors.New("invalid title/author name")
	}

	return &Book{
		id:         generateID(),
		title:      title,
		author:     author,
		isBorrowed: false,
	}, nil
}

func (b *Book) GetID() string {
	return b.id
}

func (b *Book) markBorrowed() {
	b.isBorrowed = true
}

func (b *Book) markReturned() {
	b.isBorrowed = false
}
