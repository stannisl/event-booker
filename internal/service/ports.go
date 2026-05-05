package service

import (
	"context"
	"time"

	"github.com/stannisl/event-booker/internal/domain"
)

type EventRepository interface {
	CreateEvent(ctx context.Context, event domain.Event) (domain.Event, error)
	ListEvents(ctx context.Context) ([]domain.EventDetails, error)
	GetEventDetails(ctx context.Context, eventID int64) (domain.EventDetails, error)
	BookSeat(ctx context.Context, eventID int64, userName string, userEmail string) (domain.Booking, error)
	ConfirmBooking(ctx context.Context, eventID int64, bookingID int64, userEmail string, now time.Time) (domain.Booking, error)
	CancelExpiredBookings(ctx context.Context, now time.Time, limit int) ([]domain.Booking, error)
}
