package http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/stannisl/event-booker/internal/domain"
	"github.com/stannisl/event-booker/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *service.EventService
}

func NewHandler(service *service.EventService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListEvents(c *gin.Context) {
	events, err := h.service.ListEvents(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}

	response := make([]eventResponse, 0, len(events))
	for _, event := range events {
		response = append(response, toEventResponse(event))
	}
	c.JSON(http.StatusOK, gin.H{"events": response})
}

func (h *Handler) CreateEvent(c *gin.Context) {
	var req createEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, err)
		return
	}

	startsAt, err := parseTime(req.StartsAt)
	if err != nil {
		writeError(c, domain.ErrValidation)
		return
	}

	var ttl time.Duration
	if req.BookingTTLMinutes > 0 {
		ttl = time.Duration(req.BookingTTLMinutes) * time.Minute
	}

	event, err := h.service.CreateEvent(c.Request.Context(), service.CreateEventInput{
		Title:      req.Title,
		StartsAt:   startsAt,
		Capacity:   req.Capacity,
		BookingTTL: ttl,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toEventResponse(domain.EventDetails{Event: event, FreeSeats: event.Capacity}))
}

func (h *Handler) GetEvent(c *gin.Context) {
	eventID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	event, err := h.service.GetEvent(c.Request.Context(), eventID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, toEventResponse(event))
}

func (h *Handler) BookEvent(c *gin.Context) {
	eventID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req bookEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, err)
		return
	}

	booking, err := h.service.BookSeat(c.Request.Context(), eventID, req.UserName, req.UserEmail)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toBookingResponse(booking))
}

func (h *Handler) ConfirmBooking(c *gin.Context) {
	eventID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req confirmBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, err)
		return
	}

	booking, err := h.service.ConfirmBooking(c.Request.Context(), eventID, req.BookingID, req.UserEmail)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, toBookingResponse(booking))
}

func parseIDParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, domain.ErrValidation)
		return 0, false
	}
	return id, true
}

func parseTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, domain.ErrValidation
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed, nil
	}
	return time.Parse("2006-01-02T15:04", value)
}

func writeError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	message := err.Error()

	switch {
	case errors.Is(err, domain.ErrValidation):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrEventSoldOut),
		errors.Is(err, domain.ErrDuplicateBooking),
		errors.Is(err, domain.ErrBookingExpired),
		errors.Is(err, domain.ErrBookingAlreadyFinal):
		status = http.StatusConflict
	default:
		message = "internal server error"
	}

	c.JSON(status, gin.H{"error": message})
}
