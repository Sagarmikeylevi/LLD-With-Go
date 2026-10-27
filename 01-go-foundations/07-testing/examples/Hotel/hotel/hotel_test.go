package hotel

import (
	"errors"
	"testing"
	"time"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/07-testing/examples/Hotel/hotel/enums"
)

func TestNewRoom(t *testing.T) {
	tests := []struct {
		name     string
		roomType enums.RoomType
		price    float64
	}{
		{"test_standard_room_type", enums.Standard, 1000},
		{"test_deluxe_room_type", enums.Deluxe, 2000},
		{"test_suite_room_type", enums.Suite, 2000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			room, err := NewRoom(tt.roomType, tt.price)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if room.roomType != tt.roomType {
				t.Errorf("got %s, want %s", room.roomType, tt.roomType)
			}

			if room.pricePerNight != tt.price {
				t.Errorf("got %.2f, want %.2f", room.pricePerNight, tt.price)
			}

			if !room.isAvailable {
				t.Errorf("expected room to be available, got %v", room.isAvailable)
			}
		})
	}

	fTests := []struct {
		name     string
		roomType enums.RoomType
		price    float64
		expected error
	}{
		{"test_invalid_roomtype", enums.RoomType(10), 1000, ErrInvalidRoomType},
		{"test_price_zero", enums.Standard, 0, ErrInvalidPrice},
		{"test_price_negative", enums.Standard, -10, ErrInvalidPrice},
	}

	for _, tt := range fTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewRoom(tt.roomType, tt.price)

			if err == nil {
				t.Error("expected error, got nil")
			}

			if !errors.Is(err, tt.expected) {
				t.Errorf("got %q, want %q", err, tt.expected)
			}
		})
	}
}

func TestNewGuest(t *testing.T) {
	testName := "sagar"
	testEmail := "sagar@gmail.com"
	guest, err := NewGuest(testName, testEmail)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if guest.id == "" {
		t.Errorf("id can not be empty")
	}

	if guest.name != testName {
		t.Errorf("got %s, want %s", guest.name, testName)
	}

	if guest.email != testEmail {
		t.Errorf("got %s, want %s", guest.email, testEmail)
	}

	fTests := []struct {
		name, guestName, email string
		expected               error
	}{
		{"test_empty_name", "", "sagar@gmail.com", ErrInvalidName},
		{"test_trimmed_name", "   ", "sagar@gmail.com", ErrInvalidName},
		{"test_invalid_email", "sagar", "sagar", ErrInvalidEmail},
	}

	for _, tt := range fTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewGuest(tt.guestName, tt.email)
			if err == nil {
				t.Error("expected error, got nil")
			}

			if !errors.Is(err, tt.expected) {
				t.Errorf("got %q, want %q", err, tt.expected)
			}
		})
	}
}

func TestNewBooking(t *testing.T) {
	g, err := NewGuest("sagar", "sagar@gmai;.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	r, err := NewRoom(enums.Standard, 10000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	checkIn := time.Now()
	checkOut := time.Now().AddDate(0, 0, 5)

	testcase := struct {
		guest               *Guest
		room                *Room
		checkIn, checkOut   time.Time
		expectedToltalPrice float64
	}{
		g, r, checkIn, checkOut,
		calculateNights(checkIn, checkOut) * r.pricePerNight,
	}

	b, err := NewBooking(testcase.guest, testcase.room, testcase.checkIn, testcase.checkOut)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if b.totalPrice != testcase.expectedToltalPrice {
		t.Errorf("got %.2f, want %.2f", b.totalPrice, testcase.expectedToltalPrice)
	}

}
