package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/repositories"
)

func main() {
	s := library.NewService(
		repositories.NewLibraryRepository(),
	)

	l, err := s.CreateLibrary(10)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(l)
}
