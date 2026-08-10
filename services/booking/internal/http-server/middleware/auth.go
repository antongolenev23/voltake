package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	appjwt "github.com/antongolenev23/voltake-services/pkg/jwt"
	"github.com/antongolenev23/voltake-services/pkg/logger"
	"github.com/antongolenev23/voltake-services/services/booking/internal/http-server/httputil"
)

var ErrClaimsNotFound = errors.New("claims not found")

type contextKey string

const ClaimsKey contextKey = "claims"

func Auth(secret string, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			const op = "middleware.Auth"

			log = logger.WithRequestContext(r.Context(), log, op)

			authHeader := r.Header.Get("Authorization")

			if authHeader == "" {
				httputil.WriteJSONError(w, "missing authorization header", http.StatusUnauthorized, log)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")

			if tokenString == authHeader {
				httputil.WriteJSONError(w, "invalid authorization format", http.StatusUnauthorized, log)
				return
			}

			claims := &appjwt.Claims{}

			token, err := jwt.ParseWithClaims(
				tokenString,
				claims,
				func(token *jwt.Token) (any, error) {
					if token.Method != jwt.SigningMethodHS256 {
						return nil, jwt.ErrSignatureInvalid
					}

					return []byte(secret), nil
				},
			)

			if err != nil || !token.Valid {
				httputil.WriteJSONError(w, "unauthorized", http.StatusUnauthorized, log)
				return
			}

			ctx := context.WithValue(
				r.Context(),
				ClaimsKey,
				claims,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetClaims(ctx context.Context) (*appjwt.Claims, error) {
	claims, ok := ctx.Value(ClaimsKey).(*appjwt.Claims)

	if !ok {
		return nil, ErrClaimsNotFound
	}

	return claims, nil
}

func IsAdmin(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			const op = "middleware.IsAdmin"

			log = logger.WithRequestContext(r.Context(), log, op)

			claims, err := GetClaims(r.Context())

			if err != nil {
				log.Error("failed to get claims",
					slog.String("error", err.Error()),
				)

				httputil.WriteJSONError(
					w,
					"unauthorized",
					http.StatusUnauthorized,
					log,
				)
				return
			}

			if !claims.IsAdmin {
				log.Warn("access denied: user is not admin")

				httputil.WriteJSONError(
					w,
					"forbidden",
					http.StatusForbidden,
					log,
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
