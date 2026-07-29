package rabbitmq

import (
	"time"

	"github.com/google/uuid"
)

type BookingCreatedPayload struct {
	BookingID uuid.UUID `json:"booking_id"`
	Email     string    `json:"email"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}
