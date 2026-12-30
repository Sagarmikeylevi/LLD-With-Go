package parkinglot

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/types"
)

type ParkingLotRepository interface {
	Add(rates map[types.Size]float64) *entity.ParkingLot
	GetByID(id string) (*entity.ParkingLot, bool)
}

type FloorRepository interface {
	Add(parkingLotID string, floorNum, capacity int) *entity.Floor
	GetFloors(parkingLotId string) []*entity.Floor
}

type SlotRepository interface {
	Add(floorID string, slotType types.Size) *entity.Slot
	ClaimSlot(floorId string, slotType types.Size) *entity.Slot
	MarkSlotAvailable(slotId string)
}

type VehicleRepository interface {
	Add(vehicleType types.Size, contactNumber string) *entity.Vehicle
}

type TicketRepository interface {
	GetByID(id string) (*entity.Ticket, bool)
	Add(parkingLotID, vehicleID, slotID string, slotType types.Size, entryTime time.Time) *entity.Ticket
	StoreFeeDetails(ticketId string, price float64, exitTime time.Time) *entity.Ticket
	Pay(ticketId string)
}

type Service struct {
	mu             sync.Mutex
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

func (s *Service) CreateParkingLot(rates map[types.Size]float64, floorConfig map[int]map[types.Size]int) entity.ParkingLot {
	pl := s.parkinglotRepo.Add(rates)

	for floorNum, slots := range floorConfig {
		capacity := 0
		for _, count := range slots {
			capacity += count
		}

		floor := s.floorRepo.Add(pl.Id, floorNum, capacity)

		for slotType, count := range slots {
			for i := 0; i < count; i++ {
				s.slotRepo.Add(floor.Id, slotType)
			}
		}
	}

	return *pl
}

func (s *Service) ParkVehicle(parkingLotID string, vehicleType types.Size, contactNumber string) (entity.Ticket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.parkinglotRepo.GetByID(parkingLotID)
	if !exists {
		return entity.Ticket{}, errors.New("parking lot not found")
	}

	floors := s.floorRepo.GetFloors(parkingLotID)

	if len(floors) == 0 {
		return entity.Ticket{}, fmt.Errorf("no floors found for parking lot %s", parkingLotID)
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
		return entity.Ticket{}, fmt.Errorf("no available slot for size %s or larger", vehicleType)
	}

	vehicle := s.vehicleRepo.Add(vehicleType, contactNumber)

	ticket := s.ticketRepo.Add(parkingLotID, vehicle.Id, selectedSlot.Id, selectedSlot.SlotType, time.Now())

	return *ticket, nil
}

func (s *Service) GenerateParkingFee(ticketID string, exitTime time.Time) (float64, error) {
	ticket, exists := s.ticketRepo.GetByID(ticketID)
	if !exists {
		return 0, errors.New("ticket not found")
	}

	if !exitTime.After(ticket.EntryTime) {
		return 0, errors.New("invalid exit time")
	}

	parkingLot, exists := s.parkinglotRepo.GetByID(ticket.ParkingLotID)
	if !exists {
		return 0, errors.New("parking lot not found")
	}

	duration := math.Ceil(exitTime.Sub(ticket.EntryTime).Hours())
	fee := duration * parkingLot.Rates[ticket.SlotType]

	return s.ticketRepo.StoreFeeDetails(ticket.Id, fee, exitTime).Price, nil
}

func (s *Service) ProcessCheckout(ticketID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	ticket, exists := s.ticketRepo.GetByID(ticketID)
	if !exists {
		return errors.New("ticket not found")
	}

	if ticket.Price == 0 {
		return fmt.Errorf("fee not generated for ticket %s, call GenerateParkingFee first", ticket.Id)
	}

	if ticket.Status == types.Paid {
		return fmt.Errorf("ticket %s is already paid", ticket.Id)
	}

	s.ticketRepo.Pay(ticket.Id)
	s.slotRepo.MarkSlotAvailable(ticket.SlotID)

	return nil
}
