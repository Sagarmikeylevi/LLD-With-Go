package entity

import (
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/05_library_management/library/types"
)

type Membership struct {
	ID            string
	PlanID        string
	StartedAt     time.Time
	NextPaymentAt time.Time
	CancelledAt   *time.Time
	Status        types.PlanStatus
}
