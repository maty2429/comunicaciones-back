package server

import (
	"context"
	"net/http"

	categoryapp  "comunicaciones/internal/modules/category/app"
	categoryhandler "comunicaciones/internal/modules/category/handler"
	categoryrepo "comunicaciones/internal/modules/category/repository"
	userapp     "comunicaciones/internal/modules/user/app"
	userhandler "comunicaciones/internal/modules/user/handler"
	userrepo    "comunicaciones/internal/modules/user/repository"
	"comunicaciones/internal/platform/httputil"
	"comunicaciones/internal/platform/middleware"
	"comunicaciones/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

func New(pool *pgxpool.Pool) http.Handler {
	q := store.New(pool)

	// ── módulo user ───────────────────────────────────────
	userRepo    := userrepo.New(q)
	userUC      := userapp.New(userRepo)
	userHandler := userhandler.NewHandler(userUC)

	// ── módulo category ───────────────────────────────────
	categoryRepo    := categoryrepo.New(q)
	categoryUC      := categoryapp.New(categoryRepo)
	categoryHandler := categoryhandler.NewHandler(categoryUC)

	mux := http.NewServeMux()
	registerRoutes(mux, pool, userHandler, categoryHandler)

	return middleware.Chain(mux,
		middleware.RequestID,
		middleware.Logger,
	)
}

// ── health handlers ───────────────────────────────────────

func handleLive(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "up"})
}

func handleReady(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(context.Background()); err != nil {
			httputil.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "not ready",
				"db":     err.Error(),
			})
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready", "db": "up"})
	}
}
