package bank

import (
	"errors"
	"fmt"
)

type InsufficientFundsError struct {
	AccountID string
	Requested float64
	Available float64
}

func (e *InsufficientFundsError) Error() string {
	return fmt.Sprintf(
		"account %s: insufficient funds (requested %.2f, available %.2f)",
		e.AccountID, e.Requested, e.Available,
	)
}

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrInvalidAmount   = errors.New("invalid amount")
)
