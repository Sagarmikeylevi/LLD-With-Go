package repositories

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/02-library-management/library/types"
)

type planRepository struct {
	plans map[string]*entity.Plan
}

func NewPlanRepository() *planRepository {
	return &planRepository{
		plans: make(map[string]*entity.Plan),
	}
}

func (r *planRepository) Add(plan *entity.Plan) *entity.Plan {
	r.plans[plan.ID] = plan
	return r.plans[plan.ID]
}

func (r *planRepository) GetPlanByName(name types.PlanName) (*entity.Plan, bool) {
	for _, plan := range r.plans {
		if plan.Name == name {
			return plan, true
		}
	}

	return nil, false
}

func (r *planRepository) GetByID(id string) (*entity.Plan, bool) {
	plan, exists := r.plans[id]
	return plan, exists
}
