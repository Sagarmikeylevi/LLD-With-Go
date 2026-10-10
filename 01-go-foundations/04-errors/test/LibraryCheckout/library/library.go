package library

import (
	"errors"
	"fmt"
)

const BORROWLIMIT = 2

type Library struct {
	Books   []Book
	Members []Member
}

func NewLibrary() *Library {
	return &Library{
		Books:   sampleBooks,
		Members: sampleMembers,
	}
}

func (l *Library) Checkout(bookId string, memberId string) (string, error) {
	// check book existance
	book, err := l.getBookById(bookId)
	if err != nil {
		return "", fmt.Errorf("[CHECKOUT ERROR]: %w", err)
	}

	// membership check
	member, err := l.getMemberById(memberId)
	if err != nil {
		if errors.Is(err, ErrMemberNotFound) {
			fmt.Println("Member not found adding as new member")
			// add members
			member = &Member{
				ID:            memberId,
				Name:          fmt.Sprintf("new-member-%s", memberId),
				BorrowedBooks: []Book{},
			}
			l.Members = append(l.Members, *member)
		} else {
			return "", fmt.Errorf("[CHECKOUT ERROR]: %w", err)
		}

	}

	// borrow limit check
	if len(member.BorrowedBooks) >= 2 {
		borrowLimitError := &BorrowLimitError{
			MemberID:       member.ID,
			CurrentBorrows: len(member.BorrowedBooks),
			MaxBorrows:     BORROWLIMIT,
		}
		return "", fmt.Errorf("[CHECKOUT ERROR]: %w", borrowLimitError)
	}

	// already borrowed check
	for _, b := range member.BorrowedBooks {
		if b.ID == bookId {
			return "", fmt.Errorf("[CHECKOUT ERROR]: %w", ErrAlreadyBorrowed)
		}
	}

	return fmt.Sprintf("Total Price: %.2f", book.Price), nil
}

func (l *Library) getBookById(bookId string) (*Book, error) {
	for _, b := range l.Books {
		if b.ID == bookId {
			return &b, nil
		}
	}

	return nil, ErrBookNotFound
}

func (l *Library) getMemberById(memberId string) (*Member, error) {
	for _, m := range l.Members {
		if m.ID == memberId {
			return &m, nil
		}
	}

	return nil, ErrMemberNotFound
}
