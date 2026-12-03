package repositories

import (
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
	"github.com/google/uuid"
)

type TicketRepository struct {
	tickets map[string]*entity.Ticket
}

func NewTicketRepository() *TicketRepository {
	return &TicketRepository{
		tickets: make(map[string]*entity.Ticket),
	}
}

func (r *TicketRepository) GenerateTicket(parkingLot *entity.ParkingLot, vehicle *entity.Vehicle, slot *entity.Slot, entryTime time.Time) *entity.Ticket {
	ticket := &entity.Ticket{
		Id:         "t-" + uuid.NewString(),
		ParkingLot: parkingLot,
		Vehicle:    vehicle,
		Floor:      slot.Floor,
		Slot:       slot,
		EntryTime:  entryTime,
		Status:     types.UnPaid,
	}

	r.tickets[ticket.Id] = ticket
	return r.tickets[ticket.Id]
}
