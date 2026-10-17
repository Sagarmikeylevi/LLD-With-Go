package hotel

import (
	"errors"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/06-packages-and-visibility/examples/hotel/enums"
)

type Room struct {
	id            string
	roomType      enums.RoomType
	pricePerNight float64
	isAvailable   bool
}

func NewRoom(roomType enums.RoomType, price float64) (*Room, error) {
	if !roomType.IsValid() {
		return nil, errors.New("invalid room type")
	}

	if price <= 0 {
		return nil, errors.New("invalid price")
	}

	return &Room{
		id:            generateID(),
		roomType:      roomType,
		pricePerNight: price,
		isAvailable:   true,
	}, nil
}

func (r *Room) toggleAvailability() {
	r.isAvailable = !r.isAvailable
}
