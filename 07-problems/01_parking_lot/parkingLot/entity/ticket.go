package entity

import (
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
)

type Ticket struct {
	Id         string
	ParkingLot *ParkingLot
	Vehicle    *Vehicle
	Floor      *Floor
	Slot       *Slot
	EntryTime  time.Time
	ExitTime   time.Time
	Price      float64
	Status     types.TicketStatus
}
