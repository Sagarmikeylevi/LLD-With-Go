package repositories

import (
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
	"github.com/google/uuid"
)

type VehicleRepository struct {
	vehicles map[string]*entity.Vehicle
}

func NewVehicleRepository() *VehicleRepository {
	return &VehicleRepository{
		vehicles: make(map[string]*entity.Vehicle),
	}
}

func (r *VehicleRepository) Add(parkingLot *entity.ParkingLot, vehicleType types.Size, contactNumber string) *entity.Vehicle {
	vehicle := &entity.Vehicle{
		Id:            "v-" + uuid.NewString(),
		ParkingLot:    parkingLot,
		VehicleType:   vehicleType,
		ContactNumber: contactNumber,
	}

	r.vehicles[vehicle.Id] = vehicle

	return r.vehicles[vehicle.Id]
}
