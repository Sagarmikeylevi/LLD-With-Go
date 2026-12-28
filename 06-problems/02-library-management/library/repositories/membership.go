package repositories

import (
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/types"
)

type membershipRepository struct {
	memberships map[string]*entity.Membership
}

func NewMembershipRepository() *membershipRepository {
	return &membershipRepository{
		memberships: make(map[string]*entity.Membership),
	}
}

func (r *membershipRepository) Add(membership *entity.Membership) *entity.Membership {
	r.memberships[membership.ID] = membership
	return r.memberships[membership.ID]
}

func (r *membershipRepository) GetByID(id string) (*entity.Membership, bool) {
	membership, exists := r.memberships[id]
	return membership, exists
}

func (r *membershipRepository) Cancel(id string, cancelledAt time.Time) {
	r.memberships[id].Status = types.StatusCanceled
	r.memberships[id].CancelledAt = &cancelledAt
}

func (r *membershipRepository) Renew(id string, nextPaymentAt time.Time) {
	r.memberships[id].Status = types.StatusActive
	r.memberships[id].NextPaymentAt = nextPaymentAt
	r.memberships[id].CancelledAt = nil
}
