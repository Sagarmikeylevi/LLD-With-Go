package repositories

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/entity"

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
