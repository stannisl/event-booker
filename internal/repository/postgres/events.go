package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/stannisl/event-booker/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	activeStatusesSQL = "('pending', 'confirmed')"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) CreateEvent(ctx context.Context, event domain.Event) (domain.Event, error) {
	const query = `
		INSERT INTO events (title, starts_at, capacity, booking_ttl_seconds)
		VALUES ($1, $2, $3, $4)
		RETURNING id, title, starts_at, capacity, booking_ttl_seconds, created_at
	`

	var ttlSeconds int64
	created := domain.Event{}
	if err := r.pool.QueryRow(ctx, query, event.Title, event.StartsAt, event.Capacity, int64(event.BookingTTL.Seconds())).
		Scan(&created.ID, &created.Title, &created.StartsAt, &created.Capacity, &ttlSeconds, &created.CreatedAt); err != nil {
		return domain.Event{}, err
	}
	created.BookingTTL = time.Duration(ttlSeconds) * time.Second
	return created, nil
}

func (r *EventRepository) ListEvents(ctx context.Context) ([]domain.EventDetails, error) {
	const query = `
		SELECT
			e.id,
			e.title,
			e.starts_at,
			e.capacity,
			e.booking_ttl_seconds,
			e.created_at,
			GREATEST(e.capacity - COUNT(b.id) FILTER (WHERE b.status IN ` + activeStatusesSQL + `), 0) AS free_seats,
			COUNT(b.id) FILTER (WHERE b.status = 'pending') AS pending_bookings,
			COUNT(b.id) FILTER (WHERE b.status = 'confirmed') AS confirmed_bookings
		FROM events e
		LEFT JOIN bookings b ON b.event_id = e.id
		GROUP BY e.id
		ORDER BY e.starts_at ASC, e.id ASC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.EventDetails
	for rows.Next() {
		details, err := scanEventDetails(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, details)
	}
	return events, rows.Err()
}

func (r *EventRepository) GetEventDetails(ctx context.Context, eventID int64) (domain.EventDetails, error) {
	const eventQuery = `
		SELECT
			e.id,
			e.title,
			e.starts_at,
			e.capacity,
			e.booking_ttl_seconds,
			e.created_at,
			GREATEST(e.capacity - COUNT(b.id) FILTER (WHERE b.status IN ` + activeStatusesSQL + `), 0) AS free_seats,
			COUNT(b.id) FILTER (WHERE b.status = 'pending') AS pending_bookings,
			COUNT(b.id) FILTER (WHERE b.status = 'confirmed') AS confirmed_bookings
		FROM events e
		LEFT JOIN bookings b ON b.event_id = e.id
		WHERE e.id = $1
		GROUP BY e.id
	`

	details, err := scanEventDetails(r.pool.QueryRow(ctx, eventQuery, eventID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.EventDetails{}, domain.ErrNotFound
		}
		return domain.EventDetails{}, err
	}

	const bookingsQuery = `
		SELECT id, event_id, user_name, user_email, status, expires_at, created_at, confirmed_at, cancelled_at
		FROM bookings
		WHERE event_id = $1
		ORDER BY created_at DESC, id DESC
	`
	rows, err := r.pool.Query(ctx, bookingsQuery, eventID)
	if err != nil {
		return domain.EventDetails{}, err
	}
	defer rows.Close()

	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return domain.EventDetails{}, err
		}
		details.Bookings = append(details.Bookings, booking)
	}
	return details, rows.Err()
}

func (r *EventRepository) BookSeat(ctx context.Context, eventID int64, userName string, userEmail string) (domain.Booking, error) {
	var booking domain.Booking
	err := r.withSerializableTx(ctx, func(tx pgx.Tx) error {
		event, err := r.lockEvent(ctx, tx, eventID)
		if err != nil {
			return err
		}

		active, err := r.countActiveBookings(ctx, tx, eventID)
		if err != nil {
			return err
		}
		if active >= event.Capacity {
			return domain.ErrEventSoldOut
		}

		const query = `
			INSERT INTO bookings (event_id, user_name, user_email, status, expires_at)
			VALUES ($1, $2, $3, 'pending', $4)
			RETURNING id, event_id, user_name, user_email, status, expires_at, created_at, confirmed_at, cancelled_at
		`
		expiresAt := time.Now().UTC().Add(event.BookingTTL)
		created, err := scanBooking(tx.QueryRow(ctx, query, eventID, userName, userEmail, expiresAt))
		if err != nil {
			if isUniqueViolation(err) {
				return domain.ErrDuplicateBooking
			}
			return err
		}
		booking = created
		return nil
	})
	if err != nil {
		return domain.Booking{}, err
	}
	return booking, nil
}

func (r *EventRepository) ConfirmBooking(ctx context.Context, eventID int64, bookingID int64, userEmail string, now time.Time) (domain.Booking, error) {
	var booking domain.Booking
	err := r.withSerializableTx(ctx, func(tx pgx.Tx) error {
		const selectQuery = `
			SELECT id, event_id, user_name, user_email, status, expires_at, created_at, confirmed_at, cancelled_at
			FROM bookings
			WHERE event_id = $1 AND id = $2
			FOR UPDATE
		`

		current, err := scanBooking(tx.QueryRow(ctx, selectQuery, eventID, bookingID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrNotFound
			}
			return err
		}
		if userEmail != "" && !strings.EqualFold(current.UserEmail, userEmail) {
			return domain.ErrNotFound
		}

		switch current.Status {
		case domain.BookingStatusConfirmed:
			booking = current
			return nil
		case domain.BookingStatusCancelled:
			return domain.ErrBookingAlreadyFinal
		case domain.BookingStatusPending:
			if !current.ExpiresAt.After(now) {
				cancelled, err := r.cancelBooking(ctx, tx, current.ID, now)
				if err != nil {
					return err
				}
				booking = cancelled
				return nil
			}
		default:
			return fmt.Errorf("unknown booking status %q", current.Status)
		}

		const updateQuery = `
			UPDATE bookings
			SET status = 'confirmed', confirmed_at = $1
			WHERE id = $2
			RETURNING id, event_id, user_name, user_email, status, expires_at, created_at, confirmed_at, cancelled_at
		`
		confirmed, err := scanBooking(tx.QueryRow(ctx, updateQuery, now, bookingID))
		if err != nil {
			return err
		}
		booking = confirmed
		return nil
	})
	if err != nil {
		return domain.Booking{}, err
	}
	return booking, nil
}

func (r *EventRepository) CancelExpiredBookings(ctx context.Context, now time.Time, limit int) ([]domain.Booking, error) {
	const query = `
		WITH expired AS (
			SELECT id
			FROM bookings
			WHERE status = 'pending' AND expires_at <= $1
			ORDER BY expires_at ASC
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		)
		UPDATE bookings b
		SET status = 'cancelled', cancelled_at = $1
		FROM expired
		WHERE b.id = expired.id
		RETURNING b.id, b.event_id, b.user_name, b.user_email, b.status, b.expires_at, b.created_at, b.confirmed_at, b.cancelled_at
	`

	rows, err := r.pool.Query(ctx, query, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}
	return bookings, rows.Err()
}

func (r *EventRepository) lockEvent(ctx context.Context, tx pgx.Tx, eventID int64) (domain.Event, error) {
	const query = `
		SELECT id, title, starts_at, capacity, booking_ttl_seconds, created_at
		FROM events
		WHERE id = $1
		FOR UPDATE
	`
	var event domain.Event
	var ttlSeconds int64
	if err := tx.QueryRow(ctx, query, eventID).Scan(&event.ID, &event.Title, &event.StartsAt, &event.Capacity, &ttlSeconds, &event.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Event{}, domain.ErrNotFound
		}
		return domain.Event{}, err
	}
	event.BookingTTL = time.Duration(ttlSeconds) * time.Second
	return event, nil
}

func (r *EventRepository) countActiveBookings(ctx context.Context, tx pgx.Tx, eventID int64) (int, error) {
	const query = `
		SELECT COUNT(*)
		FROM bookings
		WHERE event_id = $1 AND status IN ` + activeStatusesSQL + `
	`
	var count int
	if err := tx.QueryRow(ctx, query, eventID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *EventRepository) cancelBooking(ctx context.Context, tx pgx.Tx, bookingID int64, now time.Time) (domain.Booking, error) {
	const query = `
		UPDATE bookings
		SET status = 'cancelled', cancelled_at = $1
		WHERE id = $2
		RETURNING id, event_id, user_name, user_email, status, expires_at, created_at, confirmed_at, cancelled_at
	`
	return scanBooking(tx.QueryRow(ctx, query, now, bookingID))
}

func (r *EventRepository) withSerializableTx(ctx context.Context, fn func(pgx.Tx) error) error {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
		if err != nil {
			return err
		}

		err = fn(tx)
		if err != nil {
			_ = tx.Rollback(ctx)
			if isRetryableTxError(err) {
				lastErr = err
				continue
			}
			return err
		}

		if err := tx.Commit(ctx); err != nil {
			if isRetryableTxError(err) {
				lastErr = err
				continue
			}
			return err
		}
		return nil
	}
	return lastErr
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEventDetails(row rowScanner) (domain.EventDetails, error) {
	var details domain.EventDetails
	var ttlSeconds int64
	if err := row.Scan(
		&details.Event.ID,
		&details.Event.Title,
		&details.Event.StartsAt,
		&details.Event.Capacity,
		&ttlSeconds,
		&details.Event.CreatedAt,
		&details.FreeSeats,
		&details.PendingBookings,
		&details.ConfirmedBookings,
	); err != nil {
		return domain.EventDetails{}, err
	}
	details.Event.BookingTTL = time.Duration(ttlSeconds) * time.Second
	return details, nil
}

func scanBooking(row rowScanner) (domain.Booking, error) {
	var booking domain.Booking
	var confirmedAt pgtype.Timestamptz
	var cancelledAt pgtype.Timestamptz
	if err := row.Scan(
		&booking.ID,
		&booking.EventID,
		&booking.UserName,
		&booking.UserEmail,
		&booking.Status,
		&booking.ExpiresAt,
		&booking.CreatedAt,
		&confirmedAt,
		&cancelledAt,
	); err != nil {
		return domain.Booking{}, err
	}
	booking.ConfirmedAt = timePtr(confirmedAt)
	booking.CancelledAt = timePtr(cancelledAt)
	return booking, nil
}

func timePtr(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	t := value.Time
	return &t
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isRetryableTxError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (pgErr.Code == "40001" || pgErr.Code == "40P01")
}
