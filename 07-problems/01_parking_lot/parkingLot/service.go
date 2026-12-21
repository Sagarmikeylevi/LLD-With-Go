package parkinglot

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
)

type ParkingLotRepository interface {
	Add(rates map[types.Size]float64) *entity.ParkingLot
}

type FloorRepository interface {
	Add(parkingLot *entity.ParkingLot, floorNum, capacity int) *entity.Floor
	GetFloors(parkingLotId string) []*entity.Floor
}

type SlotRepository interface {
	Add(floor *entity.Floor, slotType types.Size) *entity.Slot
	GetAvailableSlotsByType(floorId string, slotType types.Size) []*entity.Slot
	ClaimSlot(floorId string, slotType types.Size) *entity.Slot
	MarkSlotAvailable(slotId string)
}

type VehicleRepository interface {
	Add(parkingLot *entity.ParkingLot, vehicleType types.Size, contactNumber string) *entity.Vehicle
}

type TicketRepository interface {
	GetTicketById(id string) *entity.Ticket
	GenerateTicket(parkingLot *entity.ParkingLot, vehicle *entity.Vehicle, slot *entity.Slot, entryTime time.Time) *entity.Ticket
	StoreFeeDetails(ticketId string, price float64, exitTime time.Time) *entity.Ticket
	Pay(ticketId string)
}

type Service struct {
	parkinglotRepo ParkingLotRepository
	floorRepo      FloorRepository
	slotRepo       SlotRepository
	vehicleRepo    VehicleRepository
	ticketRepo     TicketRepository
}

func NewService(parkinglotRepo ParkingLotRepository, floorRepo FloorRepository, slotRepo SlotRepository, vehicleRepo VehicleRepository, ticketRepo TicketRepository) *Service {
	return &Service{
		parkinglotRepo: parkinglotRepo,
		floorRepo:      floorRepo,
		slotRepo:       slotRepo,
		vehicleRepo:    vehicleRepo,
		ticketRepo:     ticketRepo,
	}
}

func (s *Service) CreateParkingLot(rates map[types.Size]float64, floorConfig map[int]map[types.Size]int) *entity.ParkingLot {
	pl := s.parkinglotRepo.Add(rates)
	var wg sync.WaitGroup

	for floorNum, slots := range floorConfig {
		capacity := 0
		for _, count := range slots {
			capacity += count
		}

		floor := s.floorRepo.Add(pl, floorNum, capacity)

		for slotType, count := range slots {
			for i := 0; i < count; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					s.slotRepo.Add(floor, slotType)
				}()
			}
		}
		wg.Wait()
	}

	fmt.Println()

	return pl
}

func (s *Service) ParkVehicle(parkingLot *entity.ParkingLot, vehicleType types.Size, contactNumber string) (*entity.Ticket, error) {
	floors := s.floorRepo.GetFloors(parkingLot.Id)

	if len(floors) == 0 {
		return nil, fmt.Errorf("no floors found for parking lot %s", parkingLot.Id)
	}

	sort.Slice(floors, func(i, j int) bool {
		return floors[i].FloorNum < floors[j].FloorNum
	})

	var selectedSlot *entity.Slot
	for size := vehicleType; size < types.SizeCount; size++ {
		for _, floor := range floors {
			selectedSlot = s.slotRepo.ClaimSlot(floor.Id, size)
			if selectedSlot != nil {
				break
			}
		}
		if selectedSlot != nil {
			break
		}
	}

	if selectedSlot == nil {
		return nil, fmt.Errorf("no available slot for size %s or larger", vehicleType)
	}

	vehicle := s.vehicleRepo.Add(parkingLot, vehicleType, contactNumber)

	ticket := s.ticketRepo.GenerateTicket(parkingLot, vehicle, selectedSlot, time.Now())

	return ticket, nil
}

func (s *Service) GenerateParkingFee(ticket *entity.Ticket, exitTime time.Time) (float64, error) {
	if !exitTime.After(ticket.EntryTime) {
		return 0, errors.New("invalid exit time")
	}

	duration := math.Ceil(exitTime.Sub(ticket.EntryTime).Hours())

	fee := duration * (ticket.ParkingLot.Rates[ticket.Slot.SlotType])

	return s.ticketRepo.StoreFeeDetails(ticket.Id, fee, exitTime).Price, nil
}

func (s *Service) ProcessCheckout(ticket *entity.Ticket) error {
	if ticket.Price == 0 {
		return fmt.Errorf("fee not generated for ticket %s, call GenerateParkingFee first", ticket.Id)
	}

	if ticket.Status == types.Paid {
		return fmt.Errorf("ticket %s is already paid", ticket.Id)
	}
	s.ticketRepo.Pay(ticket.Id)

	s.slotRepo.MarkSlotAvailable(ticket.Slot.Id)

	return nil
}
