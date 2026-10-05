package notification

import "fmt"

type SmsService struct{}

func NewSmsService() *SmsService {
	return &SmsService{}
}

func (s *SmsService) Send(event string) error {
	message, err := s.getMessage(event)

	if err != nil {
		return err
	}

	fmt.Println(message)
	return nil
}

func (s *SmsService) getMessage(event string) (string, error) {
	if event == "Test" {
		return "[SMS] Test Message", nil
	}

	return "", fmt.Errorf("no message for this event type")
}
