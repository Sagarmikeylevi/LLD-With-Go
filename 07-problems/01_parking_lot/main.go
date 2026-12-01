package main

import (
	parkinglot "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
)

func main() {
	s := parkinglot.NewService(
		*repositories.NewParkingLotRepository(),
		*repositories.NewFloorepository(),
		*repositories.NewSlotRepository(),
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

	s.CreateParkingLot(rates, floorConfig)

	// for _, lot := range s.GetAllParkingLot() {
	// 	fmt.Println(lot.Id)
	// 	fmt.Println(lot.Rates)
	// }
}
