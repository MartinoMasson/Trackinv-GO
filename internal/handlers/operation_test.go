package handlers

import (
	"testing"
	"time"

	sqlc "trackinv.com/db/sqlc"
	views "trackinv.com/internal/views/operation"
)

func TestBuildFilterParams_ValidCombinations(t *testing.T) {
	f := views.FilterValues{
		FechaDesde: "2026-11-01",
		FechaHasta: "2026-12-31",
		Tipo:       "Compra",
		Ticker:     "NVDA",
	}

	params, errMsg := buildFilterParams(7, f, 2, 20)
	if errMsg != "" {
		t.Fatalf("unexpected error: %s", errMsg)
	}
	if params.UserID != 7 || params.LimitRows != 20 || params.OffsetRows != 20 {
		t.Fatalf("unexpected pagination/user params: %+v", params)
	}
	if !params.FechaDesde.Valid || params.FechaDesde.Time.Format("2006-01-02") != "2026-11-01" {
		t.Errorf("unexpected FechaDesde: %+v", params.FechaDesde)
	}
	// FechaHasta debe incluir todo el 31/12/2026 (exclusivo < 2027-01-01)
	wantHasta := time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local)
	if !params.FechaHasta.Valid || !params.FechaHasta.Time.Equal(wantHasta) {
		t.Errorf("FechaHasta = %v; want %v", params.FechaHasta, wantHasta)
	}
	if !params.Tipo.Valid || params.Tipo.String != "Compra" {
		t.Errorf("unexpected Tipo: %+v", params.Tipo)
	}
	if !params.Ticker.Valid || params.Ticker.String != "NVDA" {
		t.Errorf("unexpected Ticker: %+v", params.Ticker)
	}
}

func TestBuildFilterParams_ValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		f    views.FilterValues
	}{
		{
			name: "fecha invertida",
			f:    views.FilterValues{FechaDesde: "2026-12-31", FechaHasta: "2026-11-01"},
		},
		{
			name: "fecha invalida",
			f:    views.FilterValues{FechaDesde: "31-12-2026"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errMsg := buildFilterParams(1, tc.f, 1, 20)
			if errMsg == "" {
				t.Errorf("expected validation error for %s, got empty", tc.name)
			}
		})
	}
}

func TestBuildTickerOptions_MostUsedFirstAndFallbackNoDuplicates(t *testing.T) {
	dbRows := []sqlc.GetTickerSuggestionsRow{
		{Ticker: "MELI", Nombre: "MercadoLibre Inc.", Instrumento: "Acciones", UsoCount: 1},
		{Ticker: "NVDA", Nombre: "NVIDIA Corporation", Instrumento: "Acciones", UsoCount: 3},
		{Ticker: "BTC", Nombre: "Bitcoin", Instrumento: "Criptomonedas", UsoCount: 5},
		{Ticker: "AL30", Nombre: "Bonar 2030 (Ley Argentina)", Instrumento: "RentaFija", UsoCount: 3},
		{Ticker: "MYETF", Nombre: "MYETF", Instrumento: "Acciones", UsoCount: 2},
		{Ticker: "amzn", Nombre: "amzn", Instrumento: "Acciones", UsoCount: 1},
		{Ticker: "AAPL", Nombre: "Apple Inc.", Instrumento: "Acciones", UsoCount: 0},
	}

	got := buildTickerOptions(dbRows)

	wantPrefix := []struct {
		ticker      string
		instrumento string
		uso         int64
	}{
		{"BTC", "Criptomonedas", 5},
		{"AL30", "RentaFija", 3},
		{"NVDA", "Acciones", 3},
		{"MYETF", "Acciones", 2},
		{"AMZN", "Acciones", 1},
		{"MELI", "Acciones", 1},
		{"AAPL", "Acciones", 0},
	}

	if len(got) < len(wantPrefix) {
		t.Fatalf("got %d options, expected at least %d", len(got), len(wantPrefix))
	}

	for i, w := range wantPrefix {
		if got[i].Ticker != w.ticker || got[i].Instrumento != w.instrumento || got[i].UsoCount != w.uso {
			t.Errorf("option[%d] = %+v; want ticker=%s instrumento=%s uso=%d", i, got[i], w.ticker, w.instrumento, w.uso)
		}
	}

	// AMZN con nombre igual al ticker en DB debe enriquecerse con el nombre del catálogo
	if got[4].Nombre != "Amazon.com Inc." {
		t.Errorf("expected AMZN nombre enriched to 'Amazon.com Inc.', got %q", got[4].Nombre)
	}
	// MYETF no está en catálogo: conserva su nombre
	if got[3].Nombre != "MYETF" {
		t.Errorf("expected MYETF nombre 'MYETF', got %q", got[3].Nombre)
	}

	// Verificar que no hay duplicados y que el catálogo por defecto completa al final con UsoCount=0
	seen := make(map[string]bool, len(got))
	byTicker := make(map[string]views.TickerOption, len(got))
	for i, opt := range got {
		if seen[opt.Ticker] {
			t.Errorf("duplicate ticker %q at index %d", opt.Ticker, i)
		}
		seen[opt.Ticker] = true
		byTicker[opt.Ticker] = opt
		if i >= len(wantPrefix) && opt.UsoCount != 0 {
			t.Errorf("fallback option %q should have UsoCount=0, got %d", opt.Ticker, opt.UsoCount)
		}
	}

	// Verificar presencia de tickers populares de los 3 instrumentos en el fallback
	for ticker, wantInst := range map[string]string{
		"MSFT":  "Acciones",
		"BRK.B": "Acciones",
		"GD30":  "RentaFija",
		"TX26":  "RentaFija",
		"ETH":   "Criptomonedas",
		"SOL":   "Criptomonedas",
		"DOT":   "Criptomonedas",
	} {
		opt, ok := byTicker[ticker]
		if !ok {
			t.Errorf("expected fallback ticker %q to be present", ticker)
			continue
		}
		if opt.Instrumento != wantInst {
			t.Errorf("fallback ticker %q instrumento = %q; want %q", ticker, opt.Instrumento, wantInst)
		}
		if opt.InstrumentoLabel != views.FormatInstrumento(wantInst) {
			t.Errorf("fallback ticker %q instrumentoLabel = %q; want %q", ticker, opt.InstrumentoLabel, views.FormatInstrumento(wantInst))
		}
	}
}

func TestBuildTickerOptions_EmptyDBReturnsDefaultCatalog(t *testing.T) {
	got := buildTickerOptions(nil)
	if len(got) != len(defaultTickerCatalog) {
		t.Fatalf("got %d options; want %d", len(got), len(defaultTickerCatalog))
	}
	seen := make(map[string]bool, len(got))
	for _, opt := range got {
		if seen[opt.Ticker] {
			t.Errorf("duplicate ticker %q in default catalog", opt.Ticker)
		}
		seen[opt.Ticker] = true
		if opt.UsoCount != 0 {
			t.Errorf("expected UsoCount=0 for default catalog ticker %q, got %d", opt.Ticker, opt.UsoCount)
		}
	}
}
