package library

import (
	"errors"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/entity"
	"github.com/google/uuid"
)

type LibraryRepository interface {
	Add(library *entity.Library) *entity.Library
}

type Service struct {
	libraryRepo LibraryRepository
}

func NewService(libraryRepo LibraryRepository) *Service {
	return &Service{
		libraryRepo: libraryRepo,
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
