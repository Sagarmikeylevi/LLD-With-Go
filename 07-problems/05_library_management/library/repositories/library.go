package repositories

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/entity"

type libraryRepository struct {
	libraries map[string]*entity.Library
}

func NewLibraryRepository() *libraryRepository {
	return &libraryRepository{
		libraries: make(map[string]*entity.Library),
	}
}

func (r *libraryRepository) Add(library *entity.Library) *entity.Library {
	r.libraries[library.ID] = library
	return r.libraries[library.ID]
}

func (r *libraryRepository) GetByID(id string) (*entity.Library, bool) {
	library, exists := r.libraries[id]
	return library, exists
}
