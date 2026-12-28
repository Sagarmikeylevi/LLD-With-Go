package library

import (
	"errors"
	"fmt"
	"strings"
)

type Member struct {
	id            string
	name          string
	borrowedBooks []*Book
}

func NewMember(name string) (*Member, error) {
	if len(strings.TrimSpace(name)) == 0 {
		return nil, errors.New("invalid name")
	}

	return &Member{
		id:            generateID(),
		name:          name,
		borrowedBooks: []*Book{},
	}, nil
}

func (m *Member) BorrowedCount() int {
	return len(m.borrowedBooks)
}

func (m *Member) GetID() string {
	return m.id
}

func (m *Member) addBook(book *Book) {
	m.borrowedBooks = append(m.borrowedBooks, book)
}

func (m *Member) removeBook(bookID string) error {
	for i, b := range m.borrowedBooks {
		if b.id == bookID {
			m.borrowedBooks = append(m.borrowedBooks[:i], m.borrowedBooks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("book %s not found", bookID)
}
