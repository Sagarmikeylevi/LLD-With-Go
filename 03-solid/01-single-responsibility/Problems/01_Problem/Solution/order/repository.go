package order

type OrderRepository struct {
	orders map[string]*Order
}

func NewRepository() *OrderRepository {
	return &OrderRepository{
		orders: make(map[string]*Order),
	}
}

func (r *OrderRepository) Create(order *Order) *Order {
	r.orders[order.ID] = order
	return r.orders[order.ID]
}
