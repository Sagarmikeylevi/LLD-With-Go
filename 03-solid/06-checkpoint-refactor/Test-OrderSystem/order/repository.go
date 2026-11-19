package order

import "fmt"

type orderRepository struct {
	orders  map[string]Order
	coupons map[string]Coupon
}

func NewRepository() *orderRepository {
	return &orderRepository{
		orders:  make(map[string]Order),
		coupons: defaultCoupon(),
	}
}

func (r *orderRepository) Save(order Order) error {
	r.orders[order.ID] = order
	return nil
}

func (r *orderRepository) GetAllOrders() []Order {
	orders := []Order{}
	for _, order := range r.orders {
		orders = append(orders, order)
	}

	return orders
}

func (r *orderRepository) GetByID(orderID string) (Order, error) {
	order, exists := r.orders[orderID]
	if !exists {
		return Order{}, fmt.Errorf("order %s not found", orderID)
	}

	return order, nil
}

func (r *orderRepository) ChangeStatus(orderID string, newStatus OrderStatus) error {
	order, exists := r.orders[orderID]
	if !exists {
		return fmt.Errorf("order %s not found", orderID)
	}

	order.Status = newStatus
	r.orders[orderID] = order
	return nil
}

func (r *orderRepository) GetCoupon(code string) (Coupon, error) {
	cp, exists := r.coupons[code]
	if !exists {
		return Coupon{}, fmt.Errorf("invalid coupon code: %s", code)
	}

	return cp, nil
}

func defaultCoupon() map[string]Coupon {
	discounts := map[string]float64{
		"SAVE10":  0.10,
		"SAVE20":  0.20,
		"WELCOME": 0.15,
	}

	cp := make(map[string]Coupon)

	for code, discount := range discounts {
		cp[code] = Coupon{
			Code:     code,
			Discount: discount,
		}
	}

	return cp
}
