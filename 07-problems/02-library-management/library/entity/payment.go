package entity

import (
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/02-library-management/library/types"
)

type Payment struct {
	ID       string
	MemberID string
	PaidAt   time.Time
	Amount   float64
	Type     types.PaymentType
}
