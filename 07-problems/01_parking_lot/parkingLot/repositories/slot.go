package repositories

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
	"github.com/google/uuid"
)

type SlotRepository struct {
	slots map[string]*entity.Slot
}

func NewSlotRepository() *SlotRepository {
	return &SlotRepository{
		slots: make(map[string]*entity.Slot),
	}
}

func (r *SlotRepository) Add(floor *entity.Floor, slotType types.Size) *entity.Slot {
	slot := &entity.Slot{
		Id:          "slot-" + uuid.NewString(),
		Floor:       floor,
		SlotType:    slotType,
		IsAvailable: true,
	}

	r.slots[slot.Id] = slot
	return r.slots[slot.Id]
}

func (r *SlotRepository) GetAvailableSlotsByType(floorId string, slotType types.Size) []*entity.Slot {
	res := []*entity.Slot{}

	for _, slot := range r.slots {
		if slot.Floor.Id == floorId && slot.SlotType == slotType && slot.IsAvailable {
			res = append(res, slot)
		}
	}

	return res
}

func (r *SlotRepository) MarkSlotOccupied(slotId string) {
	r.slots[slotId].IsAvailable = false
}

func (r *SlotRepository) MarkSlotAvailable(slotId string) {
	r.slots[slotId].IsAvailable = true
}
