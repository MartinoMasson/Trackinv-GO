package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/auth"
	"trackinv.com/internal/services"
	views "trackinv.com/internal/views/realizados"
)

func RealizadosHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		q := r.URL.Query()
		ticker := strings.TrimSpace(q.Get("ticker"))
		fechaDesdeRaw := strings.TrimSpace(q.Get("fecha_desde"))
		fechaHastaRaw := strings.TrimSpace(q.Get("fecha_hasta"))
		page, _ := strconv.Atoi(strings.TrimSpace(q.Get("page")))
		if page < 1 {
			page = 1
		}

		var filter services.RealizadosFilter
		filter.Ticker = ticker
		if fechaDesdeRaw != "" {
			if t, err := time.ParseInLocation("2006-01-02", fechaDesdeRaw, time.Local); err == nil {
				filter.FechaDesde = &t
			}
		}
		if fechaHastaRaw != "" {
			if t, err := time.ParseInLocation("2006-01-02", fechaHastaRaw, time.Local); err == nil {
				next := t.AddDate(0, 0, 1)
				filter.FechaHasta = &next
			}
		}

		ops, err := queries.GetAllOperationsByUser(r.Context(), user.ID)
		if err != nil {
			slog.Error("error obteniendo operaciones para realizados", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener operaciones realizadas", http.StatusInternalServerError)
			return
		}

		summary := services.ComputeRealizados(ops, filter)
		data := views.BuildPageData(user.Name, user.Email, ticker, fechaDesdeRaw, fechaHastaRaw, summary, page, 25)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Header.Get("HX-Request") == "true" {
			err = views.RealizadosTablePartial(data, true).Render(r.Context(), w)
		} else {
			err = views.RealizadosPage(data).Render(r.Context(), w)
		}
		if err != nil {
			slog.Error("error renderizando realizados", "err", err)
		}
	}
}
