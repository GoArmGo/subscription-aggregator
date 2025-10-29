package router

import (
	"log/slog"
	"net/http"

	_ "github.com/GoArmGo/subscription-aggregator/api/swagger"
	"github.com/GoArmGo/subscription-aggregator/internal/app"
	"github.com/GoArmGo/subscription-aggregator/internal/infrastructure/http/handler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(subService app.SubscriptionService) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	subHandler := handler.NewSubscriptionHandler(subService)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/subscriptions", func(r chi.Router) {
			r.Post("/", subHandler.CreateSubscription)
			r.Get("/", subHandler.ListSubscriptions)

			r.Get("/total-cost", subHandler.CalculateTotalCost)

			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", subHandler.GetSubscription)
				r.Put("/", subHandler.UpdateSubscription)
				r.Delete("/", subHandler.DeleteSubscription)
			})
		})
	})

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	slog.Info("Router initialized successfully.")
	return r
}
