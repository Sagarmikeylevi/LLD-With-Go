package repositories

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/02-library-management/library/entity"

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
