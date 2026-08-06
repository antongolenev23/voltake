package contextutil

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/antongolenev23/voltake-services/pkg/types"
)

func GetRequestID(ctx context.Context) (uuid.UUID, error) {
	requestID, ok := ctx.Value(types.RequestIDKey).(string)
	if !ok || requestID == "" {
		return uuid.Nil, errors.New("request id not found in context")
	}

	id, err := uuid.Parse(requestID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid request id: %w", err)
	}

	return id, nil
}
