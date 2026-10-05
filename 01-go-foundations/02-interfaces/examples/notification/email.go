package notification

import "fmt"

type EmailService struct{}

func NewEmailService() *EmailService {
	return &EmailService{}
}

func (e *EmailService) Send(event string) error {
	message, err := e.getMessage(event)

	if err != nil {
		return err
	}

	fmt.Println(message)

	return nil
}

func (e *EmailService) getMessage(event string) (string, error) {
	if event == "Test" {
		return "[EMAIL] Test Message", nil
	}

	return "", fmt.Errorf("no message for this event type")
}
