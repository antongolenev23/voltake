package router

import (
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"

	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/antongolenev23/voltake-services/services/booking/internal/config"
	"github.com/antongolenev23/voltake-services/services/booking/internal/http-server/handler"
	appmiddleware "github.com/antongolenev23/voltake-services/services/booking/internal/http-server/middleware"
)

func New(h *handler.Handler, cfg *config.ConfigAPI) *chi.Mux {
	r := chi.NewRouter()

	r.Use(
		middleware.Recoverer,
		appmiddleware.RequestID(),
		appmiddleware.LoggerMiddleware(h.Log),
	)

	createSwaggerDocsEndpoint(r, cfg)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", h.Register)
		r.Post("/login", h.Login)
	})

	r.Route("/stations", func(r chi.Router) {
		r.Get("/{stationID}", h.GetStation)
		r.Get("/", h.GetStations)

		r.Route("/{stationID}/ports", func(r chi.Router) {
			r.Get("/{portID}/booking", h.GetPortFreeBookingSlots)

			r.With(appmiddleware.Auth(cfg.JWT.Secret, h.Log)).
				Post("/{portID}/booking", h.CreateBooking)

			r.Group(func(r chi.Router) {
				r.Use(appmiddleware.Auth(cfg.JWT.Secret, h.Log), appmiddleware.IsAdmin(h.Log))

				r.Post("/", h.CreatePort)
				r.Post("/{portID}/activate", h.ActivatePort)
				r.Post("/{portID}/deactivate", h.DeactivatePort)
				r.Delete("/{portID}", h.DeletePort)
			})
		})

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.Auth(cfg.JWT.Secret, h.Log), appmiddleware.IsAdmin(h.Log))

			r.Post("/", h.CreateStation)
			r.Put("/{stationID}", h.UpdateStation)
			r.Delete("/{stationID}", h.DeleteStation)
		})
	})

	r.Group(func(r chi.Router) {
		r.Use(appmiddleware.Auth(cfg.JWT.Secret, h.Log))

		r.Route("/users", func(r chi.Router) {
			r.Get("/me", h.GetMe)
		})

		r.Route("/bookings", func(r chi.Router) {
			r.Get("/", h.GetBookings)
			r.Get("/{bookingID}", h.GetBooking)
			r.Post("/{bookingID}/confirm", h.ConfirmBooking)
			r.Patch("/{bookingID}/cancel", h.CancelBooking)
		})
	})

	return r
}

func createSwaggerDocsEndpoint(r *chi.Mux, cfg *config.ConfigAPI) {
	if cfg.Env == "local" {
		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		))
	}
}
