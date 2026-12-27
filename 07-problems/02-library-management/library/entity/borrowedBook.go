package entity

import "time"

type BorrowedBook struct {
	ID               string
	BookID           string
	MemberID         string
	BorrowedAt       time.Time
	ExpectedReturnAt time.Time
	ActualReturnAt   *time.Time
}
