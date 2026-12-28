package repositories

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/entity"
	"github.com/google/uuid"
)

type floorRepository struct {
	floors map[string]*entity.Floor
}

func NewFloorRepository() *floorRepository {
	return &floorRepository{
		floors: make(map[string]*entity.Floor),
	}
}

func (r *floorRepository) Add(parkingLot *entity.ParkingLot, floorNum, capacity int) *entity.Floor {
	floor := &entity.Floor{
		Id:         "floor-" + uuid.NewString(),
		ParkingLot: parkingLot,
		FloorNum:   floorNum,
		Capacity:   capacity,
	}

	r.floors[floor.Id] = floor
	return r.floors[floor.Id]
}

func (r *floorRepository) GetFloors(parkingLotId string) []*entity.Floor {
	res := []*entity.Floor{}

	for _, floor := range r.floors {
		if floor.ParkingLot.Id == parkingLotId {
			res = append(res, floor)
		}
	}

	return res
}
