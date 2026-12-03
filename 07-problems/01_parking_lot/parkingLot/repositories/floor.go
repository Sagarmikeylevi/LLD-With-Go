package repositories

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/google/uuid"
)

type Floorepository struct {
	floors map[string]*entity.Floor
}

func NewFloorepository() *Floorepository {
	return &Floorepository{
		floors: make(map[string]*entity.Floor),
	}
}

func (r *Floorepository) Add(parkingLot *entity.ParkingLot, floorNum, capacity int) *entity.Floor {
	floor := &entity.Floor{
		Id:         "floor-" + uuid.NewString(),
		ParkingLot: parkingLot,
		FloorNum:   floorNum,
		Capacity:   capacity,
	}

	r.floors[floor.Id] = floor
	return r.floors[floor.Id]
}

func (r *Floorepository) GetFloors(parkingLotId string) []*entity.Floor {
	res := []*entity.Floor{}

	for _, floor := range r.floors {
		if floor.ParkingLot.Id == parkingLotId {
			res = append(res, floor)
		}
	}

	return res
}
