package httputil

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteJSONError(
	w http.ResponseWriter,
	message string,
	status int,
	log *slog.Logger,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(ErrorResponse{
		Error: message,
	}); err != nil {
		log.Error("failed to write error response",
			slog.String("error", err.Error()),
		)
	}
}
