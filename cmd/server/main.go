package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/config"
)

func main() {
	cfg := config.Load()

	// Logs en texto en desarrollo y en JSON en producción
	var logHandler slog.Handler = slog.NewTextHandler(os.Stdout, nil)
	if cfg.IsProd {
		logHandler = slog.NewJSONHandler(os.Stdout, nil)
	}
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	// Validaciones mínimas al arrancar (fail-fast)
	if cfg.DatabaseURL == "" {
		logger.Error("falta la variable de entorno DATABASE_URL")
		os.Exit(1)
	}
	if cfg.GoogleClientID == "" {
		logger.Warn("GOOGLE_CLIENT_ID no está configurada; el login con Google va a fallar")
	}

	// Conexión y pool de PostgreSQL
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		logger.Error("error abriendo conexión a la BD", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelPing()
	if err := db.PingContext(pingCtx); err != nil {
		logger.Error("no se pudo conectar a la BD", "err", err)
		os.Exit(1)
	}

	queries := sqlc.New(db)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      newRouter(db, queries, cfg),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Apagado ordenado (Ctrl+C / docker stop)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("servidor iniciado", "url", "http://localhost:"+cfg.Port, "prod", cfg.IsProd)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("error iniciando el servidor", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("apagando servidor...")

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("error apagando el servidor", "err", err)
	}
	logger.Info("servidor detenido correctamente")
}
