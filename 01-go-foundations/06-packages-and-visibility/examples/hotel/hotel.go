package hotel

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/06-packages-and-visibility/examples/hotel/enums"
	"github.com/google/uuid"
)

type Hotel struct {
	id       string
	name     string
	rooms    []*Room
	bookings []*Booking
}

func NewHotel(name string) (*Hotel, error) {
	if len(strings.TrimSpace(name)) == 0 {
		return nil, errors.New("invalid name")
	}

	return &Hotel{
		id:   generateID(),
		name: name,
	}, nil
}

func (h *Hotel) AddRoom(room *Room) {
	h.rooms = append(h.rooms, room)
}

func (h *Hotel) BookRoom(guest *Guest, roomType enums.RoomType, checkIn, checkOut time.Time) (*Booking, error) {
	availableRooms := h.availableRooms(roomType)
	if len(availableRooms) == 0 {
		return nil, errors.New("no rooms available")
	}

	b, err := NewBooking(guest, availableRooms[0], checkIn, checkOut)

	if err != nil {
		return nil, err
	}

	availableRooms[0].toggleAvailability()
	h.bookings = append(h.bookings, b)
	return b, nil
}

func (h *Hotel) CancelBooking(bookingId string) error {
	var booking *Booking
	for i, b := range h.bookings {
		if b.id == bookingId {
			booking = b
			h.bookings = append(h.bookings[:i], h.bookings[i+1:]...)
			break
		}
	}

	if booking == nil {
		return errors.New("no bookings on this Id")
	}

	booking.room.toggleAvailability()
	return nil
}

func (h *Hotel) ViewRooms() string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "Hotel %s (%s) Rooms\n", h.name, h.id)

	if len(h.rooms) == 0 {
		builder.WriteString("No Rooms")
	}

	for i, room := range h.rooms {
		available := "Available"
		if !room.isAvailable {
			available = "Not " + available
		}
		fmt.Fprintf(&builder, "Room %d (%s) - Price: %.2f - %s\n", i+1, room.roomType, room.pricePerNight, available)
	}

	return builder.String()
}

func (h *Hotel) ViewBookings() string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "Hotel %s (%s) Bookings\n", h.name, h.id)

	if len(h.bookings) == 0 {
		builder.WriteString("No Bookings")
	}

	for i, booking := range h.bookings {
		fmt.Fprintf(&builder, "Booking %d [RoomId: %s - GuestName: %s - CheckIn: %s - CheckOut: %s - totalPrice: %.2f]\n", i+1, booking.room.id, booking.guest.name, booking.checkIn.Format("02-01-2006"), booking.checkOut.Format("02-01-2006"), booking.totalPrice)
	}

	return builder.String()
}

func generateID() string {
	return uuid.NewString()
}

func (h *Hotel) availableRooms(roomType enums.RoomType) []*Room {
	res := []*Room{}
	for _, room := range h.rooms {
		if room.roomType == roomType && room.isAvailable {
			res = append(res, room)
		}
	}

	return res
}
