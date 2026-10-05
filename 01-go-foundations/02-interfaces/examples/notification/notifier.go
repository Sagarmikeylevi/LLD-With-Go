package notification

type Notifier interface {
	Send(message string) error
}

func BroadcastAll(notifiers []Notifier, event string) error {
	for _, n := range notifiers {
		if err := n.Send(event); err != nil {
			return err
		}
	}

	return nil
}
