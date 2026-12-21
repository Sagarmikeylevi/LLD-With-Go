package parkinglot

import (
	"sync"
	"testing"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
)

func makeService() (*Service, *repositories.Floorepository, *repositories.SlotRepository) {
	floorRepo := repositories.NewFloorepository()
	slotRepo := repositories.NewSlotRepository()
	s := NewService(
		repositories.NewParkingLotRepository(),
		floorRepo,
		slotRepo,
		repositories.NewVehicleRepository(),
		repositories.NewTicketRepository(),
	)
	return s, floorRepo, slotRepo
}

func TestParkVehicle_Concurrent(t *testing.T) {
	s, _, _ := makeService()

	rates := map[types.Size]float64{
		types.SizeSmall: 10.0,
	}
	floorConfig := map[int]map[types.Size]int{
		1: {types.SizeSmall: 10},
	}

	pl := s.CreateParkingLot(rates, floorConfig)

	const goroutines = 10
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.ParkVehicle(pl, types.SizeSmall, "1234567890")
		}()
	}

	wg.Wait()
}

func TestCreateParkingLot(t *testing.T) {
	s, floorRepo, slotRepo := makeService()

	rates := map[types.Size]float64{
		types.SizeSmall:  10.0,
		types.SizeMedium: 20.0,
		types.SizeLarge:  30.0,
	}

	floorConfig := map[int]map[types.Size]int{
		1: {types.SizeSmall: 5, types.SizeMedium: 3, types.SizeLarge: 2},
		2: {types.SizeSmall: 4, types.SizeMedium: 4, types.SizeLarge: 2},
	}

	pl := s.CreateParkingLot(rates, floorConfig)

	if pl == nil {
		t.Fatal("expected parking lot, got nil")
	}

	for size, rate := range rates {
		if pl.Rates[size] != rate {
			t.Errorf("rate mismatch for %v: expected %.2f, got %.2f", size, rate, pl.Rates[size])
		}
	}

	floors := floorRepo.GetFloors(pl.Id)
	if len(floors) != len(floorConfig) {
		t.Errorf("expected %d floors, got %d", len(floorConfig), len(floors))
	}

	for _, floor := range floors {
		expectedSlots := floorConfig[floor.FloorNum]
		for slotType, expectedCount := range expectedSlots {
			slots := slotRepo.GetAvailableSlotsByType(floor.Id, slotType)
			if len(slots) != expectedCount {
				t.Errorf("floor %d, type %v: expected %d slots, got %d",
					floor.FloorNum, slotType, expectedCount, len(slots))
			}
		}
	}
}
