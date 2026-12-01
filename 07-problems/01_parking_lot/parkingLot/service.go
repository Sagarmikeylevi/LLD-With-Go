package parkinglot

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
)

type Service struct {
	parkinglotRepo repositories.ParkingLotRepository
	floorRepo      repositories.Floorepository
	slotRepo       repositories.SlotRepository
}

func NewService(parkinglotRepo repositories.ParkingLotRepository, floorRepo repositories.Floorepository, slotRepo repositories.SlotRepository) *Service {
	return &Service{
		parkinglotRepo: parkinglotRepo,
		floorRepo:      floorRepo,
		slotRepo:       slotRepo,
	}
}

func (s *Service) CreateParkingLot(rates map[types.Size]float64, floorConfig map[int]map[types.Size]int) {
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
}

// func (s *Service) GetAllParkingLot() []*entity.ParkingLot {
// 	return s.parkinglotRepo.GetAll()
// }
