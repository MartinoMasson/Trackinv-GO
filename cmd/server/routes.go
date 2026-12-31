package main

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/auth"
	"trackinv.com/internal/config"
	"trackinv.com/internal/handlers"
)

func newRouter(db *sql.DB, queries *sqlc.Queries, cfg config.Config) http.Handler {
	mux := http.NewServeMux()

	// Estáticos
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Healthcheck
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "db unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Landing pública
	mux.HandleFunc(
		"GET /{$}",
		handlers.HomeHandler(queries, cfg.GoogleClientID),
	)
	mux.HandleFunc("GET /about", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "about.html")
	})

	mux.HandleFunc("POST /auth/login", handlers.ProcessLoginHandler(queries, cfg.IsProd))
	mux.HandleFunc("POST /auth/logingoogle", handlers.ProcessLoginGoogleHandler(queries, cfg.GoogleClientID, cfg.IsProd))
	mux.HandleFunc("POST /auth/signup", handlers.ProcessSignupHandler(queries, cfg.IsProd))
	mux.HandleFunc("POST /auth/logout", handlers.LogoutHandler(queries, cfg.IsProd))
	// 	mux.HandleFunc("POST /auth/reenviar-verificacion",handlers.ReenviarVerificacionHandler(queries),

	// Protegidas (usuario logueado)
	// protect := func(h http.HandlerFunc) http.Handler {
	// 	return auth.RequireAuth(queries, h)
	// }
	// mux.Handle("GET /", protect(handlers.IndexPageHandler(queries)))
	// mux.Handle("GET /operaciones", protect(handlers.ListOperationsHandler(queries)))
	_ = auth.RequireAuth // quitá esta línea cuando descomentes las protegidas

	return mux
}
