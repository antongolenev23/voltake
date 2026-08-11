package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBooking_Validate(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Minute)

	minDuration := 30 * time.Minute
	maxDuration := 4 * time.Hour

	tests := []struct {
		name    string
		booking Booking
		wantErr error
	}{
		{
			name: "valid booking",
			booking: Booking{
				StartTime: now.Add(1 * time.Hour),
				EndTime:   now.Add(2 * time.Hour),
			},
			wantErr: nil,
		},
		{
			name: "end time before start time",
			booking: Booking{
				StartTime: now.Add(2 * time.Hour),
				EndTime:   now.Add(1 * time.Hour),
			},
			wantErr: ErrInvalidBookingPeriod,
		},
		{
			name: "end time equals start time",
			booking: Booking{
				StartTime: now.Add(1 * time.Hour),
				EndTime:   now.Add(1 * time.Hour),
			},
			wantErr: ErrInvalidBookingPeriod,
		},
		{
			name: "start time is in the past",
			booking: Booking{
				StartTime: now.Add(-1 * time.Hour),
				EndTime:   now.Add(1 * time.Hour),
			},
			wantErr: ErrBookingInPast,
		},
		{
			name: "start time has seconds",
			booking: Booking{
				StartTime: now.Add(1*time.Hour + 1*time.Second),
				EndTime:   now.Add(2 * time.Hour),
			},
			wantErr: ErrInvalidBookingTime,
		},
		{
			name: "start time has nanoseconds",
			booking: Booking{
				StartTime: now.Add(1*time.Hour + 1*time.Nanosecond),
				EndTime:   now.Add(2 * time.Hour),
			},
			wantErr: ErrInvalidBookingTime,
		},
		{
			name: "end time has seconds",
			booking: Booking{
				StartTime: now.Add(1 * time.Hour),
				EndTime:   now.Add(2*time.Hour + 1*time.Second),
			},
			wantErr: ErrInvalidBookingTime,
		},
		{
			name: "end time has nanoseconds",
			booking: Booking{
				StartTime: now.Add(1 * time.Hour),
				EndTime:   now.Add(2*time.Hour + 1*time.Nanosecond),
			},
			wantErr: ErrInvalidBookingTime,
		},
		{
			name: "duration equals minimum",
			booking: Booking{
				StartTime: now.Add(1 * time.Hour),
				EndTime:   now.Add(1*time.Hour + minDuration),
			},
			wantErr: nil,
		},
		{
			name: "duration is less than minimum",
			booking: Booking{
				StartTime: now.Add(1 * time.Hour),
				EndTime:   now.Add(1*time.Hour + minDuration - time.Minute),
			},
			wantErr: ErrBookingTooShort,
		},
		{
			name: "duration equals maximum",
			booking: Booking{
				StartTime: now.Add(1 * time.Hour),
				EndTime:   now.Add(1*time.Hour + maxDuration),
			},
			wantErr: nil,
		},
		{
			name: "duration is greater than maximum",
			booking: Booking{
				StartTime: now.Add(1 * time.Hour),
				EndTime:   now.Add(1*time.Hour + maxDuration + time.Minute),
			},
			wantErr: ErrBookingTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.booking.Validate(minDuration, maxDuration)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
