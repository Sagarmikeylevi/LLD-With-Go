package repositories

import (
	"sync"
	"testing"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/types"
)

func makeFloor() *entity.Floor {
	return &entity.Floor{Id: "floor-1", FloorNum: 1, Capacity: 10}
}

func TestSlotRepository_Add(t *testing.T) {
	repo := NewSlotRepository()
	floor := makeFloor()

	slot := repo.Add(floor, types.SizeSmall)

	if slot == nil {
		t.Fatal("expected slot, got nil")
	}
	if slot.SlotType != types.SizeSmall {
		t.Errorf("expected SizeSmall, got %v", slot.SlotType)
	}
	if !slot.IsAvailable {
		t.Error("new slot should be available")
	}
	if slot.Floor.Id != floor.Id {
		t.Error("slot floor mismatch")
	}
}

func TestSlotRepository_Add_Concurrent(t *testing.T) {
	repo := NewSlotRepository()
	floor := makeFloor()

	const goroutines = 100
	var wg sync.WaitGroup
	slots := make([]*entity.Slot, goroutines)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			slots[idx] = repo.Add(floor, types.SizeSmall)
		}(i)
	}

	wg.Wait()

	for i, slot := range slots {
		if slot == nil {
			t.Errorf("goroutine %d: slot is nil — Add lost data under concurrency", i)
		}
	}
}

func TestSlotRepository_ClaimSlot_Concurrent(t *testing.T) {
	repo := NewSlotRepository()
	floor := makeFloor()

	// pre-populate one slot only — forces all goroutines to compete for the same slot
	repo.Add(floor, types.SizeSmall)

	const goroutines = 10
	var wg sync.WaitGroup
	claimedSlots := make([]*entity.Slot, goroutines)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			claimedSlots[idx] = repo.ClaimSlot(floor.Id, types.SizeSmall)
		}(i)
	}

	wg.Wait()

	claimed := 0
	for _, slot := range claimedSlots {
		if slot != nil {
			claimed++
		}
	}

	if claimed != 1 {
		t.Errorf("expected exactly 1 goroutine to claim the slot, got %d", claimed)
	}
}
