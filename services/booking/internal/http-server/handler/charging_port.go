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

// GetPortFreeBookingSlots
// @Summary Get free booking slots
// @Description Returns available booking slots for a charging port on the specified date.
// @Tags bookings
// @Produce json
// @Param stationID path string true "Station ID (UUID)" example(550e8400-e29b-41d4-a716-446655440000)
// @Param portID path string true "Port ID (UUID)" example(550e8400-e29b-41d4-a716-446655440001)
// @Param date query string true "Date in YYYY-MM-DD format" example(2026-08-15)
// @Success 200 {object} dto.AvailabilityResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations/{stationID}/ports/{portID}/booking [get]
func (h *Handler) GetPortFreeBookingSlots(w http.ResponseWriter, r *http.Request) {
	const op = "handler.GetPortFreeBookingSlots"

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	portID, err := uuid.Parse(chi.URLParam(r, "portID"))
	if err != nil {
		httputil.WriteJSONError(w, "invalid port id", http.StatusBadRequest, log)
		return
	}

	date, err := time.Parse("2006-01-02", r.URL.Query().Get("date"))
	if err != nil {
		httputil.WriteJSONError(w, "invalid date", http.StatusBadRequest, log)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	slots, err := h.service.GetPortFreeBookingSlots(ctx, portID, date)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Error(
				"get port availability timeout",
				slog.String("error", err.Error()),
			)

			httputil.WriteJSONError(
				w,
				"service unavailable",
				http.StatusGatewayTimeout,
				log,
			)
			return
		}

		log.Error(
			"failed to get port availability",
			slog.String("error", err.Error()),
		)

		httputil.WriteJSONError(
			w,
			"internal error",
			http.StatusInternalServerError,
			log,
		)
		return
	}

	resp := dto.NewAvailabilityResponse(date, slots)

	w.Header().Set("Content-Type", "application/json")

	if err = json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("failed to encode response", slog.String("error", err.Error()))
		return
	}
}

// CreatePort
// @Summary Create a charging port
// @Description Creates a new charging port. Requires administrator privileges.
// @Tags ports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param stationID path string true "Station ID (UUID)" format(uuid) example(550e8400-e29b-41d4-a716-446655440000)
// @Param request body dto.PortRequest true "Port data"
// @Success 201 {object} dto.PortResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 413 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations/{stationID}/ports [post]
func (h *Handler) CreatePort(w http.ResponseWriter, r *http.Request) {
	const op = "handler.CreatePort"
	const maxRequestBodySize = 1 * 1024 // 1 KB

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	stationIDParam := chi.URLParam(r, "stationID")

	stationID, err := uuid.Parse(stationIDParam)
	if err != nil {
		log.Info("invalid station id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "invalid station id", http.StatusBadRequest, log)
		return
	}

	var req dto.PortRequest

	if err := decodeJSONBody(w, r, &req, maxRequestBodySize); err != nil {
		handleJSONDecodeError(w, log, err)
		return
	}

	port := req.ToCreateDomain(stationID)

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	createdPort, err := h.service.CreatePort(ctx, port)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Error(
				"create port timeout",
				slog.String("error", err.Error()),
			)

			httputil.WriteJSONError(
				w,
				"service unavailable",
				http.StatusGatewayTimeout,
				log,
			)
			return
		}

		log.Error("failed to create port", slog.String("error", err.Error()))
		httputil.WriteJSONError(
			w,
			"internal server error",
			http.StatusInternalServerError,
			log,
		)
		return
	}

	resp := dto.NewPortResponse(createdPort)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("failed to encode response", slog.String("error", err.Error()))
	}
}

// ActivatePort
// @Summary Activate a charging port
// @Description Activates a charging port. Requires administrator privileges.
// @Tags ports
// @Produce json
// @Security BearerAuth
// @Param stationID path string true "Station ID (UUID)" format(uuid) example(550e8400-e29b-41d4-a716-446655440000)
// @Param portID path string true "Port ID (UUID)" format(uuid) example(6ba7b810-9dad-11d1-80b4-00c04fd430c8)
// @Success 200 {object} dto.PortResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations/{stationID}/ports/{portID}/activate [post]
func (h *Handler) ActivatePort(w http.ResponseWriter, r *http.Request) {
	const op = "handler.ActivatePort"
	h.changePortStatus(w, r, true, op)
}

// DeactivatePort
// @Summary Deactivate a charging port
// @Description Deactivates a charging port. Requires administrator privileges.
// @Tags ports
// @Produce json
// @Security BearerAuth
// @Param stationID path string true "Station ID (UUID)" format(uuid) example(550e8400-e29b-41d4-a716-446655440000)
// @Param portID path string true "Port ID (UUID)" format(uuid) example(6ba7b810-9dad-11d1-80b4-00c04fd430c8)
// @Success 200 {object} dto.PortResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations/{stationID}/ports/{portID}/deactivate [post]
func (h *Handler) DeactivatePort(w http.ResponseWriter, r *http.Request) {
	const op = "handler.DeactivatePort"
	h.changePortStatus(w, r, false, op)
}

func (h *Handler) changePortStatus(
	w http.ResponseWriter,
	r *http.Request,
	isActive bool,
	op string,
) {
	log := logger.WithRequestContext(r.Context(), h.Log, op)

	stationIDParam := chi.URLParam(r, "stationID")
	portIDParam := chi.URLParam(r, "portID")

	stationID, err := uuid.Parse(stationIDParam)
	if err != nil {
		log.Info("invalid station id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "invalid station id", http.StatusBadRequest, log)
		return
	}

	portID, err := uuid.Parse(portIDParam)
	if err != nil {
		log.Info("invalid port id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "invalid port id", http.StatusBadRequest, log)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var port domain.ChargingPort

	if isActive {
		port, err = h.service.ActivatePort(ctx, stationID, portID)
	} else {
		port, err = h.service.DeactivatePort(ctx, stationID, portID)
	}

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrPortNotFound):
			httputil.WriteJSONError(w, "port not found", http.StatusNotFound, log)
			return

		case errors.Is(err, context.DeadlineExceeded):
			log.Error(
				"change port status timeout",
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
			log.Error(
				"failed to change port status",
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

	resp := dto.NewPortResponse(port)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error(
			"failed to encode response",
			slog.String("error", err.Error()),
		)
	}
}

// DeletePort
// @Summary Delete a charging port
// @Description Deletes a charging port. Requires administrator privileges.
// @Tags ports
// @Produce json
// @Security BearerAuth
// @Param stationID path string true "Station ID (UUID)" format(uuid) example(550e8400-e29b-41d4-a716-446655440000)
// @Param portID path string true "Port ID (UUID)" format(uuid) example(6ba7b810-9dad-11d1-80b4-00c04fd430c8)
// @Success 204
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations/{stationID}/ports/{portID} [delete]
func (h *Handler) DeletePort(w http.ResponseWriter, r *http.Request) {
	const op = "handler.DeletePort"

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	stationIDParam := chi.URLParam(r, "stationID")
	portIDParam := chi.URLParam(r, "portID")

	stationID, err := uuid.Parse(stationIDParam)
	if err != nil {
		log.Info("invalid station id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "invalid station id", http.StatusBadRequest, log)
		return
	}

	portID, err := uuid.Parse(portIDParam)
	if err != nil {
		log.Info("invalid port id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "invalid port id", http.StatusBadRequest, log)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = h.service.DeletePort(ctx, stationID, portID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrPortNotFound):
			httputil.WriteJSONError(w, "port not found", http.StatusNotFound, log)
			return

		case errors.Is(err, context.DeadlineExceeded):
			log.Error(
				"delete port timeout",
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
			log.Error(
				"failed to delete port",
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

	w.WriteHeader(http.StatusNoContent)
}
