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
	views "trackinv.com/internal/views/dashboard"
)

func DashboardHandler(queries *sqlc.Queries, provider marketdata.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		ctx := r.Context()
		q := r.URL.Query()
		currency := q.Get("currency")
		evoRange := q.Get("range")
		dollarCode := resolveDollarPreference(w, r)

		userInfo, err := queries.GetUserDashboardInfo(ctx, user.ID)
		if err != nil {
			slog.Error("error obteniendo info de usuario para dashboard", "user_id", user.ID, "err", err)
			http.Error(w, "Error al cargar el dashboard", http.StatusInternalServerError)
			return
		}

		accOps, err := queries.GetAccionesOperaciones(ctx, user.ID)
		if err != nil {
			slog.Error("error acciones dashboard", "err", err)
			http.Error(w, "Error al cargar el dashboard", http.StatusInternalServerError)
			return
		}
		criptoOps, err := queries.GetCriptoOperaciones(ctx, user.ID)
		if err != nil {
			slog.Error("error cripto dashboard", "err", err)
			http.Error(w, "Error al cargar el dashboard", http.StatusInternalServerError)
			return
		}
		rfOps, err := queries.GetRentaFijaOperaciones(ctx, user.ID)
		if err != nil {
			slog.Error("error renta fija dashboard", "err", err)
			http.Error(w, "Error al cargar el dashboard", http.StatusInternalServerError)
			return
		}
		rfMetas, _ := queries.GetRentaFijaMetaByUser(ctx, user.ID)
		rfPagos, _ := queries.GetPagosRentaFijaByUser(ctx, user.ID)
		stables, _ := queries.GetStablecoinsByUser(ctx, user.ID)
		depositos, _ := queries.GetDepositosByUser(ctx, user.ID)
		evoluciones, _ := queries.GetEvolucionesByUser(ctx, user.ID)

		summary, err := services.BuildDashboardSummary(ctx, services.DashboardInputs{
			UserInfo:       userInfo,
			AccionesOps:    accOps,
			CriptoOps:      criptoOps,
			RentaFijaOps:   rfOps,
			RentaFijaMetas: rfMetas,
			RentaFijaPagos: rfPagos,
			Stablecoins:    stables,
			Depositos:      depositos,
			Evoluciones:    evoluciones,
			DollarCode:     dollarCode,
		}, provider, currency, evoRange, time.Now())
		if err != nil {
			slog.Error("error calculando dashboard", "err", err)
			http.Error(w, "Error al calcular el dashboard", http.StatusInternalServerError)
			return
		}

		data := views.BuildPageData(
			user.Name,
			user.Email,
			summary,
			strings.TrimSpace(q.Get("error")),
			strings.TrimSpace(q.Get("ok")),
		)

		renderDashboardResponse(w, r, data)
	}
}

func isEvolucionHTMXRequest(r *http.Request) bool {
	if r.Header.Get("HX-Request") != "true" {
		return false
	}
	if r.Header.Get("HX-History-Restore-Request") == "true" || r.Header.Get("HX-Boosted") == "true" {
		return false
	}
	target := r.Header.Get("HX-Target")
	return target == "" || target == "dashboard-evolucion"
}

func renderDashboardResponse(w http.ResponseWriter, r *http.Request, data views.PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Add("Vary", "HX-Request, HX-Target")

	if isEvolucionHTMXRequest(r) {
		if err := views.EvolucionCardPartial(data, true).Render(r.Context(), w); err != nil {
			slog.Error("error renderizando evolución de cartera", "err", err)
		}
		return
	}

	if err := views.DashboardPage(data).Render(r.Context(), w); err != nil {
		slog.Error("error renderizando dashboard", "err", err)
	}
}

func UpdateLiquidezHandler(queries *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UsuarioActual(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Redirect(w, r, "/dashboard?error="+url.QueryEscape("Formulario inválido."), http.StatusSeeOther)
			return
		}

		ars, err := parsePositiveFloat(r.FormValue("liquidez_ars"), true)
		if err != nil {
			http.Redirect(w, r, "/dashboard?error="+url.QueryEscape("Liquidez en ARS inválida."), http.StatusSeeOther)
			return
		}
		usd, err := parsePositiveFloat(r.FormValue("liquidez_usd"), true)
		if err != nil {
			http.Redirect(w, r, "/dashboard?error="+url.QueryEscape("Liquidez en USD inválida."), http.StatusSeeOther)
			return
		}

		if _, err := queries.UpdateUserLiquidez(r.Context(), sqlc.UpdateUserLiquidezParams{
			ID:          user.ID,
			LiquidezArs: strconv.FormatFloat(ars, 'f', 4, 64),
			LiquidezUsd: strconv.FormatFloat(usd, 'f', 4, 64),
		}); err != nil {
			slog.Error("error actualizando liquidez", "user_id", user.ID, "err", err)
			http.Redirect(w, r, "/dashboard?error="+url.QueryEscape("No se pudo actualizar la liquidez."), http.StatusSeeOther)
			return
		}

		curr := strings.ToUpper(strings.TrimSpace(r.FormValue("currency")))
		if curr != "ARS" {
			curr = "USD"
		}
		redirectURL := "/dashboard?currency=" + curr + "&ok=" + url.QueryEscape("Liquidez actualizada.")
		if dolar := strings.TrimSpace(r.FormValue("dolar")); marketdata.IsValidDollarCode(dolar) {
			redirectURL += "&dolar=" + marketdata.NormalizeDollarCode(dolar)
		}
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
	}
}
