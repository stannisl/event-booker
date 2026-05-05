package domain

import "time"

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID          int64
	EventID     int64
	UserName    string
	UserEmail   string
	Status      BookingStatus
	ExpiresAt   time.Time
	CreatedAt   time.Time
	ConfirmedAt *time.Time
	CancelledAt *time.Time
}
