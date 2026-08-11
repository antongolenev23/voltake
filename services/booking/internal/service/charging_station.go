package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/antongolenev23/voltake-services/services/booking/internal/domain"
)

func (s *Service) GetStations(
	ctx context.Context,
	filter domain.StationFilter,
) ([]domain.ChargingStation, error) {
	const op = "service.GetStations"

	stations, err := s.stationsRepository.GetStations(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return stations, nil
}

func (s *Service) GetStation(
	ctx context.Context,
	id uuid.UUID,
) (domain.ChargingStationDetails, error) {
	const op = "service.GetStation"

	station, err := s.stationsRepository.GetStation(ctx, id)
	if err != nil {
		return domain.ChargingStationDetails{}, fmt.Errorf("%s: %w", op, err)
	}

	return station, nil
}

func (s *Service) CreateStation(
	ctx context.Context,
	station domain.ChargingStation,
) (domain.ChargingStation, error) {
	const op = "service.CreateStation"

	var createdStation domain.ChargingStation

	err := station.Validate()
	if err != nil {
		return createdStation, fmt.Errorf("%s: %w", op, err)
	}

	createdStation, err = s.stationsRepository.CreateStation(ctx, station)
	if err != nil {
		return createdStation, fmt.Errorf("%s: %w", op, err)
	}

	return createdStation, nil
}

func (s *Service) UpdateStation(
	ctx context.Context,
	station domain.ChargingStation,
) (domain.ChargingStation, error) {
	const op = "service.UpdateStation"

	var updatedStation domain.ChargingStation

	err := station.Validate()
	if err != nil {
		return updatedStation, fmt.Errorf("%s: %w", op, err)
	}

	updatedStation, err = s.stationsRepository.UpdateStation(ctx, station)

	if err != nil {
		return updatedStation, fmt.Errorf("%s: %w", op, err)
	}

	return updatedStation, nil
}

func (s *Service) DeleteStation(
	ctx context.Context,
	id uuid.UUID,
	ownerID uuid.UUID,
) error {
	const op = "service.DeleteStation"

	err := s.stationsRepository.DeleteStation(ctx, id, ownerID)

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
