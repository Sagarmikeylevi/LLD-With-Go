package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/types"
)

func main() {
	s := library.NewService(
		repositories.NewLibraryRepository(),
		repositories.NewBookRepository(),
		repositories.NewPlanRepository(),
		repositories.NewMembershipRepository(),
		repositories.NewMemberRepository(),
	)

	// Seed Plans
	s.SeedPlans()

	// 1. Create Library
	l, err := s.CreateLibrary(10)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(l)

	// 2. Add Books
	type book struct {
		title  string
		author string
		stock  int
	}
	books := []book{
		{title: "The Great Gatsby", author: "F. Scott Fitzgerald", stock: 5},
		{title: "To Kill a Mockingbird", author: "Harper Lee", stock: 3},
		{title: "1984", author: "George Orwell", stock: 7},
		{title: "The Alchemist", author: "Paulo Coelho", stock: 4},
		{title: "Atomic Habits", author: "James Clear", stock: 6},
	}

	for _, book := range books {
		b, err := s.AddBook(l.ID, book.title, book.author, book.stock)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println(b)
	}

	// Add Member
	member, err := s.AddMember(l.ID, "sagar das", types.PlanPro)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(member)

}
