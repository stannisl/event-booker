package domain

import (
	"time"
)

type Event struct {
	ID         int64
	Title      string
	StartsAt   time.Time
	Capacity   int
	BookingTTL time.Duration
	CreatedAt  time.Time
}

type EventDetails struct {
	Event             Event
	FreeSeats         int
	PendingBookings   int
	ConfirmedBookings int
	Bookings          []Booking
}
