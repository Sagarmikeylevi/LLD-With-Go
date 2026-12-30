package repositories

import (
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/types"
	"github.com/google/uuid"
)

type ticketRepository struct {
	tickets map[string]*entity.Ticket
}

func NewTicketRepository() *ticketRepository {
	return &ticketRepository{
		tickets: make(map[string]*entity.Ticket),
	}
}

func (r *ticketRepository) GetByID(id string) (*entity.Ticket, bool) {
	ticket, exists := r.tickets[id]
	return ticket, exists
}

func (r *ticketRepository) Add(parkingLotID, vehicleID, slotID string, slotType types.Size, entryTime time.Time) *entity.Ticket {
	ticket := &entity.Ticket{
		Id:           "t-" + uuid.NewString(),
		ParkingLotID: parkingLotID,
		VehicleID:    vehicleID,
		SlotID:       slotID,
		SlotType:     slotType,
		EntryTime:    entryTime,
		Status:       types.UnPaid,
	}

	r.tickets[ticket.Id] = ticket
	return r.tickets[ticket.Id]
}

func (r *ticketRepository) StoreFeeDetails(ticketId string, price float64, exitTime time.Time) *entity.Ticket {
	r.tickets[ticketId].Price = price
	r.tickets[ticketId].ExitTime = exitTime
	return r.tickets[ticketId]
}

func (r *ticketRepository) Pay(ticketId string) {
	r.tickets[ticketId].Status = types.Paid
}
