package repositories

import (
	"sync"

	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/types"
	"github.com/google/uuid"
)

type slotRepository struct {
	mu    sync.RWMutex
	slots map[string]*entity.Slot
}

func NewSlotRepository() *slotRepository {
	return &slotRepository{
		slots: make(map[string]*entity.Slot),
	}
}

func (r *slotRepository) Add(floor *entity.Floor, slotType types.Size) *entity.Slot {
	slot := &entity.Slot{
		Id:          "slot-" + uuid.NewString(),
		Floor:       floor,
		SlotType:    slotType,
		IsAvailable: true,
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.slots[slot.Id] = slot
	return r.slots[slot.Id]
}

func (r *slotRepository) GetAvailableSlotsByType(floorId string, slotType types.Size) []*entity.Slot {
	res := []*entity.Slot{}

	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, slot := range r.slots {
		if slot.Floor.Id == floorId && slot.SlotType == slotType && slot.IsAvailable {
			res = append(res, slot)
		}
	}

	return res
}

func (r *slotRepository) ClaimSlot(floorId string, slotType types.Size) *entity.Slot {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, slot := range r.slots {
		if slot.Floor.Id == floorId && slot.SlotType == slotType && slot.IsAvailable {
			slot.IsAvailable = false
			return slot
		}
	}

	return nil
}

func (r *slotRepository) MarkSlotAvailable(slotId string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.slots[slotId].IsAvailable = true
}
