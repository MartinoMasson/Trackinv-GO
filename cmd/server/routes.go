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
	"trackinv.com/internal/marketdata/dolarapi"
	mockmarket "trackinv.com/internal/marketdata/mock"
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
	mux.HandleFunc("GET /{$}", handlers.HomeHandler(queries, cfg.GoogleClientID))
	mux.HandleFunc("GET /about", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "about.html")
	})

	// Autenticación
	mux.HandleFunc("POST /auth/login", handlers.ProcessLoginHandler(queries, cfg.IsProd))
	mux.HandleFunc("POST /auth/logingoogle", handlers.ProcessLoginGoogleHandler(queries, cfg.GoogleClientID, cfg.IsProd))
	mux.HandleFunc("POST /auth/signup", handlers.ProcessSignupHandler(queries, cfg.IsProd))
	mux.HandleFunc("POST /auth/logout", handlers.LogoutHandler(queries, cfg.IsProd))

	// Protegidas (usuario logueado)
	protect := func(h http.HandlerFunc) http.Handler {
		return auth.RequireAuth(queries, h)
	}
	marketProvider := dolarapi.NewClient(&mockmarket.Client{})

	// Dashboard y Liquidez
	mux.Handle("GET /dashboard", protect(handlers.DashboardHandler(queries, marketProvider)))
	mux.Handle("POST /dashboard/liquidez", protect(handlers.UpdateLiquidezHandler(queries)))

	// Operaciones (listado con filtros + CRUD)
	mux.Handle("GET /operaciones", protect(handlers.ListOperationsHandler(queries, marketProvider)))
	mux.Handle("POST /operaciones", protect(handlers.CreateOperationHandler(queries, marketProvider)))
	mux.Handle("POST /operaciones/{id}/editar", protect(handlers.UpdateOperationHandler(queries, marketProvider)))
	mux.Handle("POST /operaciones/{id}/eliminar", protect(handlers.DeleteOperationHandler(queries)))

	// Acciones / Cedears
	mux.Handle("GET /acciones", protect(handlers.AccionesHandler(queries, marketProvider)))

	// Renta Fija y cronograma de pagos
	mux.Handle("GET /renta", protect(handlers.RentaFijaHandler(queries, marketProvider)))
	mux.Handle("POST /renta/{ticker}/pagos", protect(handlers.AddRentaFijaPagoHandler(queries)))
	mux.Handle("POST /renta/pagos/{id}/eliminar", protect(handlers.DeleteRentaFijaPagoHandler(queries)))

	// Criptomoneda y Stablecoins
	mux.Handle("GET /cripto", protect(handlers.CriptoHandler(queries, marketProvider)))
	mux.Handle("POST /cripto/stablecoins", protect(handlers.UpsertStablecoinHandler(queries)))
	mux.Handle("POST /cripto/stablecoins/{ticker}/eliminar", protect(handlers.DeleteStablecoinHandler(queries)))

	// Depósitos y retiros
	mux.Handle("GET /depositos", protect(handlers.DepositosHandler(queries, marketProvider)))
	mux.Handle("POST /depositos", protect(handlers.CreateDepositoHandler(queries, marketProvider)))
	mux.Handle("POST /depositos/{id}/eliminar", protect(handlers.DeleteDepositoHandler(queries)))

	// Operaciones realizadas
	mux.Handle("GET /realizados", protect(handlers.RealizadosHandler(queries)))

	// Cuenta: perfil y contraseña
	mux.Handle("GET /perfil", protect(handlers.PerfilHandler(queries)))
	mux.Handle("POST /perfil", protect(handlers.UpdatePerfilHandler(queries)))
	mux.Handle("POST /perfil/eliminar", protect(handlers.DeleteAccountHandler(queries, cfg.IsProd)))
	mux.Handle("GET /password", protect(handlers.PasswordPageHandler(queries)))
	mux.Handle("POST /password", protect(handlers.UpdatePasswordHandler(queries)))

	return mux
}
