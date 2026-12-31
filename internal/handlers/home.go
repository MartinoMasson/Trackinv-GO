package handlers

import (
	"log/slog"
	"net/http"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/auth"
	"trackinv.com/internal/views/components/landing"
)

func HomeHandler(queries *sqlc.Queries, googleClientID string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		content := landing.DefaultHomeContent()

		planes := []landing.Plan{}
		estaLogueado := auth.EstaAutenticado(r, queries)

		err := landing.Home(
			content,
			planes,
			estaLogueado,
			googleClientID,
		).Render(r.Context(), w)

		if err != nil {
			slog.Error("error renderizando landing", "err", err)
		}
	}
}
