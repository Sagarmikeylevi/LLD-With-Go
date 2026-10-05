package main

import "github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/02-interfaces/examples/notification"

func main() {
	emailService := notification.NewEmailService()
	smsService := notification.NewSmsService()

	notifiers := []notification.Notifier{emailService, smsService}

	notification.BroadcastAll(notifiers, "Test")
}
