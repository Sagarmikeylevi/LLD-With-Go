package repositories

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/02-library-management/library/entity"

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

func (r *borrowedBookRepository) HasActiveBorrow(memberID, bookID string) bool {
	for _, borrowedBook := range r.borrowedBooks {
		if borrowedBook.MemberID == memberID && borrowedBook.BookID == bookID && borrowedBook.ActualReturnAt == nil {
			return true
		}
	}
	return false
}
