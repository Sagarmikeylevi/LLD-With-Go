package notificationsender

type RetryNotifier struct {
	notifier    Notifier
	maxAttempts int
}

func NewRetryNotifier(notifier Notifier, maxAttempts int) *RetryNotifier {
	return &RetryNotifier{
		notifier:    notifier,
		maxAttempts: maxAttempts,
	}
}

func (r *RetryNotifier) Send(to, message string) error {
	attempt := 0
	var err error
	for attempt < r.maxAttempts {
		err = r.notifier.Send(to, message)
		if err != nil {
			attempt++
		} else {
			return nil
		}
	}

	return err
}
