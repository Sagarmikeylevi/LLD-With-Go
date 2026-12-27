package repositories

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/02-library-management/library/entity"

type memberRepository struct {
	members map[string]*entity.Member
}

func NewMemberRepository() *memberRepository {
	return &memberRepository{
		members: make(map[string]*entity.Member),
	}
}

func (r *memberRepository) Add(member *entity.Member) *entity.Member {
	r.members[member.ID] = member
	return r.members[member.ID]
}

func (r *memberRepository) GetByID(id string) (*entity.Member, bool) {
	member, exists := r.members[id]
	return member, exists
}
