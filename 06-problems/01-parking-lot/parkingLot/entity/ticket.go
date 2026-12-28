package entity

import (
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/types"
)

type Ticket struct {
	Id         string
	ParkingLot *ParkingLot
	Vehicle    *Vehicle
	Slot       *Slot
	EntryTime  time.Time
	ExitTime   time.Time
	Price      float64
	Status     types.TicketStatus
}
