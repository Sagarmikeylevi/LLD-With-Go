package main

import (
	"fmt"

	parkinglot "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
)

func main() {
	s := parkinglot.NewService(
		*repositories.NewParkingLotRepository(),
		*repositories.NewFloorepository(),
		*repositories.NewSlotRepository(),
		*repositories.NewVehicleRepository(),
		*repositories.NewTicketRepository(),
	)

	rates := map[types.Size]float64{
		types.SizeSmall:  10.0,
		types.SizeMedium: 20.0,
		types.SizeLarge:  30.0,
	}

	floorConfig := map[int]map[types.Size]int{
		1: {types.SizeSmall: 5, types.SizeMedium: 3, types.SizeLarge: 2},
		2: {types.SizeSmall: 4, types.SizeMedium: 4, types.SizeLarge: 2},
	}

	pl := s.CreateParkingLot(rates, floorConfig)

	ticket, err := s.ParkVehicle(pl, types.SizeMedium, "9876543210")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Ticket ID: %s\n", ticket.Id)
		fmt.Printf("Floor: %d\n", ticket.Floor.FloorNum)
		fmt.Printf("Slot ID: %s | Type: %s\n", ticket.Slot.Id, ticket.Slot.SlotType)
		fmt.Printf("Vehicle: %s | Contact: %s\n", ticket.Vehicle.Id, ticket.Vehicle.ContactNumber)
		fmt.Printf("Entry Time: %s\n", ticket.EntryTime.Format("2006-01-02 15:04:05"))
		fmt.Printf("Status: %s\n", ticket.Status)
	}

	fmt.Println("---")

	ticket2, err := s.ParkVehicle(pl, types.SizeLarge, "1234567890")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Ticket ID: %s\n", ticket2.Id)
		fmt.Printf("Floor: %d\n", ticket2.Floor.FloorNum)
		fmt.Printf("Slot ID: %s | Type: %s\n", ticket2.Slot.Id, ticket2.Slot.SlotType)
		fmt.Printf("Vehicle: %s | Contact: %s\n", ticket2.Vehicle.Id, ticket2.Vehicle.ContactNumber)
		fmt.Printf("Entry Time: %s\n", ticket2.EntryTime.Format("2006-01-02 15:04:05"))
		fmt.Printf("Status: %s\n", ticket2.Status)
	}
}
