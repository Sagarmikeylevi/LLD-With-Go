package repositories

import (
	"sync"

	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/entity"
	"github.com/Sagarmikeylevi/LLD-With-Go/07-problems/01_parking_lot/parkingLot/types"
	"github.com/google/uuid"
)

type vehicleRepository struct {
	mu       sync.Mutex
	vehicles map[string]*entity.Vehicle
}

func NewVehicleRepository() *vehicleRepository {
	return &vehicleRepository{
		vehicles: make(map[string]*entity.Vehicle),
	}
}

func (r *vehicleRepository) Add(parkingLot *entity.ParkingLot, vehicleType types.Size, contactNumber string) *entity.Vehicle {
	vehicle := &entity.Vehicle{
		Id:            "v-" + uuid.NewString(),
		ParkingLot:    parkingLot,
		VehicleType:   vehicleType,
		ContactNumber: contactNumber,
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.vehicles[vehicle.Id] = vehicle

	return r.vehicles[vehicle.Id]
}
