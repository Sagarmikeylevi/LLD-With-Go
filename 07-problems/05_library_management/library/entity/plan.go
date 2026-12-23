package entity

import (
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/types"
)

type MembershipPlan struct {
	ID            string
	PlanTypeID    string
	StartedAt     time.Time
	NextPaymentAt time.Time
	CancelledAt   *time.Time
	Status        types.PlanStatus
}
