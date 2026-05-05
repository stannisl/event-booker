package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/stannisl/event-booker/internal/domain"
)

type EventService struct {
	repo       EventRepository
	defaultTTL time.Duration
	cleanupMax int
	clock      func() time.Time
	logger     *slog.Logger
}

func NewEventService(repo EventRepository, defaultTTL time.Duration, cleanupMax int, logger *slog.Logger) *EventService {
	return &EventService{
		repo:       repo,
		defaultTTL: defaultTTL,
		cleanupMax: cleanupMax,
		clock:      time.Now,
		logger:     logger,
	}
}

type CreateEventInput struct {
	Title      string
	StartsAt   time.Time
	Capacity   int
	BookingTTL time.Duration
}

func (s *EventService) CreateEvent(ctx context.Context, input CreateEventInput) (domain.Event, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return domain.Event{}, fmt.Errorf("%w: title is required", domain.ErrValidation)
	}
	if input.Capacity <= 0 {
		return domain.Event{}, fmt.Errorf("%w: capacity must be positive", domain.ErrValidation)
	}
	if input.StartsAt.IsZero() {
		return domain.Event{}, fmt.Errorf("%w: starts_at is required", domain.ErrValidation)
	}
	if input.StartsAt.Before(s.clock().Add(-time.Minute)) {
		return domain.Event{}, fmt.Errorf("%w: starts_at cannot be in the past", domain.ErrValidation)
	}

	ttl := input.BookingTTL
	if ttl == 0 {
		ttl = s.defaultTTL
	}
	if ttl <= 0 {
		return domain.Event{}, fmt.Errorf("%w: booking ttl must be positive", domain.ErrValidation)
	}

	event := domain.Event{
		Title:      title,
		StartsAt:   input.StartsAt.UTC(),
		Capacity:   input.Capacity,
		BookingTTL: ttl,
	}

	return s.repo.CreateEvent(ctx, event)
}

func (s *EventService) ListEvents(ctx context.Context) ([]domain.EventDetails, error) {
	return s.repo.ListEvents(ctx)
}

func (s *EventService) GetEvent(ctx context.Context, eventID int64) (domain.EventDetails, error) {
	if eventID <= 0 {
		return domain.EventDetails{}, fmt.Errorf("%w: invalid event id", domain.ErrValidation)
	}
	return s.repo.GetEventDetails(ctx, eventID)
}

func (s *EventService) BookSeat(ctx context.Context, eventID int64, userName string, userEmail string) (domain.Booking, error) {
	if eventID <= 0 {
		return domain.Booking{}, fmt.Errorf("%w: invalid event id", domain.ErrValidation)
	}
	userName = strings.TrimSpace(userName)
	if userName == "" {
		return domain.Booking{}, fmt.Errorf("%w: user_name is required", domain.ErrValidation)
	}
	userEmail = normalizeEmail(userEmail)
	if _, err := mail.ParseAddress(userEmail); err != nil {
		return domain.Booking{}, fmt.Errorf("%w: valid user_email is required", domain.ErrValidation)
	}

	return s.repo.BookSeat(ctx, eventID, userName, userEmail)
}

func (s *EventService) ConfirmBooking(ctx context.Context, eventID int64, bookingID int64, userEmail string) (domain.Booking, error) {
	if eventID <= 0 || bookingID <= 0 {
		return domain.Booking{}, fmt.Errorf("%w: invalid event or booking id", domain.ErrValidation)
	}
	userEmail = normalizeEmail(userEmail)
	if userEmail != "" {
		if _, err := mail.ParseAddress(userEmail); err != nil {
			return domain.Booking{}, fmt.Errorf("%w: valid user_email is required", domain.ErrValidation)
		}
	}

	return s.repo.ConfirmBooking(ctx, eventID, bookingID, userEmail, s.clock().UTC())
}

func (s *EventService) CancelExpiredBookings(ctx context.Context) (int, error) {
	cancelled, err := s.repo.CancelExpiredBookings(ctx, s.clock().UTC(), s.cleanupMax)
	if err != nil {
		return 0, err
	}
	for _, booking := range cancelled {
		s.logger.Info(
			"booking cancelled by deadline",
			slog.Int64("booking_id", booking.ID),
			slog.Int64("event_id", booking.EventID),
			slog.String("email", booking.UserEmail),
		)
	}
	return len(cancelled), nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
