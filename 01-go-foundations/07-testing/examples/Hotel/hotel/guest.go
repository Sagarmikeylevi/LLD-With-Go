package hotel

import (
	"errors"
	"strings"
)

type Guest struct {
	id    string
	name  string
	email string
}

var (
	ErrInvalidName  = errors.New("invalid name")
	ErrInvalidEmail = errors.New("invalid email")
)

func NewGuest(name, email string) (*Guest, error) {
	if len(strings.TrimSpace(name)) == 0 {
		return nil, ErrInvalidName
	}

	if !strings.Contains(email, "@") {
		return nil, ErrInvalidEmail
	}

	return &Guest{
		id:    generateID(),
		name:  name,
		email: email,
	}, nil

}
