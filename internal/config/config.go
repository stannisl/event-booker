package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTP     HTTPConfig
	Postgres PostgresConfig
	Booking  BookingConfig
}

type HTTPConfig struct {
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type PostgresConfig struct {
	DSN string
}

type BookingConfig struct {
	DefaultTTL      time.Duration
	CleanupInterval time.Duration
	CleanupBatch    int
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		HTTP: HTTPConfig{
			Addr:            getEnv("HTTP_ADDR", ":8080"),
			ReadTimeout:     getDuration("HTTP_READ_TIMEOUT", 5*time.Second),
			WriteTimeout:    getDuration("HTTP_WRITE_TIMEOUT", 10*time.Second),
			ShutdownTimeout: getDuration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		Postgres: PostgresConfig{
			DSN: getEnv("DATABASE_URL", "postgres://event_booker:event_booker@localhost:5432/event_booker?sslmode=disable"),
		},
		Booking: BookingConfig{
			DefaultTTL:      getDuration("BOOKING_DEFAULT_TTL", 15*time.Minute),
			CleanupInterval: getDuration("BOOKING_CLEANUP_INTERVAL", 30*time.Second),
			CleanupBatch:    getInt("BOOKING_CLEANUP_BATCH", 100),
		},
	}

	if cfg.Booking.DefaultTTL <= 0 {
		return Config{}, errors.New("BOOKING_DEFAULT_TTL must be positive")
	}
	if cfg.Booking.CleanupInterval <= 0 {
		return Config{}, errors.New("BOOKING_CLEANUP_INTERVAL must be positive")
	}
	if cfg.Booking.CleanupBatch <= 0 {
		return Config{}, errors.New("BOOKING_CLEANUP_BATCH must be positive")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err == nil {
		return duration
	}
	minutes, err := strconv.Atoi(value)
	if err == nil {
		return time.Duration(minutes) * time.Minute
	}
	return fallback
}

func getInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func (c Config) String() string {
	return fmt.Sprintf("http_addr=%s cleanup_interval=%s default_booking_ttl=%s", c.HTTP.Addr, c.Booking.CleanupInterval, c.Booking.DefaultTTL)
}
