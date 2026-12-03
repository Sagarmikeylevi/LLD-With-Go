package parkinglot

import (
	"fmt"
	"sort"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
)

type Service struct {
	parkinglotRepo repositories.ParkingLotRepository
	floorRepo      repositories.Floorepository
	slotRepo       repositories.SlotRepository
	vehicleRepo    repositories.VehicleRepository
	ticketRepo     repositories.TicketRepository
}

func NewService(parkinglotRepo repositories.ParkingLotRepository, floorRepo repositories.Floorepository, slotRepo repositories.SlotRepository, vehicleRepo repositories.VehicleRepository, ticketRepo repositories.TicketRepository) *Service {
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

	for floorNum, slots := range floorConfig {
		capacity := 0
		for _, count := range slots {
			capacity += count
		}

		floor := s.floorRepo.Add(pl, floorNum, capacity)

		for slotType, count := range slots {
			for i := 0; i < count; i++ {
				s.slotRepo.Add(floor, slotType)
			}
		}
	}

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
			slots := s.slotRepo.GetAvailableSlotsByType(floor.Id, size)
			if len(slots) > 0 {
				selectedSlot = slots[0]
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

	s.slotRepo.MarkSlotOccupied(selectedSlot.Id)

	vehicle := s.vehicleRepo.Add(parkingLot, vehicleType, contactNumber)

	ticket := s.ticketRepo.GenerateTicket(parkingLot, vehicle, selectedSlot, time.Now())

	return ticket, nil
}
