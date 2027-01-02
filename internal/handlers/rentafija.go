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
	views "trackinv.com/internal/views/rentafija"
)

func RentaFijaHandler(queries *sqlc.Queries, provider marketdata.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		q := r.URL.Query()
		moneda := q.Get("moneda")
		editTicker := strings.ToUpper(strings.TrimSpace(q.Get("edit")))

		ops, err := queries.GetRentaFijaOperaciones(r.Context(), user.ID)
		if err != nil {
			slog.Error("error obteniendo operaciones de renta fija", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener renta fija", http.StatusInternalServerError)
			return
		}

		metas, err := queries.GetRentaFijaMetaByUser(r.Context(), user.ID)
		if err != nil {
			slog.Error("error obteniendo metadata de renta fija", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener metadata de renta fija", http.StatusInternalServerError)
			return
		}

		pagos, err := queries.GetPagosRentaFijaByUser(r.Context(), user.ID)
		if err != nil {
			slog.Error("error obteniendo pagos de renta fija", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener cronograma de pagos", http.StatusInternalServerError)
			return
		}

		now := time.Now()
		summary, err := services.BuildRentaFijaSummary(r.Context(), ops, metas, pagos, userMarketProvider(r, provider), moneda, now)
		if err != nil {
			slog.Error("error calculando resumen de renta fija", "user_id", user.ID, "err", err)
			http.Error(w, "Error al calcular renta fija", http.StatusInternalServerError)
			return
		}

		data := views.BuildPageData(
			user.Name,
			user.Email,
			summary,
			editTicker,
			strings.TrimSpace(q.Get("error")),
			strings.TrimSpace(q.Get("ok")),
			now,
		)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := views.RentaFijaPage(data).Render(r.Context(), w); err != nil {
			slog.Error("error renderizando renta fija", "err", err)
		}
	}
}

func AddRentaFijaPagoHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		ticker := strings.ToUpper(strings.TrimSpace(r.PathValue("ticker")))
		if ticker == "" {
			http.Redirect(w, r, "/renta", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Redirect(w, r, "/renta?edit="+ticker+"&error="+url.QueryEscape("Formulario inválido."), http.StatusSeeOther)
			return
		}

		fecha, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(r.FormValue("fecha")), time.Local)
		if err != nil {
			http.Redirect(w, r, "/renta?edit="+ticker+"&error="+url.QueryEscape("Fecha inválida."), http.StatusSeeOther)
			return
		}
		renta, err := parsePositiveFloat(r.FormValue("renta"), true)
		if err != nil {
			http.Redirect(w, r, "/renta?edit="+ticker+"&error="+url.QueryEscape("Renta inválida."), http.StatusSeeOther)
			return
		}
		amort, err := parsePositiveFloat(r.FormValue("amortizacion"), true)
		if err != nil {
			http.Redirect(w, r, "/renta?edit="+ticker+"&error="+url.QueryEscape("Amortización inválida."), http.StatusSeeOther)
			return
		}
		if renta == 0 && amort == 0 {
			http.Redirect(w, r, "/renta?edit="+ticker+"&error="+url.QueryEscape("Ingresá renta o amortización mayor a 0."), http.StatusSeeOther)
			return
		}

		moneda := strings.ToUpper(strings.TrimSpace(r.FormValue("moneda")))
		if moneda != "ARS" && moneda != "USD" && moneda != "USDT" {
			moneda = "USD"
		}

		// Asegura registro padre en renta_fija (FK requerida por pagos_renta_fija)
		if err := queries.UpsertRentaFijaMeta(r.Context(), sqlc.UpsertRentaFijaMetaParams{
			UserID:      user.ID,
			Ticker:      ticker,
			Vencimiento: fecha,
			FechaInicio: time.Now(),
			FechaFin:    fecha,
			Frecuencia:  "Semestral",
		}); err != nil {
			slog.Error("error asegurando renta_fija padre", "ticker", ticker, "err", err)
			http.Redirect(w, r, "/renta?edit="+ticker+"&error="+url.QueryEscape("No se pudo registrar el bono."), http.StatusSeeOther)
			return
		}

		if _, err := queries.CreatePagoRentaFija(r.Context(), sqlc.CreatePagoRentaFijaParams{
			UserID:          user.ID,
			RentaFijaTicker: ticker,
			Fecha:           fecha,
			Renta:           strconv.FormatFloat(renta, 'f', 4, 64),
			Amortizacion:    strconv.FormatFloat(amort, 'f', 4, 64),
			Moneda:          moneda,
		}); err != nil {
			slog.Error("error creando pago renta fija", "ticker", ticker, "err", err)
			http.Redirect(w, r, "/renta?edit="+ticker+"&error="+url.QueryEscape("No se pudo guardar el pago."), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/renta?edit="+ticker+"&ok="+url.QueryEscape("Pago agregado al cronograma."), http.StatusSeeOther)
	}
}

func DeleteRentaFijaPagoHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		id, err := strconv.Atoi(r.PathValue("id"))
		ticker := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("ticker")))
		if err != nil || id <= 0 {
			http.Redirect(w, r, "/renta", http.StatusSeeOther)
			return
		}
		if _, err := queries.DeletePagoRentaFija(r.Context(), sqlc.DeletePagoRentaFijaParams{
			ID:     int32(id),
			UserID: user.ID,
		}); err != nil {
			slog.Error("error eliminando pago renta fija", "id", id, "err", err)
		}
		target := "/renta?ok=" + url.QueryEscape("Pago eliminado.")
		if ticker != "" {
			target = "/renta?edit=" + ticker + "&ok=" + url.QueryEscape("Pago eliminado.")
		}
		http.Redirect(w, r, target, http.StatusSeeOther)
	}
}
