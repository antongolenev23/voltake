package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/antongolenev23/voltake-services/services/booking/internal/domain"
	contextutil "github.com/antongolenev23/voltake-services/services/booking/internal/pkg"
	"github.com/antongolenev23/voltake-services/services/booking/internal/rabbitmq"
)

func (p *Postgres) CreateBooking(
	ctx context.Context,
	booking domain.Booking,
	email string,
) (domain.Booking, error) {
	const op = "postgres.CreateBooking"

	tx, err := p.db.Begin(ctx)
	if err != nil {
		return domain.Booking{}, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback(ctx)

	// is active check
	var isActive bool

	err = tx.QueryRow(ctx, `
		SELECT is_active
		FROM charging_ports
		WHERE id = $1
		FOR SHARE
	`, booking.PortID).Scan(&isActive)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrPortNotFound)
		}

		return domain.Booking{}, fmt.Errorf("%s: lock port: %w", op, err)
	}

	if !isActive {
		return domain.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrPortUnavailable)
	}

	//booking creating
	var result domain.Booking

	err = tx.QueryRow(ctx, `
		INSERT INTO bookings (
			user_id,
			port_id,
			start_time,
			end_time,
			reserved_until
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING
			id,
			user_id,
			port_id,
			start_time,
			end_time,
			reserved_until,
			status,
			created_at,
			updated_at
	`,
		booking.UserID,
		booking.PortID,
		booking.StartTime,
		booking.EndTime,
		booking.ReservedUntil,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.PortID,
		&result.StartTime,
		&result.EndTime,
		&result.ReservedUntil,
		&result.Status,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
			return domain.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrBookingConflict)
		}

		return domain.Booking{}, fmt.Errorf("%s: insert: %w", op, err)
	}

	// outbox event
	payload := rabbitmq.BookingCreatedPayload{
		BookingID: result.ID,
		Email:     email,
		StartTime: result.StartTime,
		EndTime:   result.EndTime,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return domain.Booking{}, fmt.Errorf("%s: marshal payload: %w", op, err)
	}

	requestID, err := contextutil.GetRequestID(ctx)
	if err != nil {
		return domain.Booking{}, fmt.Errorf("%s: request id: %w", op, err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events (
			aggregate_type,
			aggregate_id,
			event_type,
			payload,
			request_id
		)
		VALUES ($1, $2, $3, $4, $5)
	`,
		"booking",
		result.ID,
		"booking.created",
		payloadJSON,
		requestID,
	)

	if err != nil {
		return domain.Booking{}, fmt.Errorf("%s: insert outbox event: %w", op, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Booking{}, fmt.Errorf("%s: commit: %w", op, err)
	}

	return result, nil
}

func (p *Postgres) GetBookings(
	ctx context.Context,
	userID uuid.UUID,
	limit, offset int,
) ([]domain.Booking, error) {
	const op = "postgres.GetBookings"

	const query = `
		SELECT
			id,
			port_id,
			start_time,
			end_time,
			status,
			created_at,
			updated_at
		FROM bookings
		WHERE user_id = $1
		ORDER BY
			CASE status
				WHEN 'active' THEN 0
				WHEN 'booked' THEN 1
				ELSE 2
			END,
			CASE
				WHEN status IN ('active', 'booked') THEN start_time
			END ASC,
			CASE
				WHEN status NOT IN ('active', 'booked') THEN start_time
			END DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := p.db.Query(ctx, query, userID, limit, offset)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	defer rows.Close()

	bookings := make([]domain.Booking, 0)

	for rows.Next() {
		var booking domain.Booking

		err := rows.Scan(
			&booking.ID,
			&booking.PortID,
			&booking.StartTime,
			&booking.EndTime,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return bookings, nil
}

func (p *Postgres) GetBooking(
	ctx context.Context,
	userID uuid.UUID,
	bookingID uuid.UUID,
) (domain.BookingDetails, error) {
	const op = "postgres.GetBooking"

	const query = `
		SELECT
			b.id,
			b.port_id,
			b.start_time,
			b.end_time,
			b.status,
			b.created_at,
			b.updated_at,

			cp.id,
			cp.station_id,
			cp.connector_type,
			cp.power_kw,
			cp.is_active,
			cp.created_at,

			cs.id,
			cs.name,
			cs.address,
			cs.latitude,
			cs.longitude,
			cs.created_at

		FROM bookings b

		JOIN charging_ports cp
			ON cp.id = b.port_id

		JOIN charging_stations cs
			ON cs.id = cp.station_id

		WHERE b.id = $1
		AND b.user_id = $2
	`

	var booking domain.BookingDetails

	err := p.db.QueryRow(
		ctx,
		query,
		bookingID,
		userID,
	).Scan(
		&booking.ID,
		&booking.PortID,
		&booking.StartTime,
		&booking.EndTime,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,

		&booking.Port.ID,
		&booking.Port.StationID,
		&booking.Port.ConnectorType,
		&booking.Port.PowerKW,
		&booking.Port.IsActive,
		&booking.Port.CreatedAt,

		&booking.Station.ID,
		&booking.Station.Name,
		&booking.Station.Address,
		&booking.Station.Latitude,
		&booking.Station.Longitude,
		&booking.Station.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.BookingDetails{}, fmt.Errorf("%s: %w", op, domain.ErrBookingNotFound)
		}

		return domain.BookingDetails{}, fmt.Errorf("%s: %w", op, err)
	}

	return booking, nil
}

func (p *Postgres) CancelBooking(
	ctx context.Context,
	userID uuid.UUID,
	bookingID uuid.UUID,
) (domain.Booking, error) {
	const op = "postgres.CancelBooking"

	const query = `
		UPDATE bookings
		SET
			status = 'cancelled',
			updated_at = NOW()
		WHERE id = $1
		AND user_id = $2
		AND status = 'booked'
		RETURNING
			id,
			user_id,
			port_id,
			start_time,
			end_time,
			status,
			created_at,
			updated_at
	`

	var booking domain.Booking

	err := p.db.QueryRow(
		ctx,
		query,
		bookingID,
		userID,
	).Scan(
		&booking.ID,
		&booking.PortID,
		&booking.StartTime,
		&booking.EndTime,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Booking{}, fmt.Errorf("%s: %w", op, domain.ErrBookingCannotBeCancelled)
		}

		return domain.Booking{}, fmt.Errorf("%s: %w", op, err)
	}

	return booking, nil
}

func (p *Postgres) ConfirmBooking(
	ctx context.Context,
	bookingID uuid.UUID,
) error {
	const op = "postgres.ConfirmBooking"

	tx, err := p.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}

	defer tx.Rollback(ctx)

	var (
		status    domain.BookingStatus
		startTime time.Time
	)

	const selectQuery = `
		SELECT
			status,
			start_time
		FROM bookings
		WHERE id = $1
		FOR UPDATE
	`

	err = tx.QueryRow(
		ctx,
		selectQuery,
		bookingID,
	).Scan(
		&status,
		&startTime,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrBookingNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"%s: select booking: %w",
			op,
			err,
		)
	}

	switch status {
	case domain.BookingStatusCancelled:
		return domain.ErrBookingCancelled

	case domain.BookingStatusActive:
		return domain.ErrBookingAlreadyConfirmed
	}

	if time.Now().UTC().Before(startTime) {
		return domain.ErrBookingConfirmTooEarly
	}

	const updateQuery = `
		UPDATE bookings
		SET
			status = 'active',
			updated_at = NOW()
		WHERE id = $1
	`

	_, err = tx.Exec(
		ctx,
		updateQuery,
		bookingID,
	)

	if err != nil {
		return fmt.Errorf(
			"%s: update booking: %w",
			op,
			err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf(
			"%s: commit: %w",
			op,
			err,
		)
	}

	return nil
}
