package entity

type Floor struct {
	Id         string
	ParkingLot *ParkingLot
	FloorNum   int
	Capacity   int
}
