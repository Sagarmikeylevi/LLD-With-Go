package notificationsender

import "fmt"

type LoggingNotifier struct {
	notifier Notifier
}

func NewLoggingNotifier(notifier Notifier) *LoggingNotifier {
	return &LoggingNotifier{
		notifier: notifier,
	}
}

func (l *LoggingNotifier) Send(to, message string) error {
	fmt.Printf("Sending to %s: %s\n", to, message)
	err := l.notifier.Send(to, message)
	if err != nil {
		fmt.Println("Send failed: ", err)
	}
	return err
}
