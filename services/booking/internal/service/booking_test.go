package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/antongolenev23/voltake-services/services/booking/internal/config"
	"github.com/antongolenev23/voltake-services/services/booking/internal/domain"
	"github.com/antongolenev23/voltake-services/services/booking/internal/service/mocks"
)

func TestService_CreateBooking(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Minute)

	cfg := &config.ConfigDomainRules{
		Booking: config.BookingConfig{
			MinDuration: 30 * time.Minute,
			MaxDuration: 4 * time.Hour,
			Buffer:      10 * time.Minute,
		},
	}

	userID := uuid.New()
	portID := uuid.New()
	email := "user@example.com"

	t.Run("success", func(t *testing.T) {
		repo := mocks.NewMockBookingRepository(t)

		booking := domain.Booking{
			UserID:    userID,
			PortID:    portID,
			StartTime: now.Add(1 * time.Hour),
			EndTime:   now.Add(2 * time.Hour),
		}

		created := domain.Booking{
			ID:            uuid.New(),
			UserID:        userID,
			PortID:        portID,
			StartTime:     booking.StartTime,
			EndTime:       booking.EndTime,
			ReservedUntil: booking.EndTime.Add(cfg.Booking.Buffer),
		}

		expectedBooking := booking
		expectedBooking.ReservedUntil = booking.EndTime.Add(cfg.Booking.Buffer)

		repo.EXPECT().
			CreateBooking(
				mock.Anything,
				expectedBooking,
				email,
			).
			Return(created, nil)

		service := New(
			nil,
			nil,
			repo,
			cfg,
		)

		result, err := service.CreateBooking(
			context.Background(),
			booking,
			email,
		)

		require.NoError(t, err)
		require.Equal(t, created, result)
	})

	t.Run("validation error", func(t *testing.T) {
		repo := mocks.NewMockBookingRepository(t)

		booking := domain.Booking{
			UserID:    userID,
			PortID:    portID,
			StartTime: now.Add(1 * time.Hour),
			EndTime:   now.Add(1 * time.Hour),
		}

		service := New(
			nil,
			nil,
			repo,
			cfg,
		)

		result, err := service.CreateBooking(
			context.Background(),
			booking,
			email,
		)

		require.ErrorIs(t, err, domain.ErrInvalidBookingPeriod)
		require.Equal(t, domain.Booking{}, result)
	})

	t.Run("repository error", func(t *testing.T) {
		repo := mocks.NewMockBookingRepository(t)

		booking := domain.Booking{
			UserID:    userID,
			PortID:    portID,
			StartTime: now.Add(1 * time.Hour),
			EndTime:   now.Add(2 * time.Hour),
		}

		repositoryErr := errors.New("database error")

		expectedBooking := booking
		expectedBooking.ReservedUntil = booking.EndTime.Add(cfg.Booking.Buffer)

		repo.EXPECT().
			CreateBooking(
				mock.Anything,
				expectedBooking,
				email,
			).
			Return(domain.Booking{}, repositoryErr)

		service := New(
			nil,
			nil,
			repo,
			cfg,
		)

		result, err := service.CreateBooking(
			context.Background(),
			booking,
			email,
		)

		require.ErrorIs(t, err, repositoryErr)
		require.Equal(t, domain.Booking{}, result)
	})
}
