package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/01-structs-and-methods/examples/library/library"
)

func main() {
	library1 := library.NewLibrary()

	if err := library1.AddBook("The Silent Patient", "Alex Michaelides", 3); err != nil {
		fmt.Println(err)
	}

	if err := library1.AddBook("White Nights", "Fyodor Dostoevsky", 2); err != nil {
		fmt.Println(err)
	}

	if err := library1.AddBook("The Alchemist", "Paulo Coelho", 5); err != nil {
		fmt.Println(err)
	}

	if err := library1.AddBook("Verity", "Colleen Hoover", 4); err != nil {
		fmt.Println(err)
	}

	if err := library1.AddBook("Deep Work", "Cal Newport", 3); err != nil {
		fmt.Println(err)
	}

	library1.DisplayAllBooks()

	if err := library1.UpdateBookStock("The Silent Patient", 10); err != nil {
		fmt.Println(err)
	}

	if err := library1.Borrow("abc muderers"); err != nil {
		fmt.Println(err)
	}

	if err := library1.Borrow("The Silent Patient"); err != nil {
		fmt.Println(err)
	}

	if err := library1.Return("abc muderers"); err != nil {
		fmt.Println(err)
	}

	if err := library1.Return("White Nights"); err != nil {
		fmt.Println(err)
	}

	library1.DisplayAllBooks()
}
