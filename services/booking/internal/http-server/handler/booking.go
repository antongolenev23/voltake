package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/antongolenev23/voltake-services/pkg/logger"
	"github.com/antongolenev23/voltake-services/services/booking/internal/domain"
	"github.com/antongolenev23/voltake-services/services/booking/internal/http-server/dto"
	"github.com/antongolenev23/voltake-services/services/booking/internal/http-server/httputil"
)

// CreateBooking
// @Security BearerAuth
// @Summary Create a booking
// @Description Creates a new booking for a port for the specified time period.
// @Tags bookings
// @Accept json
// @Produce json
// @Param stationID path string true "Station ID (UUID)" example(550e8400-e29b-41d4-a716-446655440000)
// @Param portID path string true "Port ID (UUID)" example(550e8400-e29b-41d4-a716-446655440001)
// @Param request body dto.BookingRequest true "Booking time range"
// @Success 201 {object} dto.BookingResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 409 {object} httputil.ErrorResponse
// @Failure 413 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations/{stationID}/ports/{portID}/booking [post]
func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	const op = "handler.CreateBooking"
	const maxRequestBodySize = 1 * 1024 // 1 KB

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	claims, err := getUserClaims(r.Context())
	if err != nil {
		h.Log.Error("failed to get user claims",
			slog.Any("error", err),
		)

		httputil.WriteJSONError(w, "internal error", http.StatusInternalServerError, log)
		return
	}

	portID, err := uuid.Parse(chi.URLParam(r, "portID"))
	if err != nil {
		httputil.WriteJSONError(w, "invalid port id", http.StatusBadRequest, log)
		return
	}

	var req dto.BookingRequest

	if err := decodeJSONBody(w, r, &req, maxRequestBodySize); err != nil {
		handleJSONDecodeError(w, log, err)
		return
	}

	booking := req.ToDomain(claims.UserID, portID)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	created, err := h.service.CreateBooking(ctx, booking, claims.Email)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBookingConflict):
			httputil.WriteJSONError(
				w,
				"port is already booked for selected time",
				http.StatusConflict,
				log,
			)

		case errors.Is(err, domain.ErrPortUnavailable):
			httputil.WriteJSONError(w, "port unavailable", http.StatusConflict, log)

		case errors.Is(err, domain.ErrPortNotFound):
			httputil.WriteJSONError(w, "port not found", http.StatusNotFound, log)

		case isBookingValidationError(err):
			httputil.WriteJSONError(w, err.Error(), http.StatusBadRequest, log)

		case errors.Is(err, context.DeadlineExceeded):
			log.Error("create booking timeout",
				slog.String("error", err.Error()),
			)

			httputil.WriteJSONError(
				w,
				"service unavailable",
				http.StatusGatewayTimeout,
				log,
			)

		default:
			log.Error("failed to create booking",
				slog.String("error", err.Error()))

			httputil.WriteJSONError(w, "internal error", http.StatusInternalServerError, log)
		}

		return
	}

	log.Info(
		"booking created",
		"booking_id", created.ID,
		"user_id", created.UserID,
		"start_time", created.StartTime,
		"end_time", created.EndTime,
	)

	resp := dto.NewBookingResponse(created)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err = json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("failed to encode response", slog.String("error", err.Error()))
	}
}

// GetBookings
// @Security BearerAuth
// @Summary Get user's bookings
// @Description Returns a paginated list of bookings belonging to the authenticated user.
// @Tags bookings
// @Produce json
// @Param limit query int false "Number of bookings to return"
// @Param offset query int false "Number of bookings to skip"
// @Success 200 {object} dto.BookingListResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /bookings [get]
func (h *Handler) GetBookings(w http.ResponseWriter, r *http.Request) {
	const op = "handler.GetBookings"

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	userID, err := getUserID(r.Context())
	if err != nil {
		log.Error("failed to get userID", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "internal server error", http.StatusInternalServerError, log)
		return
	}

	limit, offset := parseLimitAndOffset(r.URL.Query())

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	bookings, err := h.service.GetBookings(ctx, userID, limit, offset)

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Error("get bookings timeout", slog.String("error", err.Error()))

			httputil.WriteJSONError(
				w,
				"service unavailable",
				http.StatusGatewayTimeout,
				log,
			)
			return
		}

		log.Error("failed to get bookings", slog.String("error", err.Error()))
		httputil.WriteJSONError(
			w,
			"internal server error",
			http.StatusInternalServerError,
			log,
		)
		return
	}

	resp := dto.NewBookingListResponse(bookings)

	w.Header().Set("Content-Type", "application/json")

	if err = json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("failed to encode response", slog.String("error", err.Error()))
		return
	}
}

// @GetBooking
// @Security BearerAuth
// @Summary Get a booking
// @Description Returns a booking belonging to the authenticated user.
// @Tags bookings
// @Produce json
// @Param bookingID path string true "Booking ID (UUID)" example(30bcd608-7f51-4e9b-a2d6-54eb29fff976)
// @Success 200 {object} dto.BookingDetailsResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /bookings/{bookingID} [get]
func (h *Handler) GetBooking(
	w http.ResponseWriter,
	r *http.Request,
) {
	const op = "handler.GetBooking"

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	userID, err := getUserID(r.Context())
	if err != nil {
		log.Error("failed to get userID", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "internal server error", http.StatusInternalServerError, log)
		return
	}

	bookingID, err := uuid.Parse(chi.URLParam(r, "bookingID"))
	if err != nil {
		httputil.WriteJSONError(w, "invalid booking id", http.StatusBadRequest, log)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	booking, err := h.service.GetBooking(ctx, userID, bookingID)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBookingNotFound):
			httputil.WriteJSONError(w, "booking not found", http.StatusNotFound, log)
			return

		case errors.Is(err, context.DeadlineExceeded):
			log.Error("get booking timeout",
				slog.String("error", err.Error()),
			)
			httputil.WriteJSONError(
				w,
				"service unavailable",
				http.StatusGatewayTimeout,
				log,
			)
			return

		default:
			log.Error("failed to get booking",
				slog.String("error", err.Error()),
			)
			httputil.WriteJSONError(
				w,
				"internal server error",
				http.StatusInternalServerError,
				log,
			)
			return
		}
	}

	resp := dto.NewBookingDetailsResponse(booking)

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(resp)
	if err != nil {
		log.Error("failed to encode response",
			slog.String("error", err.Error()),
		)
	}
}

// CancelBooking
// @Security BearerAuth
// @Summary Cancel a booking
// @Description Cancels a booking belonging to the authenticated user.
// @Tags bookings
// @Produce json
// @Param bookingID path string true "Booking ID (UUID)" example(30bcd608-7f51-4e9b-a2d6-54eb29fff976)
// @Success 200 {object} dto.BookingResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /bookings/{bookingID}/cancel [patch]
func (h *Handler) CancelBooking(
	w http.ResponseWriter,
	r *http.Request,
) {
	const op = "handler.CancelBooking"

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	userID, err := getUserID(r.Context())
	if err != nil {
		log.Error("failed to get userID", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "internal server error", http.StatusInternalServerError, log)
		return
	}

	bookingID, err := uuid.Parse(chi.URLParam(r, "bookingID"))
	if err != nil {
		httputil.WriteJSONError(w, "invalid booking id", http.StatusBadRequest, log)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	booking, err := h.service.CancelBooking(ctx, userID, bookingID)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBookingCannotBeCancelled):
			httputil.WriteJSONError(w, err.Error(), http.StatusNotFound, log)
			return

		case errors.Is(err, context.DeadlineExceeded):
			log.Error("cancel booking timeout",
				slog.String("error", err.Error()),
			)
			httputil.WriteJSONError(
				w,
				"service unavailable",
				http.StatusGatewayTimeout,
				log,
			)
			return

		default:
			log.Error("failed to cancel booking",
				slog.String("error", err.Error()),
			)
			httputil.WriteJSONError(
				w,
				"internal server error",
				http.StatusInternalServerError,
				log,
			)
			return
		}
	}

	resp := dto.NewBookingResponse(booking)
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("failed to encode response",
			slog.String("error", err.Error()),
		)
	}
}

func isBookingValidationError(err error) bool {
	return errors.Is(err, domain.ErrBookingInPast) ||
		errors.Is(err, domain.ErrBookingTooLong) ||
		errors.Is(err, domain.ErrBookingTooShort) ||
		errors.Is(err, domain.ErrInvalidBookingPeriod) ||
		errors.Is(err, domain.ErrInvalidBookingTime)
}

// ConfirmBooking
// @Security BearerAuth
// @Summary Confirm a booking
// @Description Confirms a booking after it has started.
// @Tags bookings
// @Produce json
// @Param bookingID path string true "Booking ID (UUID)" example(30bcd608-7f51-4e9b-a2d6-54eb29fff976)
// @Success 204
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 409 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /bookings/{bookingID}/confirm [post]
func (h *Handler) ConfirmBooking(w http.ResponseWriter, r *http.Request) {
	const op = "handler.ConfirmBooking"

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	bookingID, err := uuid.Parse(chi.URLParam(r, "bookingID"))
	if err != nil {
		log.Info("invalid booking id", "booking_id", chi.URLParam(r, "bookingID"))
		httputil.WriteJSONError(w, "invalid booking id", http.StatusBadRequest, log)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = h.service.ConfirmBooking(ctx, bookingID)

	switch {
	case err == nil:
		log.Info("booking confirmed successfully", "booking_id", bookingID)
		w.WriteHeader(http.StatusNoContent)

	case errors.Is(err, domain.ErrBookingNotFound):
		log.Warn("booking not found", "booking_id", bookingID)
		httputil.WriteJSONError(w, "booking not found", http.StatusNotFound, log)

	case errors.Is(err, domain.ErrBookingConfirmTooEarly):
		log.Info("booking confirmation too early", "booking_id", bookingID)
		httputil.WriteJSONError(w, "booking has not started yet", http.StatusConflict, log)

	case errors.Is(err, domain.ErrBookingAlreadyConfirmed):
		log.Warn("booking already confirmed", "booking_id", bookingID)
		httputil.WriteJSONError(w, "booking already confirmed", http.StatusConflict, log)

	case errors.Is(err, domain.ErrBookingCancelled):
		log.Info(
			"cannot confirm cancelled booking",
			"booking_id",
			bookingID,
		)

		httputil.WriteJSONError(w, "booking cancelled", http.StatusConflict, log)

	case errors.Is(err, context.DeadlineExceeded):
		log.Error(
			"confirm booking timeout",
			"booking_id",
			bookingID,
			"error",
			err,
		)

		httputil.WriteJSONError(
			w,
			"service unavailable",
			http.StatusGatewayTimeout,
			log,
		)

	default:
		log.Error(
			"failed to confirm booking",
			"booking_id",
			bookingID,
			"error",
			err,
		)

		httputil.WriteJSONError(
			w,
			"internal server error",
			http.StatusInternalServerError,
			log,
		)
	}
}
