package subscription

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"

	"online-subscriptions-service/internal/subscription/handler"
	"online-subscriptions-service/internal/subscription/repository"
	"online-subscriptions-service/internal/subscription/service"
)

// NewSubrouter creates a new chi router with all subscription endpoints
func NewSubrouter(pool *pgxpool.Pool, log zerolog.Logger) chi.Router {
	// Initialize layers
	repo := repository.New(pool, log)
	svc := service.New(repo, log)
	h := handler.New(svc, log)

	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	// Custom logging middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Info().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Str("remote_addr", r.RemoteAddr).
				Msg("incoming request")
			next.ServeHTTP(w, r)
		})
	})

	// Routes
	r.Route("/subscriptions", func(r chi.Router) {
		r.Post("/", h.Create)                // Create
		r.Get("/", h.List)                   // List (by user_id)
		r.Get("/total-cost", h.GetTotalCost) // Aggregate total cost
		r.Get("/{id}", h.GetByID)            // Read
		r.Put("/{id}", h.Update)             // Update
		r.Delete("/{id}", h.Delete)          // Delete
	})

	return r
}

