CREATE TABLE IF NOT EXISTS events (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    starts_at TIMESTAMPTZ NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity > 0),
    booking_ttl_seconds BIGINT NOT NULL CHECK (booking_ttl_seconds > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS bookings (
    id BIGSERIAL PRIMARY KEY,
    event_id BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    user_name TEXT NOT NULL,
    user_email TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'confirmed', 'cancelled')),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS bookings_one_active_per_email
    ON bookings (event_id, lower(user_email))
    WHERE status IN ('pending', 'confirmed');

CREATE INDEX IF NOT EXISTS bookings_expiration_idx
    ON bookings (expires_at)
    WHERE status = 'pending';

CREATE INDEX IF NOT EXISTS bookings_event_status_idx
    ON bookings (event_id, status);
