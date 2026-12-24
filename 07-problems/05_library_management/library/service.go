package library

import (
	"errors"
	"strings"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/entity"
	"github.com/google/uuid"
)

type LibraryRepository interface {
	Add(library *entity.Library) *entity.Library
	GetByID(id string) (*entity.Library, bool)
}

type BookRepository interface {
	Add(book *entity.Book) *entity.Book
}

type Service struct {
	libraryRepo LibraryRepository
	bookRepo    BookRepository
}

func NewService(libraryRepo LibraryRepository, bookRepo BookRepository) *Service {
	return &Service{
		libraryRepo: libraryRepo,
		bookRepo:    bookRepo,
	}
}

func (s *Service) CreateLibrary(fineRatePerDay float64) (*entity.Library, error) {
	if fineRatePerDay <= 0 {
		return nil, errors.New("fine rate per day must be greater than zero")
	}

	library := &entity.Library{
		ID:             "l-" + uuid.NewString(),
		FineRatePerDay: fineRatePerDay,
	}

	l := s.libraryRepo.Add(library)

	return l, nil
}

func (s *Service) AddBook(libraryID, title, author string, stock int) (*entity.Book, error) {
	if len(strings.TrimSpace(title)) == 0 || len(strings.TrimSpace(author)) == 0 {
		return nil, errors.New("title and author must not be empty")
	}

	if stock <= 0 {
		return nil, errors.New("stock must be greater than zero")
	}

	library, exists := s.libraryRepo.GetByID(libraryID)
	if !exists {
		return nil, errors.New("library not found")
	}

	book := &entity.Book{
		ID:            "b-" + uuid.NewString(),
		LibraryID:     library.ID,
		Title:         title,
		Author:        author,
		Stock:         stock,
		BorrowedCount: 0,
	}

	return s.bookRepo.Add(book), nil

}
