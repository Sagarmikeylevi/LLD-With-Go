package library

import (
	"fmt"

	"github.com/google/uuid"
)

type Library struct {
	books   []*Book
	members []*Member
}

func New() *Library {
	return &Library{
		books:   []*Book{},
		members: []*Member{},
	}
}

func (l *Library) AddBook(book *Book) {
	l.books = append(l.books, book)
}

func (l *Library) RegisterMember(member *Member) {
	l.members = append(l.members, member)
}

func (l *Library) BorrowBook(memberID, bookID string) error {
	var member *Member
	for _, m := range l.members {
		if m.id == memberID {
			member = m
		}
	}

	if member == nil {
		return fmt.Errorf("member does not exists, memberID: %s", memberID)
	}

	var book *Book
	for _, b := range l.books {
		if b.id == bookID {
			book = b
		}
	}

	if book == nil {
		return fmt.Errorf("book does not exists, bookID: %s", bookID)
	}

	if book.isBorrowed {
		return fmt.Errorf("book %s is already borrowed", bookID)
	}

	member.addBook(book)
	book.markBorrowed()
	return nil
}

func (l *Library) ReturnBook(memberID, bookID string) error {
	var member *Member
	for _, m := range l.members {
		if m.id == memberID {
			member = m
		}
	}

	if member == nil {
		return fmt.Errorf("member does not exists, memberID: %s", memberID)
	}

	if err := member.removeBook(bookID); err != nil {
		return err
	}

	var book *Book
	for _, b := range l.books {
		if b.id == bookID {
			book = b
		}
	}

	if book == nil {
		return fmt.Errorf("book does not exists, bookID: %s", bookID)
	}

	book.markReturned()
	return nil
}

func generateID() string {
	return uuid.NewString()
}
