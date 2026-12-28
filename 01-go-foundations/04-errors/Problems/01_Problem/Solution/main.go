package main

import (
	"errors"
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/04-errors/Problems/01_Problem/Solution/library"
)

func main() {
	l := library.NewLibrary()
	priceStr, err := l.Checkout("b-1", "m-10")
	if err != nil {
		if errors.Is(err, library.ErrAlreadyBorrowed) {
			fmt.Println("ErrAlreadyBorrowed => ", err)
		}

		if errors.Is(err, library.ErrBookNotFound) {
			fmt.Println("ErrBookNotFound => ", err)
		}

		var borrowLimitError *library.BorrowLimitError
		if errors.As(err, &borrowLimitError) {
			fmt.Println(borrowLimitError.Error())
			fmt.Printf("Can borrow %d more\n", borrowLimitError.MaxBorrows-
				borrowLimitError.CurrentBorrows)
		}
	}

	fmt.Println(priceStr)
}
