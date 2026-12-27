package entity

import "github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01-parking-lot/parkingLot/types"

type Slot struct {
	Id          string
	Floor       *Floor
	SlotType    types.Size
	IsAvailable bool
}
