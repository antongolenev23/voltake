package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/go-chi/chi/v5"

	"github.com/antongolenev23/voltake-services/pkg/logger"
	"github.com/antongolenev23/voltake-services/services/booking/internal/domain"
	"github.com/antongolenev23/voltake-services/services/booking/internal/http-server/dto"
	"github.com/antongolenev23/voltake-services/services/booking/internal/http-server/httputil"
)

// GetStations
// @Summary Get charging stations
// @Description Returns a list of charging stations with optional filtering, pagination, and geographic search.
// @Tags stations
// @Produce json
// @Param limit query int false "Number of stations to return" default(20) example(10)
// @Param offset query int false "Number of stations to skip" default(0) example(0)
// @Param connector_type query string false "Filter by connector type" example(CCS2)
// @Param min_power_kw query int false "Minimum charging power in kW" example(50)
// @Param lat query number false "Latitude" example(52.5200)
// @Param lng query number false "Longitude" example(13.4050)
// @Param radius query number false "Search radius in kilometers" example(5)
// @Success 200 {array} dto.StationResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations [get]
func (h *Handler) GetStations(w http.ResponseWriter, r *http.Request) {
	const op = "handler.GetStations"

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	filter, err := parseStationFilter(r.URL.Query())
	if err != nil {
		httputil.WriteJSONError(w, err.Error(), http.StatusBadRequest, log)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	stations, err := h.service.GetStations(ctx, filter)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Error(
				"get stations timeout",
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
			"failed to get charging stations",
			slog.String("error", err.Error()),
		)

		httputil.WriteJSONError(
			w,
			"failed to get charging stations",
			http.StatusInternalServerError,
			log,
		)
		return
	}

	resp := dto.NewStationsResponse(stations)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("failed to encode response",
			slog.String("error", err.Error()),
		)
	}
}

// GetStation
// @Summary Get a charging station
// @Description Returns detailed information about a charging station.
// @Tags stations
// @Produce json
// @Param stationID path string true "Station ID (UUID)" example(550e8400-e29b-41d4-a716-446655440000)
// @Success 200 {object} dto.StationWithDetailsResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations/{stationID} [get]
func (h *Handler) GetStation(w http.ResponseWriter, r *http.Request) {
	const op = "handler.GetStation"
	log := logger.WithRequestContext(r.Context(), h.Log, op)

	stationIDParam := chi.URLParam(r, "stationID")

	stationID, err := uuid.Parse(stationIDParam)
	if err != nil {
		log.Info("invalid station id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "invalid url", http.StatusBadRequest, log)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	station, err := h.service.GetStation(ctx, stationID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrStationNotFound):
			httputil.WriteJSONError(w, "station not found", http.StatusNotFound, log)
			return

		case errors.Is(err, context.DeadlineExceeded):
			log.Error(
				"get station timeout",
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
				"failed to get station",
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

	resp := dto.NewStationWithDetailsResponse(station)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error(
			"failed to encode response",
			slog.String("error", err.Error()),
		)
	}
}

// CreateStation
// @Security BearerAuth
// @Summary Create a charging station
// @Description Creates a new charging station. Requires administrator privileges.
// @Tags stations
// @Accept json
// @Produce json
// @Param request body dto.StationRequest true "Station data"
// @Success 201 {object} dto.StationResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 413 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations [post]
func (h *Handler) CreateStation(w http.ResponseWriter, r *http.Request) {
	const op = "handler.CreateStation"
	const maxRequestBodySize = 1 * 1024 // 1 KB

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	userID, err := getUserID(r.Context())
	if err != nil {
		log.Info("failed to get user id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "unauthorized", http.StatusUnauthorized, log)
		return
	}

	var req dto.StationRequest
	if err := decodeJSONBody(w, r, &req, maxRequestBodySize); err != nil {
		handleJSONDecodeError(w, log, err)
		return
	}

	station := req.ToCreateDomain(userID)

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	createdStation, err := h.service.CreateStation(ctx, station)
	if err != nil {
		if isValidationError(err) {
			httputil.WriteJSONError(
				w,
				"invalid station data",
				http.StatusBadRequest,
				log,
			)
			return
		}

		if errors.Is(err, context.DeadlineExceeded) {
			log.Error(
				"create station timeout",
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
			"failed to create station",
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

	resp := dto.NewStationResponse(createdStation)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("failed to encode response", slog.String("error", err.Error()))
	}
}

// UpdateStation
// @Security BearerAuth
// @Summary Update a charging station
// @Description Updates an existing charging station. Requires administrator privileges.
// @Tags stations
// @Accept json
// @Produce json
// @Param stationID path string true "Station ID" format(uuid) example(550e8400-e29b-41d4-a716-446655440000)
// @Param request body dto.StationRequest true "Updated station data"
// @Success 200 {object} dto.StationResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 413 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations/{stationID} [put]
func (h *Handler) UpdateStation(
	w http.ResponseWriter,
	r *http.Request,
) {
	const op = "handler.UpdateStation"
	const maxRequestBodySize = 1 * 1024 // 1 KB

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	stationIDParam := chi.URLParam(r, "stationID")

	stationID, err := uuid.Parse(stationIDParam)
	if err != nil {
		log.Info("invalid station id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "invalid station id", http.StatusBadRequest, log)
		return
	}

	userID, err := getUserID(r.Context())
	if err != nil {
		log.Info("failed to get user id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "unauthorized", http.StatusUnauthorized, log)
		return
	}

	var req dto.StationRequest

	if err := decodeJSONBody(w, r, &req, maxRequestBodySize); err != nil {
		handleJSONDecodeError(w, log, err)
		return
	}

	station := req.ToUpdateDomain(stationID, userID)

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	updatedStation, err := h.service.UpdateStation(ctx, station)
	if err != nil {
		if errors.Is(err, domain.ErrStationNotFound) {
			httputil.WriteJSONError(w, "station not found", http.StatusNotFound, log)
			return
		}

		if errors.Is(err, context.DeadlineExceeded) {
			log.Error("update station timeout", slog.String("error", err.Error()))
			httputil.WriteJSONError(
				w,
				"service unavailable",
				http.StatusGatewayTimeout,
				log,
			)
			return
		}

		log.Error("failed to update station", slog.String("error", err.Error()))

		httputil.WriteJSONError(
			w,
			"internal server error",
			http.StatusInternalServerError,
			log,
		)
		return
	}

	resp := dto.NewStationResponse(updatedStation)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("failed to encode response", slog.String("error", err.Error()))
	}
}

// DeleteStation
// @Security BearerAuth
// @Summary Delete a charging station
// @Description Deletes an existing charging station. Requires administrator privileges.
// @Tags stations
// @Produce json
// @Param stationID path string true "Station ID" format(uuid) example(550e8400-e29b-41d4-a716-446655440000)
// @Success 204
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Failure 504 {object} httputil.ErrorResponse
// @Router /stations/{stationID} [delete]
func (h *Handler) DeleteStation(
	w http.ResponseWriter,
	r *http.Request,
) {
	const op = "handler.DeleteStation"

	log := logger.WithRequestContext(r.Context(), h.Log, op)

	stationIDParam := chi.URLParam(r, "stationID")

	stationID, err := uuid.Parse(stationIDParam)
	if err != nil {
		log.Info("invalid station id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "invalid station id", http.StatusBadRequest, log)
		return
	}

	ownerID, err := getUserID(r.Context())
	if err != nil {
		log.Info("failed to get user id", slog.String("error", err.Error()))
		httputil.WriteJSONError(w, "unauthorized", http.StatusUnauthorized, log)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = h.service.DeleteStation(ctx, stationID, ownerID)

	if err != nil {
		if errors.Is(err, domain.ErrStationNotFound) {
			httputil.WriteJSONError(w, "station not found", http.StatusNotFound, log)
			return
		}

		if errors.Is(err, context.DeadlineExceeded) {
			log.Error("delete station timeout", slog.String("error", err.Error()))
			httputil.WriteJSONError(
				w,
				"service unavailable",
				http.StatusGatewayTimeout,
				log,
			)
			return
		}

		log.Error("failed to delete station", slog.String("error", err.Error()))

		httputil.WriteJSONError(
			w,
			"internal server error",
			http.StatusInternalServerError,
			log,
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseLimitAndOffset(values url.Values) (int, int) {
	offset, err := strconv.Atoi(values.Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}

	limit, err := strconv.Atoi(values.Get("limit"))
	if err != nil || limit <= 0 {
		limit = 20
	}

	if limit > 100 {
		limit = 100
	}

	return limit, offset
}

type geoParams struct {
	Lat    float64
	Lng    float64
	Radius float64
}

func parseGeoParams(q url.Values) (*geoParams, error) {
	latStr := q.Get("lat")
	lngStr := q.Get("lng")

	if latStr == "" && lngStr == "" {
		return nil, nil
	}

	if latStr == "" || lngStr == "" {
		return nil, errors.New("lat and lng must be provided together")
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		return nil, errors.New("invalid lat")
	}

	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		return nil, errors.New("invalid lng")
	}

	radius := 10.0
	if radiusStr := q.Get("radius"); radiusStr != "" {
		r, err := strconv.ParseFloat(radiusStr, 64)
		if err != nil || r <= 0 || r > 100 {
			return nil, errors.New("radius must be between 1 and 100 km")
		}
		radius = r
	}

	return &geoParams{
		Lat:    lat,
		Lng:    lng,
		Radius: radius,
	}, nil
}

func parseStationFilter(q url.Values) (domain.StationFilter, error) {
	limit, offset := parseLimitAndOffset(q)

	geo, err := parseGeoParams(q)
	if err != nil {
		return domain.StationFilter{}, err
	}

	filter := domain.StationFilter{
		Limit:  limit,
		Offset: offset,
	}

	if geo != nil {
		filter.Geo = &domain.GeoFilter{
			Lat:    geo.Lat,
			Lng:    geo.Lng,
			Radius: geo.Radius,
		}
	}

	if connector := q.Get("connector_type"); connector != "" {
		filter.ConnectorType = &connector
	}

	if powerStr := q.Get("min_power_kw"); powerStr != "" {
		power, err := strconv.Atoi(powerStr)
		if err != nil || power <= 0 {
			return domain.StationFilter{}, errors.New(
				"invalid min_power_kw",
			)
		}

		filter.MinPowerKW = &power
	}

	return filter, nil
}

func isValidationError(err error) bool {
	return errors.Is(err, domain.ErrStationNameEmpty) ||
		errors.Is(err, domain.ErrInvalidOwnerID) ||
		errors.Is(err, domain.ErrStationAddressEmpty) ||
		errors.Is(err, domain.ErrInvalidLatitude) ||
		errors.Is(err, domain.ErrInvalidLongitude)
}
