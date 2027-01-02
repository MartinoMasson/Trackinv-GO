package handlers

import (
	"log/slog"
	"net/http"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/auth"
	"trackinv.com/internal/marketdata"
	"trackinv.com/internal/services"
	views "trackinv.com/internal/views/acciones"
)

func AccionesHandler(queries *sqlc.Queries, provider marketdata.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		q := r.URL.Query()
		opts := services.NormalizeAccionesOptions(services.AccionesOptions{
			Currency: q.Get("currency"),
			Search:   q.Get("q"),
			SortBy:   q.Get("sort"),
			SortDir:  q.Get("dir"),
		})

		ops, err := queries.GetAccionesOperaciones(r.Context(), user.ID)
		if err != nil {
			slog.Error("error obteniendo operaciones de acciones", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener las acciones", http.StatusInternalServerError)
			return
		}

		summary, err := services.BuildAccionesSummary(r.Context(), ops, userMarketProvider(r, provider), opts)
		if err != nil {
			slog.Error("error calculando resumen de acciones", "user_id", user.ID, "err", err)
			http.Error(w, "Error al calcular la cartera de acciones", http.StatusInternalServerError)
			return
		}

		data := views.BuildPageData(user.Name, user.Email, summary, opts, time.Now())

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Header.Get("HX-Request") == "true" {
			err = views.AccionesTablePartial(data, true).Render(r.Context(), w)
		} else {
			err = views.AccionesPage(data).Render(r.Context(), w)
		}
		if err != nil {
			slog.Error("error renderizando vista de acciones", "err", err)
		}
	}
}
