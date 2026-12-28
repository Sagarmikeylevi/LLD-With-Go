package repositories

import "github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/entity"

type bookRepository struct {
	books map[string]*entity.Book
}

func NewBookRepository() *bookRepository {
	return &bookRepository{
		books: make(map[string]*entity.Book),
	}
}

func (r *bookRepository) Add(book *entity.Book) *entity.Book {
	r.books[book.ID] = book
	return r.books[book.ID]
}

func (r *bookRepository) GetByTitleAndAuthor(libraryID, title, author string) (*entity.Book, bool) {
	for _, book := range r.books {
		if book.LibraryID == libraryID && book.Title == title && book.Author == author {
			return book, true
		}
	}

	return nil, false
}

func (r *bookRepository) GetByID(id string) (*entity.Book, bool) {
	book, exists := r.books[id]
	return book, exists
}

func (r *bookRepository) IncrementBorrowCount(bookID string) {
	r.books[bookID].BorrowedCount++
}

func (r *bookRepository) DecrementBorrowCount(bookID string) {
	r.books[bookID].BorrowedCount--
}
