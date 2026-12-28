package library

import (
	"errors"
	"fmt"
)

type BorrowLimitError struct {
	MemberID       string
	CurrentBorrows int
	MaxBorrows     int
}

func (b *BorrowLimitError) Error() string {
	return fmt.Sprintf(
		"member ID %s has reached the maximum borrow limit (current borrows: %d, maximum allowed: %d)",
		b.MemberID,
		b.CurrentBorrows,
		b.MaxBorrows,
	)
}

var (
	ErrBookNotFound    = errors.New("book not found")
	ErrMemberNotFound  = errors.New("member not found")
	ErrAlreadyBorrowed = errors.New("book is already borrowed")
)
