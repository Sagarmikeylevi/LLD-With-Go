package vehicle

import "fmt"

type Truck struct {
	*BaseVehicle
	cargoCapacity float64
}

func NewTruck(plate, model string, mileage, cargoCapacity float64) (*Truck, error) {
	bv, err := NewBaseVehicle(plate, model, mileage)

	if err != nil {
		return nil, err
	}

	if cargoCapacity <= 0 {
		return nil, fmt.Errorf("cargo capacity must be greater than 0")
	}

	return &Truck{
		BaseVehicle:   bv,
		cargoCapacity: cargoCapacity,
	}, nil
}

func (t *Truck) Summary() string {
	return fmt.Sprintf("%s | cargo: %.2f kg", t.BaseVehicle.Summary(), t.cargoCapacity)
}
