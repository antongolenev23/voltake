package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/antongolenev23/voltake-services/services/booking/internal/outbox"
)

func (p *Postgres) ExpireUnclaimedBookings(
	ctx context.Context,
	timeout time.Duration,
) (int64, error) {

	query := `
		UPDATE bookings
		SET status = 'expired'
		WHERE status = 'booked'
		AND start_time + $1 < NOW()
	`

	tag, err := p.db.Exec(
		ctx,
		query,
		timeout,
	)

	if err != nil {
		return 0, err
	}

	return tag.RowsAffected(), nil
}

func (p *Postgres) CompleteActiveBookings(
	ctx context.Context,
) (int64, error) {

	query := `
		UPDATE bookings
		SET status = 'completed'
		WHERE status = 'active'
		AND reserved_until < NOW()
	`

	tag, err := p.db.Exec(ctx, query)
	if err != nil {
		return 0, err
	}

	return tag.RowsAffected(), nil
}

func (p *Postgres) GetPendingEvents(
	ctx context.Context,
	limit int,
) ([]outbox.Event, error) {
	const op = "postgres.GetPendingEvents"

	rows, err := p.db.Query(ctx, `
		SELECT
			id,
			aggregate_type,
			aggregate_id,
			event_type,
			payload,
			created_at
		FROM outbox_events
		WHERE processed_at IS NULL
		ORDER BY created_at
		FOR UPDATE SKIP LOCKED
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	events := make([]outbox.Event, 0, limit)

	for rows.Next() {
		var event outbox.Event

		if err := rows.Scan(
			&event.ID,
			&event.AggregateType,
			&event.AggregateID,
			&event.EventType,
			&event.Payload,
			&event.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows: %w", op, err)
	}

	return events, nil
}

func (p *Postgres) MarkProcessed(
	ctx context.Context,
	id uuid.UUID,
) error {
	const op = "postgres.MarkProcessed"

	tag, err := p.db.Exec(ctx, `
		UPDATE outbox_events
		SET processed_at = NOW()
		WHERE id = $1
		  AND processed_at IS NULL
	`, id)

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%s: event not found or already processed", op)
	}

	return nil
}
