package main

import (
	"fmt"
	"time"

	parkinglot "github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/types"
)

func main() {
	s := parkinglot.NewService(
		repositories.NewParkingLotRepository(),
		repositories.NewFloorRepository(),
		repositories.NewSlotRepository(),
		repositories.NewVehicleRepository(),
		repositories.NewTicketRepository(),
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

	// 1. Create Parking Lot
	fmt.Println("--- Create Parking Lot ---")
	pl := s.CreateParkingLot(rates, floorConfig)
	fmt.Printf("Parking Lot created: ID=%s\n", pl.Id)

	// 2. Park Vehicles
	fmt.Println("\n--- Park Vehicles ---")
	ticket, err := s.ParkVehicle(pl.Id, types.SizeMedium, "9876543210")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Ticket: %s | SlotType: %s | Entry: %s\n", ticket.Id, ticket.SlotType, ticket.EntryTime.Format("2006-01-02 15:04:05"))

	ticket2, err := s.ParkVehicle(pl.Id, types.SizeLarge, "1234567890")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Ticket: %s | SlotType: %s | Entry: %s\n", ticket2.Id, ticket2.SlotType, ticket2.EntryTime.Format("2006-01-02 15:04:05"))

	// 3. Checkout without fee (should error)
	fmt.Println("\n--- Checkout Without Fee ---")
	err = s.ProcessCheckout(ticket.Id)
	if err != nil {
		fmt.Printf("Expected error: %s\n", err)
	}

	// 4. Invalid exit time (should error)
	fmt.Println("\n--- Invalid Exit Time ---")
	_, err = s.GenerateParkingFee(ticket.Id, ticket.EntryTime.Add(-1*time.Hour))
	if err != nil {
		fmt.Printf("Expected error: %s\n", err)
	}

	// 5. Generate fee (medium rate $20/hr, 2.5h → ceil = 3h → $60)
	fmt.Println("\n--- Generate Parking Fee ---")
	exitTime := ticket.EntryTime.Add(2*time.Hour + 30*time.Minute)
	fee, err := s.GenerateParkingFee(ticket.Id, exitTime)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Fee: $%.2f (expected $60.00)\n", fee)

	// 6. Checkout
	fmt.Println("\n--- Process Checkout ---")
	err = s.ProcessCheckout(ticket.Id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Checkout successful")

	// 7. Double checkout (should error)
	fmt.Println("\n--- Double Checkout ---")
	err = s.ProcessCheckout(ticket.Id)
	if err != nil {
		fmt.Printf("Expected error: %s\n", err)
	}
}
