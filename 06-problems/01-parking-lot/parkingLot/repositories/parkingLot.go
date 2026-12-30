package repositories

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/06-problems/01-parking-lot/parkingLot/types"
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

func (r *parkingLotRepository) GetByID(id string) (*entity.ParkingLot, bool) {
	pl, exists := r.parkingLots[id]
	return pl, exists
}
