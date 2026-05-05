package domain

import "errors"

var (
	ErrValidation          = errors.New("validation error")
	ErrNotFound            = errors.New("not found")
	ErrEventSoldOut        = errors.New("event is sold out")
	ErrBookingExpired      = errors.New("booking expired")
	ErrBookingAlreadyFinal = errors.New("booking already finalized")
	ErrDuplicateBooking    = errors.New("active booking already exists for this email")
)
