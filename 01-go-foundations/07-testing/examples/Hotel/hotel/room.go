package hotel

import (
	"errors"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/07-testing/examples/Hotel/hotel/enums"
)

type Room struct {
	id            string
	roomType      enums.RoomType
	pricePerNight float64
	isAvailable   bool
}

var (
	ErrInvalidRoomType = errors.New("invalid room type")
	ErrInvalidPrice    = errors.New("invalid price")
)

func NewRoom(roomType enums.RoomType, price float64) (*Room, error) {
	if !roomType.IsValid() {
		return nil, ErrInvalidRoomType
	}

	if price <= 0 {
		return nil, ErrInvalidPrice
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
