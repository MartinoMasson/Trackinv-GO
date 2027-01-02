package handlers

import (
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/auth"
	"trackinv.com/internal/marketdata"
	"trackinv.com/internal/services"
	views "trackinv.com/internal/views/cripto"
)

func CriptoHandler(queries *sqlc.Queries, provider marketdata.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		q := r.URL.Query()
		opts := services.NormalizeCriptoOptions(services.CriptoOptions{
			Currency: q.Get("currency"),
			Search:   q.Get("q"),
			SortBy:   q.Get("sort"),
			SortDir:  q.Get("dir"),
		})

		ops, err := queries.GetCriptoOperaciones(r.Context(), user.ID)
		if err != nil {
			slog.Error("error obteniendo cripto", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener criptomonedas", http.StatusInternalServerError)
			return
		}

		stables, err := queries.GetStablecoinsByUser(r.Context(), user.ID)
		if err != nil {
			slog.Error("error obteniendo stablecoins", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener stablecoins", http.StatusInternalServerError)
			return
		}

		summary, err := services.BuildCriptoSummary(r.Context(), ops, stables, userMarketProvider(r, provider), opts)
		if err != nil {
			slog.Error("error calculando resumen cripto", "user_id", user.ID, "err", err)
			http.Error(w, "Error al calcular cartera cripto", http.StatusInternalServerError)
			return
		}

		data := views.BuildPageData(
			user.Name,
			user.Email,
			summary,
			opts,
			strings.TrimSpace(q.Get("error")),
			strings.TrimSpace(q.Get("ok")),
			time.Now(),
		)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Header.Get("HX-Request") == "true" {
			err = views.CriptoTablePartial(data, true).Render(r.Context(), w)
		} else {
			err = views.CriptoPage(data).Render(r.Context(), w)
		}
		if err != nil {
			slog.Error("error renderizando vista cripto", "err", err)
		}
	}
}

func UpsertStablecoinHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Redirect(w, r, "/cripto?error="+url.QueryEscape("Formulario inválido."), http.StatusSeeOther)
			return
		}

		ticker := strings.ToUpper(strings.TrimSpace(r.FormValue("ticker")))
		qty, err := parsePositiveFloat(r.FormValue("cantidad"), true)
		if ticker == "" || err != nil {
			http.Redirect(w, r, "/cripto?error="+url.QueryEscape("Ingresá un ticker y una cantidad válida."), http.StatusSeeOther)
			return
		}

		if err := queries.UpsertActivo(r.Context(), sqlc.UpsertActivoParams{
			Ticker:          ticker,
			Nombre:          ticker + " Stablecoin",
			RatioConversion: "1",
			Instrumento:     "Criptomonedas",
		}); err != nil {
			slog.Error("error asegurando activo stablecoin", "ticker", ticker, "err", err)
			http.Redirect(w, r, "/cripto?error="+url.QueryEscape("No se pudo guardar la stablecoin."), http.StatusSeeOther)
			return
		}

		if err := queries.UpsertStablecoin(r.Context(), sqlc.UpsertStablecoinParams{
			UserID:   user.ID,
			Ticker:   ticker,
			Cantidad: strconv.FormatFloat(qty, 'f', 8, 64),
		}); err != nil {
			slog.Error("error guardando stablecoin", "ticker", ticker, "err", err)
			http.Redirect(w, r, "/cripto?error="+url.QueryEscape("No se pudo guardar la stablecoin."), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/cripto?ok="+url.QueryEscape("Stablecoin "+ticker+" guardada."), http.StatusSeeOther)
	}
}

func DeleteStablecoinHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		ticker := strings.ToUpper(strings.TrimSpace(r.PathValue("ticker")))
		if ticker == "" {
			http.Redirect(w, r, "/cripto", http.StatusSeeOther)
			return
		}
		if _, err := queries.DeleteStablecoin(r.Context(), sqlc.DeleteStablecoinParams{
			UserID: user.ID,
			Ticker: ticker,
		}); err != nil {
			slog.Error("error eliminando stablecoin", "ticker", ticker, "err", err)
			http.Redirect(w, r, "/cripto?error="+url.QueryEscape("No se pudo eliminar la stablecoin."), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/cripto?ok="+url.QueryEscape("Stablecoin "+ticker+" eliminada."), http.StatusSeeOther)
	}
}
