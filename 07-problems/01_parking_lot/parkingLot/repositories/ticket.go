package repositories

import (
	"sync"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
	"github.com/google/uuid"
)

type TicketRepository struct {
	mu      sync.Mutex
	tickets map[string]*entity.Ticket
}

func NewTicketRepository() *TicketRepository {
	return &TicketRepository{
		tickets: make(map[string]*entity.Ticket),
	}
}

func (r *TicketRepository) GetTicketById(id string) *entity.Ticket {
	ticket, exists := r.tickets[id]
	if !exists {
		return nil
	}

	return ticket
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

	r.mu.Lock()
	defer r.mu.Unlock()
	r.tickets[ticket.Id] = ticket

	return r.tickets[ticket.Id]
}

func (r *TicketRepository) StoreFeeDetails(ticketId string, price float64, exitTime time.Time) *entity.Ticket {
	r.tickets[ticketId].Price = price
	r.tickets[ticketId].ExitTime = exitTime
	return r.tickets[ticketId]
}

func (r *TicketRepository) Pay(ticketId string) {
	r.tickets[ticketId].Status = types.Paid
}
