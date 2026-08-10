package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/antongolenev23/voltake-services/services/booking/internal/domain"
)

type StationRequest struct {
	Name      string  `json:"name" example:"Fast Charge Berlin"`
	Address   string  `json:"address" example:"Alexanderplatz 1, Berlin"`
	Latitude  float64 `json:"latitude" example:"52.5200"`
	Longitude float64 `json:"longitude" example:"13.4050"`
}

func (r *StationRequest) ToCreateDomain(
	ownerID uuid.UUID,
) domain.ChargingStation {
	return domain.ChargingStation{
		OwnerID:   ownerID,
		Name:      r.Name,
		Address:   r.Address,
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
	}
}

func (r *StationRequest) ToUpdateDomain(
	id uuid.UUID,
	ownerID uuid.UUID,
) domain.ChargingStation {
	return domain.ChargingStation{
		ID:        id,
		OwnerID:   ownerID,
		Name:      r.Name,
		Address:   r.Address,
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
	}
}

type StationResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	CreatedAt time.Time `json:"createdAt"`
}

func NewStationResponse(station domain.ChargingStation) StationResponse {
	return StationResponse{
		ID:        station.ID,
		Name:      station.Name,
		Address:   station.Address,
		Latitude:  station.Latitude,
		Longitude: station.Longitude,
		CreatedAt: station.CreatedAt,
	}
}

func NewStationsResponse(
	stations []domain.ChargingStation,
) []StationResponse {

	responses := make([]StationResponse, 0, len(stations))

	for _, station := range stations {
		responses = append(
			responses,
			NewStationResponse(station),
		)
	}

	return responses
}

type StationWithDetailsResponse struct {
	ID        uuid.UUID      `json:"id"`
	Name      string         `json:"name"`
	Address   string         `json:"address"`
	Latitude  float64        `json:"latitude"`
	Longitude float64        `json:"longitude"`
	Ports     []PortResponse `json:"ports"`
	CreatedAt time.Time      `json:"created_at"`
}

func NewStationWithDetailsResponse(
	station domain.ChargingStationDetails,
) StationWithDetailsResponse {
	ports := make([]PortResponse, 0, len(station.Ports))

	for _, port := range station.Ports {
		ports = append(ports, NewPortResponse(port))
	}

	return StationWithDetailsResponse{
		ID:        station.ID,
		Name:      station.Name,
		Address:   station.Address,
		Latitude:  station.Latitude,
		Longitude: station.Longitude,
		Ports:     ports,
		CreatedAt: station.CreatedAt,
	}
}
