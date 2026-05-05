package service

import (
	"context"
	"log/slog"
	"time"
)

type ExpirationScheduler struct {
	service  *EventService
	interval time.Duration
	logger   *slog.Logger
}

func NewExpirationScheduler(service *EventService, interval time.Duration, logger *slog.Logger) *ExpirationScheduler {
	return &ExpirationScheduler{service: service, interval: interval, logger: logger}
}

func (s *ExpirationScheduler) Run(ctx context.Context) error {
	s.logger.Info("booking expiration scheduler started", slog.Duration("interval", s.interval))
	defer s.logger.Info("booking expiration scheduler stopped")

	s.cleanup(ctx)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.cleanup(ctx)
		}
	}
}

func (s *ExpirationScheduler) cleanup(ctx context.Context) {
	cancelled, err := s.service.CancelExpiredBookings(ctx)
	if err != nil {
		s.logger.Error("failed to cancel expired bookings", slog.Any("error", err))
		return
	}
	if cancelled > 0 {
		s.logger.Info("expired bookings cancelled", slog.Int("count", cancelled))
	}
}
