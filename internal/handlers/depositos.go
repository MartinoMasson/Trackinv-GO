package handlers

import (
	"database/sql"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/auth"
	"trackinv.com/internal/marketdata"
	views "trackinv.com/internal/views/depositos"
)

const depositosPageSize = 12

func DepositosHandler(queries *sqlc.Queries, provider marketdata.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		q := r.URL.Query()
		fechaDesdeRaw := strings.TrimSpace(q.Get("fecha_desde"))
		fechaHastaRaw := strings.TrimSpace(q.Get("fecha_hasta"))
		page, _ := strconv.Atoi(strings.TrimSpace(q.Get("page")))
		if page < 1 {
			page = 1
		}

		params := sqlc.FilterDepositosParams{
			UserID:     user.ID,
			LimitRows:  depositosPageSize,
			OffsetRows: int32((page - 1) * depositosPageSize),
		}
		if fechaDesdeRaw != "" {
			if t, err := time.ParseInLocation("2006-01-02", fechaDesdeRaw, time.Local); err == nil {
				params.FechaDesde = sql.NullTime{Time: t, Valid: true}
			}
		}
		if fechaHastaRaw != "" {
			if t, err := time.ParseInLocation("2006-01-02", fechaHastaRaw, time.Local); err == nil {
				params.FechaHasta = sql.NullTime{Time: t.AddDate(0, 0, 1), Valid: true}
			}
		}

		rows, err := queries.FilterDepositos(r.Context(), params)
		if err != nil {
			slog.Error("error consultando depósitos", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener depósitos", http.StatusInternalServerError)
			return
		}

		totales, err := queries.GetDepositosTotales(r.Context(), user.ID)
		if err != nil {
			slog.Error("error obteniendo totales de depósitos", "user_id", user.ID, "err", err)
			http.Error(w, "Error al obtener totales", http.StatusInternalServerError)
			return
		}

		effectiveProvider := userMarketProvider(r, provider)
		usdRate := 1450.0
		if effectiveProvider != nil {
			if rate, err := effectiveProvider.GetUSDRate(r.Context()); err == nil && rate > 0 {
				usdRate = rate
			}
		}

		data := views.BuildPageData(
			user.Name,
			user.Email,
			usdRate,
			fechaDesdeRaw,
			fechaHastaRaw,
			strings.TrimSpace(q.Get("error")),
			strings.TrimSpace(q.Get("ok")),
			totales,
			rows,
			page,
			depositosPageSize,
			time.Now(),
		)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Header.Get("HX-Request") == "true" {
			err = views.DepositosTablePartial(data).Render(r.Context(), w)
		} else {
			err = views.DepositosPage(data).Render(r.Context(), w)
		}
		if err != nil {
			slog.Error("error renderizando depósitos", "err", err)
		}
	}
}

func CreateDepositoHandler(queries *sqlc.Queries, provider marketdata.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Redirect(w, r, "/depositos?error="+url.QueryEscape("Error leyendo el formulario."), http.StatusSeeOther)
			return
		}

		mesRaw := strings.TrimSpace(r.FormValue("mes"))
		fecha, err := time.ParseInLocation("2006-01", mesRaw, time.Local)
		if err != nil {
			http.Redirect(w, r, "/depositos?error="+url.QueryEscape("Seleccioná un mes válido."), http.StatusSeeOther)
			return
		}

		arsRaw := strings.TrimSpace(r.FormValue("monto_ars"))
		usdRaw := strings.TrimSpace(r.FormValue("monto_usd"))
		var ars, usd float64
		if arsRaw != "" {
			v, err := parsePositiveFloat(arsRaw, true)
			if err != nil {
				http.Redirect(w, r, "/depositos?error="+url.QueryEscape("El monto en ARS es inválido."), http.StatusSeeOther)
				return
			}
			ars = math.Abs(v)
		}
		if usdRaw != "" {
			v, err := parsePositiveFloat(usdRaw, true)
			if err != nil {
				http.Redirect(w, r, "/depositos?error="+url.QueryEscape("El monto en USD es inválido."), http.StatusSeeOther)
				return
			}
			usd = math.Abs(v)
		}
		if ars == 0 && usd == 0 {
			http.Redirect(w, r, "/depositos?error="+url.QueryEscape("Cargá un monto en pesos o en dólares."), http.StatusSeeOther)
			return
		}

		effectiveProvider := userMarketProvider(r, provider)
		usdRate := 1450.0
		if effectiveProvider != nil {
			if rate, err := effectiveProvider.GetUSDRate(r.Context()); err == nil && rate > 0 {
				usdRate = rate
			}
		}
		if ars > 0 && usd == 0 {
			usd = ars / usdRate
		} else if usd > 0 && ars == 0 {
			ars = usd * usdRate
		}

		sign := 1.0
		msg := "Depósito guardado correctamente."
		if strings.ToLower(strings.TrimSpace(r.FormValue("tipo"))) == "retiro" {
			sign = -1.0
			msg = "Extracción registrada correctamente."
		}

		_, err = queries.CreateDeposito(r.Context(), sqlc.CreateDepositoParams{
			UserID:   user.ID,
			Fecha:    fecha,
			MontoArs: strconv.FormatFloat(sign*ars, 'f', 4, 64),
			MontoUsd: strconv.FormatFloat(sign*usd, 'f', 4, 64),
		})
		if err != nil {
			slog.Error("error creando depósito", "user_id", user.ID, "err", err)
			http.Redirect(w, r, "/depositos?error="+url.QueryEscape("No se pudo guardar el movimiento."), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/depositos?ok="+url.QueryEscape(msg), http.StatusSeeOther)
	}
}

func DeleteDepositoHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			http.Redirect(w, r, "/depositos?error="+url.QueryEscape("ID inválido."), http.StatusSeeOther)
			return
		}
		if _, err := queries.DeleteDeposito(r.Context(), sqlc.DeleteDepositoParams{
			ID:     int32(id),
			UserID: user.ID,
		}); err != nil {
			slog.Error("error eliminando depósito", "id", id, "err", err)
			http.Redirect(w, r, "/depositos?error="+url.QueryEscape("No se pudo eliminar el movimiento."), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/depositos?ok="+url.QueryEscape("Movimiento eliminado."), http.StatusSeeOther)
	}
}
