package repositories

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/types"
	"github.com/google/uuid"
)

type slotRepository struct {
	slots map[string]*entity.Slot
}

func NewSlotRepository() *slotRepository {
	return &slotRepository{
		slots: make(map[string]*entity.Slot),
	}
}

func (r *slotRepository) Add(floorID string, slotType types.Size) *entity.Slot {
	slot := &entity.Slot{
		Id:          "slot-" + uuid.NewString(),
		FloorID:     floorID,
		SlotType:    slotType,
		IsAvailable: true,
	}

	r.slots[slot.Id] = slot
	return r.slots[slot.Id]
}

func (r *slotRepository) ClaimSlot(floorId string, slotType types.Size) *entity.Slot {
	for _, slot := range r.slots {
		if slot.FloorID == floorId && slot.SlotType == slotType && slot.IsAvailable {
			slot.IsAvailable = false
			return slot
		}
	}

	return nil
}

func (r *slotRepository) MarkSlotAvailable(slotId string) {
	r.slots[slotId].IsAvailable = true
}
