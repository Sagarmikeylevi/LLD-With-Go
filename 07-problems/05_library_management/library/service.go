package library

import (
	"errors"
	"strings"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/types"
	"github.com/google/uuid"
)

type LibraryRepository interface {
	Add(library *entity.Library) *entity.Library
	GetByID(id string) (*entity.Library, bool)
}

type BookRepository interface {
	Add(book *entity.Book) *entity.Book
}

type PlanRepository interface {
	Add(planType *entity.Plan) *entity.Plan
	GetPlanByName(name types.PlanName) (*entity.Plan, bool)
}

type MembershipRepository interface {
	Add(membership *entity.Membership) *entity.Membership
}

type MemberRepository interface {
	Add(member *entity.Member) *entity.Member
}

type Service struct {
	libraryRepo        LibraryRepository
	bookRepo           BookRepository
	planRepo           PlanRepository
	membershipRepo MembershipRepository
	memberRepo         MemberRepository
}

func NewService(libraryRepo LibraryRepository, bookRepo BookRepository, planRepo PlanRepository, membershipRepo MembershipRepository, memberRepo MemberRepository) *Service {
	return &Service{
		libraryRepo:        libraryRepo,
		bookRepo:           bookRepo,
		planRepo:           planRepo,
		membershipRepo: membershipRepo,
		memberRepo:         memberRepo,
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
		plan := &entity.Plan{
			ID:          "p-" + uuid.NewString(),
			Name:        p.name,
			BorrowLimit: p.borrowLimit,
			Price:       p.price,
		}

		s.planRepo.Add(plan)
	}
}

func (s *Service) CreateLibrary(fineRatePerDay float64) (*entity.Library, error) {
	if fineRatePerDay <= 0 {
		return nil, errors.New("fine rate per day must be greater than zero")
	}

	library := &entity.Library{
		ID:             "l-" + uuid.NewString(),
		FineRatePerDay: fineRatePerDay,
	}

	l := s.libraryRepo.Add(library)

	return l, nil
}

func (s *Service) AddBook(libraryID, title, author string, stock int) (*entity.Book, error) {
	if len(strings.TrimSpace(title)) == 0 || len(strings.TrimSpace(author)) == 0 {
		return nil, errors.New("title and author must not be empty")
	}

	if stock <= 0 {
		return nil, errors.New("stock must be greater than zero")
	}

	library, exists := s.libraryRepo.GetByID(libraryID)
	if !exists {
		return nil, errors.New("library not found")
	}

	book := &entity.Book{
		ID:            "b-" + uuid.NewString(),
		LibraryID:     library.ID,
		Title:         title,
		Author:        author,
		Stock:         stock,
		BorrowedCount: 0,
	}

	return s.bookRepo.Add(book), nil

}

func (s *Service) AddMember(libraryID, name string, planName types.PlanName) (*entity.Member, error) {
	if len(strings.TrimSpace(name)) == 0 {
		return nil, errors.New("member name must not be empty")
	}

	library, exists := s.libraryRepo.GetByID(libraryID)
	if !exists {
		return nil, errors.New("library not found")
	}

	plan, exists := s.planRepo.GetPlanByName(planName)
	if !exists {
		return nil, errors.New("plan not found")
	}

	membership := &entity.Membership{
		ID:            "mp-" + uuid.NewString(),
		PlanID:        plan.ID,
		StartedAt:     time.Now(),
		NextPaymentAt: time.Now().AddDate(0, 1, 0),
		CancelledAt:   nil,
		Status:        types.StatusActive,
	}

	membership = s.membershipRepo.Add(membership)

	member := &entity.Member{
		ID:               "m-" + uuid.NewString(),
		LibraryID:        library.ID,
		Name:             name,
		MembershipID: membership.ID,
		JoinedAt:         membership.StartedAt,
	}

	return s.memberRepo.Add(member), nil

}
