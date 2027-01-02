package dashboard

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"trackinv.com/internal/marketdata"
	"trackinv.com/internal/services"
)

func TestRenderDashboardPage_DynamicDollarSelector(t *testing.T) {
	ts := time.Date(2026, 12, 31, 15, 30, 0, 0, time.UTC)
	summary := services.DashboardSummary{
		Currency:        "USD",
		Range:           "1A",
		USDRate:         1250.5,
		USDRateCode:     "ccl",
		USDRateLabel:    "CCL",
		DollarRatesLive: true,
		DollarUpdatedAt: ts,
		DollarQuotes: []marketdata.DollarQuote{
			{Code: "oficial", Label: "OFICIAL", Compra: 1050, Venta: 1100, UpdatedAt: ts},
			{Code: "blue", Label: "BLUE", Compra: 1280, Venta: 1300, UpdatedAt: ts},
			{Code: "mep", Label: "MEP", Compra: 1190, Venta: 1200, UpdatedAt: ts},
			{Code: "ccl", Label: "CCL", Compra: 1240, Venta: 1250.5, UpdatedAt: ts},
			{Code: "cripto", Label: "CRIPTO", Compra: 1260, Venta: 1275, UpdatedAt: ts},
		},
		CapitalUSD:    1000,
		CapitalActive: 1000,
	}

	data := BuildPageData("Martino", "martino@example.com", summary, "", "")

	var buf bytes.Buffer
	if err := DashboardPage(data).Render(context.Background(), &buf); err != nil {
		t.Fatalf("DashboardPage render failed: %v", err)
	}
	html := buf.String()

	for _, needle := range []string{
		"COTIZACIONES DEL DÓLAR",
		"DolarAPI",
		"OFICIAL",
		"BLUE",
		"MEP",
		"CCL",
		"CRIPTO",
		"Dólar referencia (CCL)",
		"$ 1.250,50",
		"$ 1.300",
		"dolar=blue",
		"dolar=mep",
		"dolar=ccl",
		`aria-current="true"`,
	} {
		if !strings.Contains(html, needle) {
			t.Errorf("dashboard HTML missing %q", needle)
		}
	}
}

func sampleDashboardSummary(currency, rng, dollarCode string) services.DashboardSummary {
	ts := time.Date(2026, 12, 31, 15, 30, 0, 0, time.UTC)
	return services.DashboardSummary{
		Currency:        currency,
		Range:           rng,
		USDRate:         1250.5,
		USDRateCode:     dollarCode,
		USDRateLabel:    strings.ToUpper(dollarCode),
		DollarRatesLive: true,
		DollarUpdatedAt: ts,
		DollarQuotes: []marketdata.DollarQuote{
			{Code: "oficial", Label: "OFICIAL", Compra: 1050, Venta: 1100, UpdatedAt: ts},
			{Code: "blue", Label: "BLUE", Compra: 1280, Venta: 1300, UpdatedAt: ts},
			{Code: "mep", Label: "MEP", Compra: 1190, Venta: 1200, UpdatedAt: ts},
			{Code: "ccl", Label: "CCL", Compra: 1240, Venta: 1250.5, UpdatedAt: ts},
			{Code: "cripto", Label: "CRIPTO", Compra: 1260, Venta: 1275, UpdatedAt: ts},
		},
		CapitalUSD:    1500,
		CapitalActive: 1500,
		Series: []services.EvolucionPoint{
			{Fecha: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), Label: "Jul 26", Cartera: 1000, Depositado: 900},
			{Fecha: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), Label: "Oct 26", Cartera: 1250, Depositado: 1100},
			{Fecha: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), Label: "Hoy", Cartera: 1500, Depositado: 1200},
		},
	}
}

func TestRenderDashboardPage_EvolucionHTMXAttributes(t *testing.T) {
	data := BuildPageData("Martino", "martino@example.com", sampleDashboardSummary("USD", "3M", "mep"), "", "")

	var buf bytes.Buffer
	if err := DashboardPage(data).Render(context.Background(), &buf); err != nil {
		t.Fatalf("DashboardPage render failed: %v", err)
	}
	html := buf.String()

	for _, needle := range []string{
		"<!doctype html>",
		`id="dashboard-evolucion"`,
		`id="dashboard-currency-toggle"`,
		`id="dashboard-dollar-quotes"`,
		`id="evolucion-loading"`,
		`htmx-indicator`,
		`hx-target="#dashboard-evolucion"`,
		`hx-swap="outerHTML"`,
		`hx-push-url="true"`,
		`hx-indicator="#evolucion-loading"`,
		`hx-get="/dashboard?currency=USD&amp;dolar=mep&amp;range=3M"`,
		`hx-get="/dashboard?currency=USD&amp;dolar=mep&amp;range=6M"`,
		`hx-get="/dashboard?currency=USD&amp;dolar=mep&amp;range=1A"`,
		`hx-get="/dashboard?currency=USD&amp;dolar=mep&amp;range=TODO"`,
		`href="/dashboard?currency=USD&amp;dolar=mep&amp;range=6M"`,
		`bg-accent-gradient`,
		`font-mono`,
	} {
		if !strings.Contains(strings.ToLower(html), strings.ToLower(needle)) {
			t.Errorf("dashboard HTML missing %q", needle)
		}
	}

	if strings.Contains(html, `hx-swap-oob="true"`) {
		t.Errorf("full DashboardPage should not render hx-swap-oob attributes")
	}
}

func TestRenderEvolucionCardPartial_WithOOBUpdates(t *testing.T) {
	data := BuildPageData("Martino", "martino@example.com", sampleDashboardSummary("USD", "6M", "ccl"), "", "")

	var buf bytes.Buffer
	if err := EvolucionCardPartial(data, true).Render(context.Background(), &buf); err != nil {
		t.Fatalf("EvolucionCardPartial render failed: %v", err)
	}
	html := buf.String()

	for _, forbidden := range []string{"<!doctype html>", "<!DOCTYPE html>", "<html", "<header"} {
		if strings.Contains(html, forbidden) {
			t.Errorf("partial HTML must not contain %q", forbidden)
		}
	}

	for _, needle := range []string{
		`id="dashboard-evolucion"`,
		`id="evolucion-loading"`,
		`htmx-indicator`,
		`hx-target="#dashboard-evolucion"`,
		`hx-swap="outerHTML"`,
		`hx-push-url="true"`,
		`hx-indicator="#evolucion-loading"`,
		`hx-get="/dashboard?currency=USD&amp;dolar=ccl&amp;range=3M"`,
		`hx-get="/dashboard?currency=USD&amp;dolar=ccl&amp;range=6M"`,
		`hx-get="/dashboard?currency=USD&amp;dolar=ccl&amp;range=1A"`,
		`hx-get="/dashboard?currency=USD&amp;dolar=ccl&amp;range=TODO"`,
		`id="dashboard-currency-toggle"`,
		`id="dashboard-dollar-quotes"`,
		`hx-swap-oob="true"`,
		`href="/dashboard?currency=ARS&amp;dolar=ccl&amp;range=6M"`,
		`href="/dashboard?currency=USD&amp;dolar=blue&amp;range=6M"`,
		`bg-accent-gradient`,
		`font-mono`,
	} {
		if !strings.Contains(html, needle) {
			t.Errorf("partial HTML missing %q", needle)
		}
	}
}

func TestRenderEvolucionCardPartial_WithoutOOBUpdates(t *testing.T) {
	data := BuildPageData("Martino", "martino@example.com", sampleDashboardSummary("USD", "6M", "mep"), "", "")

	var buf bytes.Buffer
	if err := EvolucionCardPartial(data, false).Render(context.Background(), &buf); err != nil {
		t.Fatalf("EvolucionCardPartial render failed: %v", err)
	}
	html := buf.String()

	if !strings.Contains(html, `id="dashboard-evolucion"`) {
		t.Errorf("partial HTML missing dashboard-evolucion id")
	}
	for _, forbidden := range []string{
		"<!doctype html>",
		"<!DOCTYPE html>",
		`hx-swap-oob="true"`,
		`id="dashboard-currency-toggle"`,
		`id="dashboard-dollar-quotes"`,
	} {
		if strings.Contains(html, forbidden) {
			t.Errorf("partial without OOB must not contain %q", forbidden)
		}
	}
}
