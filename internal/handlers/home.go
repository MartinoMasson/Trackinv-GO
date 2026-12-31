package handlers

import (
	"log/slog"
	"net/http"

	"trackinv.com/internal/views/components/landing"
)

func HomeHandler(googleClientID string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		content := landing.DefaultHomeContent()

		planes := []landing.Plan{}
		estaLogueado := false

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
