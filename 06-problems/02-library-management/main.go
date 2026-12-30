package main

import (
	"fmt"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/types"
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
	fmt.Println("--- Plans Seeded ---")

	// 1. Create Library
	fmt.Println("\n--- Create Library ---")
	l, err := s.CreateLibrary(10)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Library created: ID=%s, FineRate=%.2f/day\n", l.ID, l.FineRatePerDay)

	// 2. Add Books
	fmt.Println("\n--- Add Books ---")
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
			fmt.Println("ERROR:", err)
			return
		}
		fmt.Printf("Book added: %s by %s (stock: %d)\n", b.Title, b.Author, b.Stock)
	}

	// 3. Add Member
	fmt.Println("\n--- Add Member ---")
	member, err := s.AddMember(l.ID, "sagar das", types.PlanPro)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Member added: %s (ID=%s, Plan=Pro)\n", member.Name, member.ID)

	// 4. Search Book
	fmt.Println("\n--- Search Book ---")
	book, err := s.SearchBookByTitleAndAuthor(l.ID, "To Kill a Mockingbird", "Harper Lee")
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Found: %s by %s (ID=%s)\n", book.Title, book.Author, book.ID)

	// 5. Borrow Books
	fmt.Println("\n--- Borrow Books ---")
	borrowedBook, err := s.BorrowBook(l.ID, member.ID, book.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Borrowed: %s (Due: %s)\n", book.Title, borrowedBook.ExpectedReturnAt.Format("2006-01-02"))

	book2, err := s.SearchBookByTitleAndAuthor(l.ID, "1984", "George Orwell")
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	borrowedBook2, err := s.BorrowBook(l.ID, member.ID, book2.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Borrowed: %s (Due: %s)\n", book2.Title, borrowedBook2.ExpectedReturnAt.Format("2006-01-02"))

	// 6. Return Books (on time)
	fmt.Println("\n--- Return Books (On Time) ---")
	fine, err := s.ReturnBook(l.ID, member.ID, book.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Returned: %s | Fine: $%.2f\n", book.Title, fine)

	fine2, err := s.ReturnBook(l.ID, member.ID, book2.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Returned: %s | Fine: $%.2f\n", book2.Title, fine2)

	// 7. Late Return Test
	fmt.Println("\n--- Return Book (Late - 5 days) ---")
	book3, err := s.SearchBookByTitleAndAuthor(l.ID, "The Alchemist", "Paulo Coelho")
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	borrowedBook3, err := s.BorrowBook(l.ID, member.ID, book3.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Borrowed: %s (Due: %s)\n", book3.Title, borrowedBook3.ExpectedReturnAt.Format("2006-01-02"))

	// Simulate: set ExpectedReturnAt to 5 days ago
	s.UpdateExpectedReturnAt(borrowedBook3.ID, time.Now().AddDate(0, 0, -5))

	fine3, err := s.ReturnBook(l.ID, member.ID, book3.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Returned: %s | Days Late: 5 | Fine: $%.2f\n", book3.Title, fine3)

	// 8. Cancel Membership
	fmt.Println("\n--- Cancel Membership ---")

	// Try cancelling with active borrows (should fail)
	borrowedBook4, err := s.BorrowBook(l.ID, member.ID, book.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Borrowed: %s (Due: %s)\n", book.Title, borrowedBook4.ExpectedReturnAt.Format("2006-01-02"))

	err = s.CancelMembership(member.ID)
	if err != nil {
		fmt.Printf("Expected error: %s\n", err)
	}

	// Return the book, then cancel
	_, err = s.ReturnBook(l.ID, member.ID, book.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Returned: %s\n", book.Title)

	err = s.CancelMembership(member.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Println("Membership cancelled successfully")

	// Try borrowing after cancellation (should fail)
	_, err = s.BorrowBook(l.ID, member.ID, book.ID)
	if err != nil {
		fmt.Printf("Expected error: %s\n", err)
	}

	// 9. Renew Membership
	fmt.Println("\n--- Renew Membership ---")
	err = s.RenewMembership(member.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Println("Membership renewed successfully")

	// Borrow after renewal (should work)
	borrowedBook5, err := s.BorrowBook(l.ID, member.ID, book.ID)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Printf("Borrowed after renewal: %s (Due: %s)\n", book.Title, borrowedBook5.ExpectedReturnAt.Format("2006-01-02"))

}
