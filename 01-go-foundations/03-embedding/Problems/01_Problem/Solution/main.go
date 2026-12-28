package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/03-embedding/Problems/01_Problem/Solution/vehicle"
)

func main() {
	truck, err := vehicle.NewTruck("1234", "V1", 1234.00, 5000)

	if err != nil {
		fmt.Println(err)
	}

	truck.Drive(500)

	fmt.Println("Mileage: ", truck.GetMileage())

	fmt.Println("Base Summery", truck.BaseVehicle.Summary())
	fmt.Println("Truck Summery", truck.Summary())
}
