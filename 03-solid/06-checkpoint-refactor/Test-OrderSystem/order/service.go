package order

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	TAX_RATE = 0.08
)

type MenuRepository interface {
	GetPrice(name string) (float64, error)
}

type OrderRepository interface {
	Save(order Order) error
	GetByID(orderID string) (Order, error)
	ChangeStatus(orderID string, newStatus OrderStatus) error
	GetCoupon(code string) (Coupon, error)
}

type Notifier interface {
	Send(message string)
}

type Logger interface {
	Log(message string)
}

type orderService struct {
	orderRepo     OrderRepository
	menuRepo      MenuRepository
	emailNotifier Notifier
	smsNotifier   Notifier
	logger        Logger
}

func NewService(orderRepo OrderRepository, menuRepo MenuRepository, emailNotifier, smsNotifier Notifier, logger Logger) *orderService {
	return &orderService{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		emailNotifier: emailNotifier,
		smsNotifier:   smsNotifier,
		logger:        logger,
	}
}

func (s *orderService) PlaceOrder(customerID string, itemNames []string, quantities []int, code string) (*Order, error) {
	if len(itemNames) != len(quantities) {
		return nil, errors.New("items and quantities must match")
	}

	if len(itemNames) == 0 {
		return nil, errors.New("order must have at least one item")
	}

	for _, qty := range quantities {
		if qty <= 0 {
			return nil, errors.New("quantity must be positive")
		}
	}

	var items []OrderItem
	for i, name := range itemNames {
		itemPrice, err := s.menuRepo.GetPrice(name)
		if err != nil {
			return nil, err
		}

		items = append(items, OrderItem{
			Name:     name,
			Quantity: quantities[i],
			Price:    itemPrice,
		})
	}

	var total float64
	for _, item := range items {
		total += item.Price * float64(item.Quantity)
	}

	cp, err := s.orderRepo.GetCoupon(code)
	if err != nil {
		return nil, err
	}

	discount := total * cp.Discount
	afterDiscount := total - discount
	tax := afterDiscount * TAX_RATE
	finalTotal := afterDiscount + tax

	order := Order{
		ID:         uuid.NewString(),
		CustomerID: customerID,
		Items:      items,
		Status:     StatusPlaced,
		CreatedAt:  time.Now(),
		Total:      total,
		Tax:        tax,
		Discount:   discount,
		FinalTotal: finalTotal,
		Coupon:     cp,
	}

	if err := s.orderRepo.Save(order); err != nil {
		return nil, err
	}

	s.emailNotifier.Send(fmt.Sprintf("Order #%s confirmed for customer %s. Total: $%.2f.", order.ID, customerID, finalTotal))

	s.logger.Log(fmt.Sprintf("%s - Order #%s placed by %s - %d items - $%.2f", time.Now().Format(time.RFC3339), order.ID, customerID, len(items), finalTotal))

	return &order, nil

}

func (s *orderService) CancelOrder(orderID string) error {
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return err
	}

	if order.Status == StatusDelivered || order.Status == StatusCancelled {
		return errors.New("order cannot be cancelled")
	}

	if err := s.orderRepo.ChangeStatus(orderID, StatusCancelled); err != nil {
		return err
	}

	s.emailNotifier.Send(fmt.Sprintf("Order #%s has been cancelled. Refund of $%.2f will be processed.", order.ID, order.FinalTotal))

	s.logger.Log(fmt.Sprintf("%s - Order #%s cancelled", time.Now().Format(time.RFC3339), orderID))

	return nil
}

func (s *orderService) GetOrderStatus(orderID string) (OrderStatus, error) {
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return "", err
	}

	return order.Status, nil
}

func (s *orderService) UpdateOrderStatus(orderID string, status OrderStatus) error {
	validStatuses := map[OrderStatus][]OrderStatus{
		StatusPlaced:    {StatusPreparing, StatusCancelled},
		StatusPreparing: {StatusReady, StatusCancelled},
		StatusReady:     {StatusDelivered},
		StatusDelivered: {},
		StatusCancelled: {},
	}

	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return err
	}

	allowed, exists := validStatuses[order.Status]
	if !exists {
		return fmt.Errorf("unknown current status: %s", order.Status)
	}

	valid := false
	for _, allowedStatus := range allowed {
		if allowedStatus == status {
			valid = true
			break
		}
	}

	if !valid {
		return fmt.Errorf("cannot transition from %s to %s", order.Status, status)
	}

	if err := s.orderRepo.ChangeStatus(order.ID, status); err != nil {
		return err
	}

	switch status {
	case StatusPreparing:
		s.smsNotifier.Send(fmt.Sprintf("Order #%s is now being prepared!", orderID))
	case StatusReady:
		s.smsNotifier.Send(fmt.Sprintf("Order #%s is ready for pickup!", orderID))
	case StatusDelivered:
		s.emailNotifier.Send(fmt.Sprintf("Order #%s has been delivered. Enjoy your meal!", orderID))
		s.smsNotifier.Send(fmt.Sprintf("Order #%s delivered. Rate your experience!", orderID))
	}

	s.logger.Log(fmt.Sprintf("%s - Order #%s status changed to %s", time.Now().Format(time.RFC3339), orderID, status))

	return nil
}
