package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/03-solid/06-checkpoint-refactor/Test-OrderSystem/logger"
	"github.com/Sagarmikeylevi/LLD-With-Go/03-solid/06-checkpoint-refactor/Test-OrderSystem/menu"
	"github.com/Sagarmikeylevi/LLD-With-Go/03-solid/06-checkpoint-refactor/Test-OrderSystem/notification"
	"github.com/Sagarmikeylevi/LLD-With-Go/03-solid/06-checkpoint-refactor/Test-OrderSystem/order"
)

func main() {
	orderRepo := order.NewRepository()
	menuRepo := menu.NewRepository()

	emailNotifier := notification.NewEmail()
	smsNotifier := notification.NewSMS()
	logger := logger.NewLog()

	os := order.NewService(orderRepo, menuRepo, emailNotifier, smsNotifier, logger)

	o1, err := os.PlaceOrder("c-1", []string{"burger", "pizza", "fries"}, []int{1, 1, 2}, "SAVE10")
	if err != nil {
		fmt.Println(err)
	}

	o2, err := os.PlaceOrder("c-1", []string{"pizza", "fries"}, []int{10, 2}, "SAVE10")
	if err != nil {
		fmt.Println(err)
	}

	if err := os.CancelOrder(o1.ID); err != nil {
		fmt.Println(err)
	}

	if err := os.UpdateOrderStatus(o2.ID, order.StatusPreparing); err != nil {
		fmt.Println(err)
	}

	rs := order.NewReportService(orderRepo)

	summartReport, err := rs.GenerateReport(order.ReportSummary)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(summartReport)

	itemsReport, err := rs.GenerateReport(order.ReportItems)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(itemsReport)
}
