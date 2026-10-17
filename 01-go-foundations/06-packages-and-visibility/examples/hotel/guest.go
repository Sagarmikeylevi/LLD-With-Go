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

func NewGuest(name, email string) (*Guest, error) {
	if len(strings.TrimSpace(name)) == 0 {
		return nil, errors.New("invalid name")
	}

	if !strings.Contains(email, "@") {
		return nil, errors.New("invalid email")
	}

	return &Guest{
		id:    generateID(),
		name:  name,
		email: email,
	}, nil

}
