package entity

import "time"

type Member struct {
	ID               string
	LibraryID        string
	Name             string
	MembershipPlanID string
	JoinedAt         time.Time
}
