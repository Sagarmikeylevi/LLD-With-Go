package order

import (
	"fmt"

	"github.com/google/uuid"
)

type Service struct {
	orderRepo       *OrderRepository
	orderValidator  *OrderValidator
	priceCalculator *PriceCalculator
}

func NewService(orderRepo *OrderRepository, orderValidator *OrderValidator, priceCalculator *PriceCalculator) *Service {
	return &Service{
		orderRepo:       orderRepo,
		orderValidator:  orderValidator,
		priceCalculator: priceCalculator,
	}
}

func (s *Service) PlaceOrder(cutomerID string, items []OrderItem) (*Order, error) {
	// validate order items
	if err := s.orderValidator.ValidateItems(items); err != nil {
		return nil, err
	}

	// calculate total price
	totalPrice := s.priceCalculator.calculateTotalPrice(items)

	// apply tax
	totalPriceAfterTax := s.priceCalculator.ApplyTax(totalPrice)

	// store order
	order := s.orderRepo.Create(&Order{
		ID:         "order-" + uuid.NewString(),
		CustomerID: cutomerID,
		Items:      items,
		Total:      totalPriceAfterTax,
		Status:     OrderStatusConfirmed,
	})

	// print confirmation
	fmt.Printf("order %s confirmed for customer %s — total: $%.2f\n", order.ID, order.CustomerID, order.Total)

	return order, nil
}
