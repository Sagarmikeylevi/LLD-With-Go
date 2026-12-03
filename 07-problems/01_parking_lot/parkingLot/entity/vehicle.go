package entity

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"

type Vehicle struct {
	Id            string
	ParkingLot    *ParkingLot
	VehicleType   types.Size
	ContactNumber string
}
