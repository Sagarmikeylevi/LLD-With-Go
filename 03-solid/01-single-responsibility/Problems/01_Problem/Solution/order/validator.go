package order

import (
	"errors"
	"fmt"
	"strings"
)

type OrderValidator struct{}

func NewOrderValidator() *OrderValidator {
	return &OrderValidator{}
}

func (v *OrderValidator) ValidateItems(items []OrderItem) error {
	if len(items) == 0 {
		return errors.New("order must have at least one item")
	}

	for _, item := range items {
		if strings.TrimSpace(item.Name) == "" {
			return errors.New("item name cannot be empty")
		}

		if item.Price < 0 {
			return fmt.Errorf("item %q has negative price", item.Name)
		}

		if item.Quantity <= 0 {
			return fmt.Errorf("item %q must have quantity greater than zero", item.Name)
		}
	}
	return nil
}
