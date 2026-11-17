package notification

import "fmt"

type Email struct{}

func NewEmail() *Email {
	return &Email{}
}

func (e Email) Send(message string) {
	fmt.Println("[EMAIL] ", message)
}
