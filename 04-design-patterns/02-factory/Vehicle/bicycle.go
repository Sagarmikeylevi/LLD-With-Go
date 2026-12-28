package vehicle

type Bicycle struct {
	fuelType FuelType
}

func NewBicycle() *Bicycle {
	return &Bicycle{
		fuelType: FuelNone,
	}
}

func (b *Bicycle) Drive() string {
	return "Riding a bicycle"
}

func (b *Bicycle) FuelType() FuelType {
	return b.fuelType
}
