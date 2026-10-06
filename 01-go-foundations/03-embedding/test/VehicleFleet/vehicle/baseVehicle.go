package vehicle

import "fmt"

type BaseVehicle struct {
	LicensePlate string
	Model        string
	mileage      float64
}

func NewBaseVehicle(plate, model string, mileage float64) (*BaseVehicle, error) {
	if mileage < 0 {
		return nil, fmt.Errorf("mileage can not be less than zero")
	}

	return &BaseVehicle{
		LicensePlate: plate,
		Model:        model,
		mileage:      mileage,
	}, nil
}

func (bv *BaseVehicle) Drive(km float64) error {
	if km < 0 {
		return fmt.Errorf("Distance can not be less than zero")
	}

	bv.mileage += km
	return nil
}

func (bv *BaseVehicle) GetMileage() float64 {
	return bv.mileage
}

func (bv *BaseVehicle) Summary() string {
	return fmt.Sprintf("[%s] %s - %.2f km", bv.LicensePlate, bv.Model, bv.mileage)
}
