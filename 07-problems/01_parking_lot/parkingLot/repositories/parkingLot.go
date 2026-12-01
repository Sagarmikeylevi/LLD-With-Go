package repositories

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
	"github.com/google/uuid"
)

type ParkingLotRepository struct {
	parkingLots map[string]*entity.ParkingLot
}

func NewParkingLotRepository() *ParkingLotRepository {
	return &ParkingLotRepository{
		parkingLots: make(map[string]*entity.ParkingLot),
	}
}

func (r *ParkingLotRepository) Add(rates map[types.Size]float64) *entity.ParkingLot {
	pl := &entity.ParkingLot{
		Id:    "pl-" + uuid.NewString(),
		Rates: rates,
	}

	r.parkingLots[pl.Id] = pl
	return r.parkingLots[pl.Id]
}

// func (r *ParkingLotRepository) GetAll() []*entity.ParkingLot {
// 	pls := make([]*entity.ParkingLot, 0, len(r.parkingLots))

// 	for _, pl := range r.parkingLots {
// 		pls = append(pls, pl)
// 	}

// 	return pls
// }
