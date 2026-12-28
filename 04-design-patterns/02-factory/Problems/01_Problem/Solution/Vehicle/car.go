package vehicle

type Car struct {
	fuelType FuelType
}

func NewCar() *Car {
	return &Car{
		fuelType: FuelPetrol,
	}
}

func (c *Car) Drive() string {
	return "Driving a car"
}

func (c *Car) FuelType() FuelType {
	return c.fuelType
}
