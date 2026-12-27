package repositories

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/02-library-management/library/entity"

type paymentRepository struct {
	payments map[string]*entity.Payment
}

func NewPaymentRepository() *paymentRepository {
	return &paymentRepository{
		payments: make(map[string]*entity.Payment),
	}
}

func (r *paymentRepository) Add(payment *entity.Payment) *entity.Payment {
	r.payments[payment.ID] = payment
	return r.payments[payment.ID]
}
