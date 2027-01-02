package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"trackinv.com/internal/marketdata"
	"trackinv.com/internal/services"
	views "trackinv.com/internal/views/dashboard"
)

func TestIsEvolucionHTMXRequest(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		want    bool
	}{
		{
			name: "plain GET",
			want: false,
		},
		{
			name: "htmx evolucion target",
			headers: map[string]string{
				"HX-Request": "true",
				"HX-Target":  "dashboard-evolucion",
			},
			want: true,
		},
		{
			name: "htmx without explicit target",
			headers: map[string]string{
				"HX-Request": "true",
			},
			want: true,
		},
		{
			name: "htmx different target",
			headers: map[string]string{
				"HX-Request": "true",
				"HX-Target":  "other-panel",
			},
			want: false,
		},
		{
			name: "htmx history restore",
			headers: map[string]string{
				"HX-Request":                 "true",
				"HX-Target":                  "dashboard-evolucion",
				"HX-History-Restore-Request": "true",
			},
			want: false,
		},
		{
			name: "htmx boosted navigation",
			headers: map[string]string{
				"HX-Request": "true",
				"HX-Boosted": "true",
			},
			want: false,
		},
		{
			name: "non-htmx with target header",
			headers: map[string]string{
				"HX-Target": "dashboard-evolucion",
			},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/dashboard?currency=USD&range=6M", nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			if got := isEvolucionHTMXRequest(req); got != tc.want {
				t.Errorf("isEvolucionHTMXRequest() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRenderDashboardResponse_FullVsHTMXPartial(t *testing.T) {
	ts := time.Date(2026, 12, 31, 15, 30, 0, 0, time.UTC)
	summary := services.DashboardSummary{
		Currency:        "USD",
		Range:           "6M",
		USDRate:         1200,
		USDRateCode:     "mep",
		USDRateLabel:    "MEP",
		DollarRatesLive: true,
		DollarUpdatedAt: ts,
		DollarQuotes: []marketdata.DollarQuote{
			{Code: "mep", Label: "MEP", Compra: 1190, Venta: 1200, UpdatedAt: ts},
			{Code: "blue", Label: "BLUE", Compra: 1280, Venta: 1300, UpdatedAt: ts},
		},
		CapitalUSD:    1500,
		CapitalActive: 1500,
		Series: []services.EvolucionPoint{
			{Fecha: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), Label: "Jul 26", Cartera: 1000, Depositado: 900},
			{Fecha: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), Label: "Hoy", Cartera: 1500, Depositado: 1200},
		},
	}
	data := views.BuildPageData("Martino", "martino@example.com", summary, "", "")

	t.Run("normal request renders full page", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/dashboard?currency=USD&dolar=mep&range=6M", nil)
		rec := httptest.NewRecorder()

		renderDashboardResponse(rec, req, data)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
			t.Errorf("Content-Type = %q, want text/html; charset=utf-8", ct)
		}
		if vary := rec.Header().Get("Vary"); !strings.Contains(vary, "HX-Request") || !strings.Contains(vary, "HX-Target") {
			t.Errorf("Vary = %q, want HX-Request and HX-Target", vary)
		}
		body := rec.Body.String()
		if !strings.Contains(strings.ToLower(body), "<!doctype html>") {
			t.Errorf("expected full HTML document with doctype")
		}
		if strings.Contains(body, `hx-swap-oob="true"`) {
			t.Errorf("full page response should not contain hx-swap-oob")
		}
	})

	t.Run("HTMX evolucion request renders partial with OOB", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/dashboard?currency=USD&dolar=mep&range=6M", nil)
		req.Header.Set("HX-Request", "true")
		req.Header.Set("HX-Target", "dashboard-evolucion")
		rec := httptest.NewRecorder()

		renderDashboardResponse(rec, req, data)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
			t.Errorf("Content-Type = %q, want text/html; charset=utf-8", ct)
		}
		body := rec.Body.String()
		if strings.Contains(strings.ToLower(body), "<!doctype html>") {
			t.Errorf("HTMX partial response must not contain doctype")
		}
		for _, needle := range []string{
			`id="dashboard-evolucion"`,
			`id="dashboard-currency-toggle"`,
			`id="dashboard-dollar-quotes"`,
			`hx-swap-oob="true"`,
			`href="/dashboard?currency=ARS&amp;dolar=mep&amp;range=6M"`,
			`href="/dashboard?currency=USD&amp;dolar=blue&amp;range=6M"`,
		} {
			if !strings.Contains(body, needle) {
				t.Errorf("HTMX partial response missing %q", needle)
			}
		}
	})

	t.Run("HTMX history restore renders full page", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/dashboard?currency=USD&dolar=mep&range=6M", nil)
		req.Header.Set("HX-Request", "true")
		req.Header.Set("HX-Target", "dashboard-evolucion")
		req.Header.Set("HX-History-Restore-Request", "true")
		rec := httptest.NewRecorder()

		renderDashboardResponse(rec, req, data)

		body := rec.Body.String()
		if !strings.Contains(strings.ToLower(body), "<!doctype html>") {
			t.Errorf("history restore request should render full page")
		}
		if strings.Contains(body, `hx-swap-oob="true"`) {
			t.Errorf("history restore response should not contain hx-swap-oob")
		}
	})
}
