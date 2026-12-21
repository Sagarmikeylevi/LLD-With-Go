package repositories

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
	"github.com/google/uuid"
)

type parkingLotRepository struct {
	parkingLots map[string]*entity.ParkingLot
}

func NewParkingLotRepository() *parkingLotRepository {
	return &parkingLotRepository{
		parkingLots: make(map[string]*entity.ParkingLot),
	}
}

func (r *parkingLotRepository) Add(rates map[types.Size]float64) *entity.ParkingLot {
	pl := &entity.ParkingLot{
		Id:    "pl-" + uuid.NewString(),
		Rates: rates,
	}

	r.parkingLots[pl.Id] = pl
	return r.parkingLots[pl.Id]
}
