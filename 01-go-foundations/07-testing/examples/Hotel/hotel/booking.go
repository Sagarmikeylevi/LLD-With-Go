package hotel

import (
	"errors"
	"time"
)

type Booking struct {
	id         string
	guest      *Guest
	room       *Room
	checkIn    time.Time
	checkOut   time.Time
	totalPrice float64
}

func NewBooking(guest *Guest, room *Room, checkIn, checkOut time.Time) (*Booking, error) {
	if !checkOut.After(checkIn) {
		return nil, errors.New("checkout must be after checkin")
	}

	if !room.roomType.IsValid() {
		return nil, errors.New("invalid roomtype")
	}

	return &Booking{
		id:         generateID(),
		guest:      guest,
		room:       room,
		checkIn:    checkIn,
		checkOut:   checkOut,
		totalPrice: calculateNights(checkIn, checkOut) * room.pricePerNight,
	}, nil
}

func (b *Booking) GetID() string {
	return b.id
}

func calculateNights(checkIn, checkOut time.Time) float64 {
	duration := checkOut.Sub(checkIn)
	return duration.Hours() / 24
}
