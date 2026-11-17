package notification

import "fmt"

type SMS struct{}

func NewSMS() *SMS {
	return &SMS{}
}

func (s SMS) Send(message string) {
	fmt.Println("[SMS] ", message)
}
