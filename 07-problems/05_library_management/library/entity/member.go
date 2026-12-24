package entity

import "time"

type Member struct {
	ID               string
	LibraryID        string
	Name             string
	MembershipID string
	JoinedAt         time.Time
}
