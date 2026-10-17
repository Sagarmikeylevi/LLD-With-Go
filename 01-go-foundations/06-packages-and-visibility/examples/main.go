package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/06-packages-and-visibility/examples/hotel"
	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/06-packages-and-visibility/examples/hotel/enums"
)

func main() {
	h1, err := hotel.NewHotel("hotel-1")
	if err != nil {
		log.Fatal(err)
	}

	room1, err := hotel.NewRoom(enums.Deluxe, 5000)
	if err != nil {
		log.Fatal(err)
	}

	h1.AddRoom(room1)

	room2, err := hotel.NewRoom(enums.Suite, 10000)
	if err != nil {
		log.Fatal(err)
	}

	h1.AddRoom(room2)

	guest1, err := hotel.NewGuest("sagar", "sagar@gmail.com")
	if err != nil {
		log.Fatal(err)
	}

	checkIn := time.Now()
	checkOut := checkIn.AddDate(0, 0, 5)

	b1, err := h1.BookRoom(guest1, enums.Deluxe, checkIn, checkOut)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(h1.ViewRooms())
	fmt.Println(h1.ViewBookings())

	if err := h1.CancelBooking(b1.GetID()); err != nil {
		log.Fatal(err)
	}

	fmt.Println(h1.ViewRooms())
	fmt.Println(h1.ViewBookings())
}
