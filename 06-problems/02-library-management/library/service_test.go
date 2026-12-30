package library

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/types"
)

func setupLibraryWithMemberAndBook(t *testing.T) (*Service, string, string, string) {
	s := NewService(
		repositories.NewLibraryRepository(),
		repositories.NewBookRepository(),
		repositories.NewPlanRepository(),
		repositories.NewMembershipRepository(),
		repositories.NewMemberRepository(),
		repositories.NewPaymentRepository(),
		repositories.NewBorrowedBookRepository(),
	)

	s.SeedPlans()

	l, err := s.CreateLibrary(10)
	if err != nil {
		t.Fatal(err)
	}

	books := []struct {
		title  string
		author string
		stock  int
	}{
		{title: "The Great Gatsby", author: "F. Scott Fitzgerald", stock: 1},
	}

	book, err := s.AddBook(l.ID, books[0].title, books[0].author, books[0].stock)
	if err != nil {
		t.Fatal(err)
	}

	members := []struct {
		name string
		plan types.PlanName
	}{
		{name: "sagar das", plan: types.PlanPro},
	}

	member, err := s.AddMember(l.ID, members[0].name, members[0].plan)
	if err != nil {
		t.Fatal(err)
	}

	return s, l.ID, member.ID, book.ID
}

// go test -race -count=100 -run TestConcurrentBorrowLastCopy .
func TestConcurrentBorrowLastCopy(t *testing.T) {
	s, libraryID, memberID, bookID := setupLibraryWithMemberAndBook(t)
	goroutines := 10
	var successCount int64
	var wg sync.WaitGroup

	wg.Add(goroutines)
	for i := 1; i <= goroutines; i++ {
		go func() {
			defer wg.Done()
			_, err := s.BorrowBook(libraryID, memberID, bookID)
			if err == nil {
				atomic.AddInt64(&successCount, 1)
			}
		}()
	}

	wg.Wait()

	if successCount != 1 {
		t.Errorf("expected 1 successful borrow, got %d", successCount)
	}
}

// go test -race -count=100 -run TestConcurrentReturnBook .
func TestConcurrentReturnBook(t *testing.T) {
	s, libraryID, memberID, bookID := setupLibraryWithMemberAndBook(t)
	_, err := s.BorrowBook(libraryID, memberID, bookID)
	if err != nil {
		t.Fatal(err)
	}

	goroutines := 10
	var successCount int64
	var wg sync.WaitGroup

	wg.Add(goroutines)
	for i := 1; i <= goroutines; i++ {
		go func() {
			defer wg.Done()
			_, err := s.ReturnBook(libraryID, memberID, bookID)
			if err == nil {
				atomic.AddInt64(&successCount, 1)
			}
		}()
	}

	wg.Wait()
	if successCount != 1 {
		t.Errorf("expected 1 successful return, got %d", successCount)
	}
}
