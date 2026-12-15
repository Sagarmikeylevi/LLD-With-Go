package main

import (
	"fmt"

	order "github.com/Sagarmikeylevi/LLD-With-Go/03-solid/01-single-responsibility/Problems/01_Problem/Solution/order"
)

func main() {
	orderService := order.NewService(
		order.NewRepository(),
		order.NewOrderValidator(),
		order.NewPriceCalculator(0.10),
	)

	placedOrder, err := orderService.PlaceOrder("cid-1", []order.OrderItem{
		{Name: "Laptop", Price: 999.99, Quantity: 1},
		{Name: "Mouse", Price: 29.99, Quantity: 2},
		{Name: "Keyboard", Price: 49.99, Quantity: 1},
	})

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(placedOrder)
}
