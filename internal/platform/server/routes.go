package server

import (
	"net/http"

	categoryhandler "comunicaciones/internal/modules/category/handler"
	userhandler "comunicaciones/internal/modules/user/handler"

	"github.com/jackc/pgx/v5/pgxpool"
)

func registerRoutes(mux *http.ServeMux, pool *pgxpool.Pool, uh *userhandler.Handler, ch *categoryhandler.Handler) {

	// ── health ────────────────────────────────────────────────────────────────
	mux.HandleFunc("GET /health/live", handleLive)
	mux.HandleFunc("GET /health/ready", handleReady(pool))

	// ── api v1 group ──────────────────────────────────────────────────────────
	api := http.NewServeMux()

	// users
	api.HandleFunc("GET    /users", uh.List)
	api.HandleFunc("GET    /users/{id}", uh.Get)
	api.HandleFunc("POST   /users", uh.Create)
	api.HandleFunc("PATCH  /users/{id}", uh.Update)

	// categories
	api.HandleFunc("GET    /categories", ch.List)
	api.HandleFunc("GET    /categories/{id}", ch.Get)
	api.HandleFunc("POST   /categories", ch.Create)
	api.HandleFunc("PATCH  /categories/{id}", ch.Update)

	// Mount the API v1 sub-router with the prefix "/api/v1/"
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", api))
}
