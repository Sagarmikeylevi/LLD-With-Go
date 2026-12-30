package parkinglot

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/repositories"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/types"
)

func setupParkingLotWithOneSlot(t *testing.T) (*Service, string) {
	s := NewService(
		repositories.NewParkingLotRepository(),
		repositories.NewFloorRepository(),
		repositories.NewSlotRepository(),
		repositories.NewVehicleRepository(),
		repositories.NewTicketRepository(),
	)

	rates := map[types.Size]float64{
		types.SizeSmall: 10.0,
	}
	floorConfig := map[int]map[types.Size]int{
		1: {types.SizeSmall: 1},
	}

	pl := s.CreateParkingLot(rates, floorConfig)
	return s, pl.Id
}

// go test -race -count=100 -run TestConcurrentParkLastSlot .
func TestConcurrentParkLastSlot(t *testing.T) {
	s, parkingLotID := setupParkingLotWithOneSlot(t)

	goroutines := 10
	var successCount int64
	var wg sync.WaitGroup

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			_, err := s.ParkVehicle(parkingLotID, types.SizeSmall, "1234567890")
			if err == nil {
				atomic.AddInt64(&successCount, 1)
			}
		}()
	}

	wg.Wait()

	if successCount != 1 {
		t.Errorf("expected 1 successful park, got %d", successCount)
	}
}

// go test -race -count=100 -run TestConcurrentCheckout .
func TestConcurrentCheckout(t *testing.T) {
	s, parkingLotID := setupParkingLotWithOneSlot(t)

	ticket, err := s.ParkVehicle(parkingLotID, types.SizeSmall, "1234567890")
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.GenerateParkingFee(ticket.Id, ticket.EntryTime.Add(2*60*60*1e9))
	if err != nil {
		t.Fatal(err)
	}

	goroutines := 10
	var successCount int64
	var wg sync.WaitGroup

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			err := s.ProcessCheckout(ticket.Id)
			if err == nil {
				atomic.AddInt64(&successCount, 1)
			}
		}()
	}

	wg.Wait()

	if successCount != 1 {
		t.Errorf("expected 1 successful checkout, got %d", successCount)
	}
}
