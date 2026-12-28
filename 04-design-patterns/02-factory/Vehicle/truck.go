package vehicle

type Truck struct {
	fuelType FuelType
}

func NewTruck() *Truck {
	return &Truck{
		fuelType: FuelDiesel,
	}
}

func (t *Truck) Drive() string {
	return "Driving a truck"
}

func (t *Truck) FuelType() FuelType {
	return t.fuelType
}
