package notificationsender

import "errors"

type RateLimitedNotifier struct {
	notifier Notifier
	limit    int
	sent     int
}

func NewRateLimitedNotifier(notifier Notifier, limit int) *RateLimitedNotifier {
	return &RateLimitedNotifier{
		notifier: notifier,
		limit:    limit,
	}
}

func (r *RateLimitedNotifier) Send(to, message string) error {
	if r.sent >= r.limit {
		return errors.New("rate limit exceeded")
	}
	r.sent++
	return r.notifier.Send(to, message)
}
