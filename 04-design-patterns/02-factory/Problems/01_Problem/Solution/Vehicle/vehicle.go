package vehicle

import "errors"

type VehicleType string

const (
	VehicleCar     VehicleType = "car"
	VehicleTruck   VehicleType = "truck"
	VehicleBicycle VehicleType = "bicycle"
)

type FuelType string

const (
	FuelPetrol FuelType = "petrol"
	FuelDiesel FuelType = "diesel"
	FuelNone   FuelType = "none"
)

type Vehicle interface {
	Drive() string
	FuelType() FuelType
}

func NewVehicle(vehicleType VehicleType) (Vehicle, error) {
	switch vehicleType {
	case VehicleCar:
		return NewCar(), nil
	case VehicleTruck:
		return NewTruck(), nil
	case VehicleBicycle:
		return NewBicycle(), nil
	default:
		return nil, errors.New("invalid vehicle type")
	}
}
