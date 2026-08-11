package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestChargingStation_Validate(t *testing.T) {
	validOwnerID := uuid.New()

	tests := []struct {
		name    string
		station ChargingStation
		wantErr error
	}{
		{
			name: "valid station",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  50.1109,
				Longitude: 8.6821,
			},
			wantErr: nil,
		},
		{
			name: "empty name",
			station: ChargingStation{
				Name:      "",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  50.1109,
				Longitude: 8.6821,
			},
			wantErr: ErrStationNameEmpty,
		},
		{
			name: "nil owner ID",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   uuid.Nil,
				Address:   "Main Street 1",
				Latitude:  50.1109,
				Longitude: 8.6821,
			},
			wantErr: ErrInvalidOwnerID,
		},
		{
			name: "empty address",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "",
				Latitude:  50.1109,
				Longitude: 8.6821,
			},
			wantErr: ErrStationAddressEmpty,
		},
		{
			name: "latitude below minimum",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  -90.1,
				Longitude: 8.6821,
			},
			wantErr: ErrInvalidLatitude,
		},
		{
			name: "latitude at minimum",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  -90,
				Longitude: 8.6821,
			},
			wantErr: nil,
		},
		{
			name: "latitude at maximum",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  90,
				Longitude: 8.6821,
			},
			wantErr: nil,
		},
		{
			name: "latitude above maximum",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  90.1,
				Longitude: 8.6821,
			},
			wantErr: ErrInvalidLatitude,
		},
		{
			name: "longitude below minimum",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  50.1109,
				Longitude: -180.1,
			},
			wantErr: ErrInvalidLongitude,
		},
		{
			name: "longitude at minimum",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  50.1109,
				Longitude: -180,
			},
			wantErr: nil,
		},
		{
			name: "longitude at maximum",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  50.1109,
				Longitude: 180,
			},
			wantErr: nil,
		},
		{
			name: "longitude above maximum",
			station: ChargingStation{
				Name:      "Station 1",
				OwnerID:   validOwnerID,
				Address:   "Main Street 1",
				Latitude:  50.1109,
				Longitude: 180.1,
			},
			wantErr: ErrInvalidLongitude,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.station.Validate()

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
