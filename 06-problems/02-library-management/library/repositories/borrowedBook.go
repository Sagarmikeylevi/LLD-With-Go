package repositories

import (
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/entity"
)

type borrowedBookRepository struct {
	borrowedBooks map[string]*entity.BorrowedBook
}

func NewBorrowedBookRepository() *borrowedBookRepository {
	return &borrowedBookRepository{
		borrowedBooks: make(map[string]*entity.BorrowedBook),
	}
}

func (r *borrowedBookRepository) GetActiveBorrowCount(memberID string) int {
	count := 0
	for _, bb := range r.borrowedBooks {
		if bb.MemberID == memberID && bb.ActualReturnAt == nil {
			count++
		}
	}
	return count
}

func (r *borrowedBookRepository) Add(borrowedBook *entity.BorrowedBook) *entity.BorrowedBook {
	r.borrowedBooks[borrowedBook.ID] = borrowedBook
	return r.borrowedBooks[borrowedBook.ID]
}

func (r *borrowedBookRepository) GetActiveBorrow(memberID, bookID string) (*entity.BorrowedBook, bool) {
	for _, borrowedBook := range r.borrowedBooks {
		if borrowedBook.MemberID == memberID && borrowedBook.BookID == bookID && borrowedBook.ActualReturnAt == nil {
			return borrowedBook, true
		}
	}
	return nil, false
}

func (r *borrowedBookRepository) SetActualReturnAt(borrowedBookID string, returnTime time.Time) {
	r.borrowedBooks[borrowedBookID].ActualReturnAt = &returnTime
}

func (r *borrowedBookRepository) SetExpectedReturnAt(borrowedBookID string, expectedReturnAt time.Time) {
	r.borrowedBooks[borrowedBookID].ExpectedReturnAt = expectedReturnAt
}
