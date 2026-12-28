package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/06-packages-and-visibility/Problems/01_Problem/Solution/library"
)

func main() {
	l := library.New()
	b1, err := library.NewBook("Ebong Inquisition", "Avik Sarkar")
	if err != nil {
		fmt.Println(err)
	}
	b2, err := library.NewBook("Bhasanbari", "Sayak Aman")
	if err != nil {
		fmt.Println(err)
	}

	l.AddBook(b1)
	l.AddBook(b2)

	m1, err := library.NewMember("sagar")
	if err != nil {
		fmt.Println(err)
	}

	m2, err := library.NewMember("sourav")
	if err != nil {
		fmt.Println(err)
	}

	l.RegisterMember(m1)
	l.RegisterMember(m2)

	if err := l.BorrowBook(m1.GetID(), b1.GetID()); err != nil {
		fmt.Println(err)
	}

	if err := l.BorrowBook(m2.GetID(), b1.GetID()); err != nil {
		fmt.Println(err)
	}

	if err := l.BorrowBook(m2.GetID(), b2.GetID()); err != nil {
		fmt.Println(err)
	}

	if err := l.ReturnBook(m2.GetID(), b2.GetID()); err != nil {
		fmt.Println(err)
	}

}
