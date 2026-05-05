package http

import (
	"time"

	"github.com/stannisl/event-booker/internal/domain"
)

type createEventRequest struct {
	Title             string `json:"title"`
	StartsAt          string `json:"starts_at"`
	Capacity          int    `json:"capacity"`
	BookingTTLMinutes int    `json:"booking_ttl_minutes"`
}

type bookEventRequest struct {
	UserName  string `json:"user_name"`
	UserEmail string `json:"user_email"`
}

type confirmBookingRequest struct {
	BookingID int64  `json:"booking_id"`
	UserEmail string `json:"user_email"`
}

type eventResponse struct {
	ID                int64             `json:"id"`
	Title             string            `json:"title"`
	StartsAt          time.Time         `json:"starts_at"`
	Capacity          int               `json:"capacity"`
	BookingTTLSeconds int64             `json:"booking_ttl_seconds"`
	BookingTTLMinutes int64             `json:"booking_ttl_minutes"`
	CreatedAt         time.Time         `json:"created_at"`
	FreeSeats         int               `json:"free_seats"`
	PendingBookings   int               `json:"pending_bookings"`
	ConfirmedBookings int               `json:"confirmed_bookings"`
	Bookings          []bookingResponse `json:"bookings,omitempty"`
}

type bookingResponse struct {
	ID          int64                `json:"id"`
	EventID     int64                `json:"event_id"`
	UserName    string               `json:"user_name"`
	UserEmail   string               `json:"user_email"`
	Status      domain.BookingStatus `json:"status"`
	ExpiresAt   time.Time            `json:"expires_at"`
	CreatedAt   time.Time            `json:"created_at"`
	ConfirmedAt *time.Time           `json:"confirmed_at,omitempty"`
	CancelledAt *time.Time           `json:"cancelled_at,omitempty"`
}

func toEventResponse(details domain.EventDetails) eventResponse {
	bookings := make([]bookingResponse, 0, len(details.Bookings))
	for _, booking := range details.Bookings {
		bookings = append(bookings, toBookingResponse(booking))
	}

	return eventResponse{
		ID:                details.Event.ID,
		Title:             details.Event.Title,
		StartsAt:          details.Event.StartsAt,
		Capacity:          details.Event.Capacity,
		BookingTTLSeconds: int64(details.Event.BookingTTL.Seconds()),
		BookingTTLMinutes: int64(details.Event.BookingTTL.Minutes()),
		CreatedAt:         details.Event.CreatedAt,
		FreeSeats:         details.FreeSeats,
		PendingBookings:   details.PendingBookings,
		ConfirmedBookings: details.ConfirmedBookings,
		Bookings:          bookings,
	}
}

func toBookingResponse(booking domain.Booking) bookingResponse {
	return bookingResponse{
		ID:          booking.ID,
		EventID:     booking.EventID,
		UserName:    booking.UserName,
		UserEmail:   booking.UserEmail,
		Status:      booking.Status,
		ExpiresAt:   booking.ExpiresAt,
		CreatedAt:   booking.CreatedAt,
		ConfirmedAt: booking.ConfirmedAt,
		CancelledAt: booking.CancelledAt,
	}
}
