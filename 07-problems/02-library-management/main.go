package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/02-library-management/library"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/02-library-management/library/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/02-library-management/library/types"
)

func main() {
	s := library.NewService(
		repositories.NewLibraryRepository(),
		repositories.NewBookRepository(),
		repositories.NewPlanRepository(),
		repositories.NewMembershipRepository(),
		repositories.NewMemberRepository(),
		repositories.NewPaymentRepository(),
		repositories.NewBorrowedBookRepository(),
	)

	// Seed Plans
	s.SeedPlans()

	// Create Library
	l, err := s.CreateLibrary(10)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(l)

	// Add Books
	books := []struct {
		title  string
		author string
		stock  int
	}{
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

	// Search Book by title and author
	book, err := s.SearchBookByTitleAndAuthor(l.ID, "To Kill a Mockingbird", "Harper Lee")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(book)

	// Borrow Book
	borrowedBook, err := s.BorrowBook(l.ID, member.ID, book.ID)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Borrowed:", borrowedBook)

	// Borrow another book
	book2, err := s.SearchBookByTitleAndAuthor(l.ID, "1984", "George Orwell")
	if err != nil {
		fmt.Println(err)
		return
	}

	borrowedBook2, err := s.BorrowBook(l.ID, member.ID, book2.ID)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Borrowed:", borrowedBook2)

}
