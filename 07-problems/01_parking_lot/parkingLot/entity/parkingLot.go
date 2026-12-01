package entity

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"

type ParkingLot struct {
	Id    string
	Rates map[types.Size]float64
}
