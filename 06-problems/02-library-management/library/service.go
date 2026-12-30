package library

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/types"
	"github.com/google/uuid"
)

type LibraryRepository interface {
	Add(library *entity.Library) *entity.Library
	GetByID(id string) (*entity.Library, bool)
}

type BookRepository interface {
	Add(book *entity.Book) *entity.Book
	GetByTitleAndAuthor(libraryID, title, author string) (*entity.Book, bool)
	GetByID(id string) (*entity.Book, bool)
	IncrementBorrowCount(bookID string)
	DecrementBorrowCount(bookID string)
}

type PlanRepository interface {
	Add(planType *entity.Plan) *entity.Plan
	GetPlanByName(name types.PlanName) (*entity.Plan, bool)
	GetByID(id string) (*entity.Plan, bool)
}

type MembershipRepository interface {
	Add(membership *entity.Membership) *entity.Membership
	GetByID(id string) (*entity.Membership, bool)
	Cancel(id string, cancelledAt time.Time)
	Renew(id string, nextPaymentAt time.Time)
}

type MemberRepository interface {
	Add(member *entity.Member) *entity.Member
	GetByID(id string) (*entity.Member, bool)
}

type PaymentRepository interface {
	Add(payment *entity.Payment) *entity.Payment
}

type BorrowedBookRepository interface {
	GetActiveBorrowCount(memberID string) int
	GetActiveBorrow(memberID, bookID string) (*entity.BorrowedBook, bool)
	Add(borrowedBook *entity.BorrowedBook) *entity.BorrowedBook
	SetActualReturnAt(borrowedBookID string, returnTime time.Time)
	SetExpectedReturnAt(borrowedBookID string, expectedReturnAt time.Time)
}

type Service struct {
	mu               sync.Mutex
	libraryRepo      LibraryRepository
	bookRepo         BookRepository
	planRepo         PlanRepository
	membershipRepo   MembershipRepository
	memberRepo       MemberRepository
	paymentRepo      PaymentRepository
	borrowedBookRepo BorrowedBookRepository
}

func NewService(libraryRepo LibraryRepository, bookRepo BookRepository, planRepo PlanRepository, membershipRepo MembershipRepository, memberRepo MemberRepository, paymentRepo PaymentRepository, borrowedBookRepo BorrowedBookRepository) *Service {
	return &Service{
		libraryRepo:      libraryRepo,
		bookRepo:         bookRepo,
		planRepo:         planRepo,
		membershipRepo:   membershipRepo,
		memberRepo:       memberRepo,
		paymentRepo:      paymentRepo,
		borrowedBookRepo: borrowedBookRepo,
	}
}

func (s *Service) SeedPlans() {
	plans := []struct {
		name        types.PlanName
		borrowLimit int
		price       float64
	}{
		{types.PlanBasic, 2, 99.00},
		{types.PlanPro, 5, 199.00},
		{types.PlanUltra, 10, 399.00},
	}

	for _, p := range plans {
		s.planRepo.Add(&entity.Plan{
			ID:          "p-" + uuid.NewString(),
			Name:        p.name,
			BorrowLimit: p.borrowLimit,
			Price:       p.price,
		})
	}
}

func (s *Service) CreateLibrary(fineRatePerDay float64) (entity.Library, error) {
	if fineRatePerDay <= 0 {
		return entity.Library{}, errors.New("fine rate per day must be greater than zero")
	}

	return *s.libraryRepo.Add(&entity.Library{
		ID:             "l-" + uuid.NewString(),
		FineRatePerDay: fineRatePerDay,
	}), nil
}

func (s *Service) AddBook(libraryID, title, author string, stock int) (entity.Book, error) {
	if len(strings.TrimSpace(title)) == 0 || len(strings.TrimSpace(author)) == 0 {
		return entity.Book{}, errors.New("title and author must not be empty")
	}

	if stock <= 0 {
		return entity.Book{}, errors.New("stock must be greater than zero")
	}

	library, exists := s.libraryRepo.GetByID(libraryID)
	if !exists {
		return entity.Book{}, errors.New("library not found")
	}

	return *s.bookRepo.Add(&entity.Book{
		ID:            "b-" + uuid.NewString(),
		LibraryID:     library.ID,
		Title:         title,
		Author:        author,
		Stock:         stock,
		BorrowedCount: 0,
	}), nil
}

func (s *Service) AddMember(libraryID, name string, planName types.PlanName) (entity.Member, error) {
	if len(strings.TrimSpace(name)) == 0 {
		return entity.Member{}, errors.New("member name must not be empty")
	}

	library, exists := s.libraryRepo.GetByID(libraryID)
	if !exists {
		return entity.Member{}, errors.New("library not found")
	}

	plan, exists := s.planRepo.GetPlanByName(planName)
	if !exists {
		return entity.Member{}, errors.New("plan not found")
	}

	membership := s.membershipRepo.Add(&entity.Membership{
		ID:            "mp-" + uuid.NewString(),
		PlanID:        plan.ID,
		StartedAt:     time.Now(),
		NextPaymentAt: time.Now().AddDate(0, 1, 0),
		CancelledAt:   nil,
		Status:        types.StatusActive,
	})

	member := s.memberRepo.Add(&entity.Member{
		ID:           "m-" + uuid.NewString(),
		LibraryID:    library.ID,
		Name:         name,
		MembershipID: membership.ID,
		JoinedAt:     membership.StartedAt,
	})

	s.paymentRepo.Add(&entity.Payment{
		ID:       "pay-" + uuid.NewString(),
		MemberID: member.ID,
		PaidAt:   time.Now(),
		Amount:   plan.Price,
		Type:     types.PaymentMembership,
	})

	return *member, nil
}

func (s *Service) SearchBookByTitleAndAuthor(libraryID, title, author string) (entity.Book, error) {
	if len(strings.TrimSpace(title)) == 0 || len(strings.TrimSpace(author)) == 0 {
		return entity.Book{}, errors.New("title and author must not be empty")
	}

	library, exists := s.libraryRepo.GetByID(libraryID)
	if !exists {
		return entity.Book{}, errors.New("library not found")
	}

	book, exists := s.bookRepo.GetByTitleAndAuthor(library.ID, title, author)
	if !exists {
		return entity.Book{}, errors.New("book not found")
	}

	return *book, nil
}

func (s *Service) BorrowBook(libraryID, memberID, bookID string) (entity.BorrowedBook, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.libraryRepo.GetByID(libraryID)
	if !exists {
		return entity.BorrowedBook{}, errors.New("library not found")
	}

	member, exists := s.memberRepo.GetByID(memberID)
	if !exists {
		return entity.BorrowedBook{}, errors.New("member not found")
	}

	if member.LibraryID != libraryID {
		return entity.BorrowedBook{}, errors.New("member does not belong to this library")
	}

	membership, exists := s.membershipRepo.GetByID(member.MembershipID)
	if !exists {
		return entity.BorrowedBook{}, errors.New("membership not found")
	}

	if membership.Status == types.StatusCanceled {
		return entity.BorrowedBook{}, errors.New("membership is not active")
	}

	plan, exists := s.planRepo.GetByID(membership.PlanID)
	if !exists {
		return entity.BorrowedBook{}, errors.New("plan not found")
	}

	borrowCount := s.borrowedBookRepo.GetActiveBorrowCount(member.ID)
	if borrowCount >= plan.BorrowLimit {
		return entity.BorrowedBook{}, errors.New("borrow limit reached")
	}

	if _, alreadyBorrowed := s.borrowedBookRepo.GetActiveBorrow(member.ID, bookID); alreadyBorrowed {
		return entity.BorrowedBook{}, errors.New("book already borrowed by this member")
	}

	book, exists := s.bookRepo.GetByID(bookID)
	if !exists {
		return entity.BorrowedBook{}, errors.New("book not found")
	}

	if book.LibraryID != libraryID {
		return entity.BorrowedBook{}, errors.New("book does not belong to this library")
	}

	if book.Stock == book.BorrowedCount {
		return entity.BorrowedBook{}, errors.New("no copies available")
	}

	borrowedBook := s.borrowedBookRepo.Add(&entity.BorrowedBook{
		ID:               "bb-" + uuid.NewString(),
		BookID:           book.ID,
		MemberID:         member.ID,
		BorrowedAt:       time.Now(),
		ExpectedReturnAt: time.Now().AddDate(0, 0, 14),
		ActualReturnAt:   nil,
	})

	s.bookRepo.IncrementBorrowCount(book.ID)

	return *borrowedBook, nil
}

func (s *Service) ReturnBook(libraryID, memberID, bookID string) (float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	library, exists := s.libraryRepo.GetByID(libraryID)
	if !exists {
		return 0, errors.New("library not found")
	}

	member, exists := s.memberRepo.GetByID(memberID)
	if !exists {
		return 0, errors.New("member not found")
	}

	if member.LibraryID != libraryID {
		return 0, errors.New("member does not belong to this library")
	}

	book, exists := s.bookRepo.GetByID(bookID)
	if !exists {
		return 0, errors.New("book not found")
	}

	if book.LibraryID != libraryID {
		return 0, errors.New("book does not belong to this library")
	}

	borrowedBook, exists := s.borrowedBookRepo.GetActiveBorrow(member.ID, book.ID)
	if !exists {
		return 0, errors.New("member has not borrowed this book")
	}

	now := time.Now()
	s.borrowedBookRepo.SetActualReturnAt(borrowedBook.ID, now)
	s.bookRepo.DecrementBorrowCount(bookID)

	var fine float64
	if now.After(borrowedBook.ExpectedReturnAt) {
		daysLate := int(now.Sub(borrowedBook.ExpectedReturnAt).Hours() / 24)
		if daysLate < 1 {
			daysLate = 1
		}
		fine = float64(daysLate) * library.FineRatePerDay

		s.paymentRepo.Add(&entity.Payment{
			ID:       "pay-" + uuid.NewString(),
			MemberID: memberID,
			PaidAt:   now,
			Amount:   fine,
			Type:     types.PaymentFine,
		})
	}

	return fine, nil
}

func (s *Service) UpdateExpectedReturnAt(borrowedBookID string, expectedReturnAt time.Time) {
	s.borrowedBookRepo.SetExpectedReturnAt(borrowedBookID, expectedReturnAt)
}

func (s *Service) CancelMembership(memberID string) error {
	member, exists := s.memberRepo.GetByID(memberID)
	if !exists {
		return errors.New("member not found")
	}

	membership, exists := s.membershipRepo.GetByID(member.MembershipID)
	if !exists {
		return errors.New("membership not found")
	}

	if membership.Status == types.StatusCanceled {
		return errors.New("membership is already cancelled")
	}

	activeBorrows := s.borrowedBookRepo.GetActiveBorrowCount(member.ID)
	if activeBorrows > 0 {
		return errors.New("cannot cancel membership with active borrows")
	}

	s.membershipRepo.Cancel(membership.ID, time.Now())

	return nil
}

func (s *Service) RenewMembership(memberID string) error {
	member, exists := s.memberRepo.GetByID(memberID)
	if !exists {
		return errors.New("member not found")
	}

	membership, exists := s.membershipRepo.GetByID(member.MembershipID)
	if !exists {
		return errors.New("membership not found")
	}

	if membership.Status == types.StatusActive {
		return errors.New("membership is already active")
	}

	plan, exists := s.planRepo.GetByID(membership.PlanID)
	if !exists {
		return errors.New("plan not found")
	}

	s.membershipRepo.Renew(membership.ID, time.Now().AddDate(0, 1, 0))

	s.paymentRepo.Add(&entity.Payment{
		ID:       "pay-" + uuid.NewString(),
		MemberID: member.ID,
		PaidAt:   time.Now(),
		Amount:   plan.Price,
		Type:     types.PaymentMembership,
	})

	return nil
}
