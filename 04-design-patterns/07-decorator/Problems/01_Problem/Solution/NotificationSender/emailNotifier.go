package notificationsender

type Notifier interface {
	Send(to string, message string) error
}

type EmailNotifier struct {
	sent []string
}

func NewEmailNotifier() *EmailNotifier {
	return &EmailNotifier{
		sent: []string{},
	}
}

func (e *EmailNotifier) Send(to string, message string) error {
	e.sent = append(e.sent, to+": "+message)
	return nil
}
