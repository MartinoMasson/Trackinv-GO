package services

import (
	"context"
	"database/sql"
	"math"
	"testing"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/marketdata"
)

type stubMarketData struct {
	quotes  map[string]marketdata.Quote
	usdRate float64
}

func (s *stubMarketData) GetQuote(_ context.Context, symbol string) (marketdata.Quote, error) {
	return s.quotes[symbol], nil
}

func (s *stubMarketData) GetUSDRate(_ context.Context) (float64, error) {
	return s.usdRate, nil
}

func TestBuildAccionesSummary_MetricsAndWeightedPPC(t *testing.T) {
	provider := &stubMarketData{
		usdRate: 1500,
		quotes: map[string]marketdata.Quote{
			"NVDA": {Symbol: "NVDA", Price: 134.53, ChangePercent: -1.57},
			"IBIT": {Symbol: "IBIT", Price: 27.86, ChangePercent: 2.05},
		},
	}

	ops := []sqlc.GetAccionesOperacionesRow{
		// Compra 48 CEDEARs NVDA (ratio 24 -> 2 acciones) a USD 300 (PPC 150)
		{
			ID: 1, Ticker: "NVDA", Nombre: "NVIDIA Corporation",
			Sector: sql.NullString{String: "Technology", Valid: true},
			Pais:   sql.NullString{String: "EEUU", Valid: true},
			RatioConversion: "24", Operation: "Compra",
			Cantidad: "48", TotalUsd: "300", TotalArs: "450000",
			Fecha: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		},
		// Compra 48 CEDEARs más (2 acciones) a USD 400 -> 4 acciones, costo 700, PPC 175
		{
			ID: 2, Ticker: "NVDA", Nombre: "NVIDIA Corporation",
			Sector: sql.NullString{String: "Technology", Valid: true},
			Pais:   sql.NullString{String: "EEUU", Valid: true},
			RatioConversion: "24", Operation: "Compra",
			Cantidad: "48", TotalUsd: "400", TotalArs: "600000",
			Fecha: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
		},
		// Venta de 24 CEDEARs (1 acción) -> quedan 3 acciones con PPC constante = 175, costo = 525
		{
			ID: 3, Ticker: "NVDA", Nombre: "NVIDIA Corporation",
			Sector: sql.NullString{String: "Technology", Valid: true},
			Pais:   sql.NullString{String: "EEUU", Valid: true},
			RatioConversion: "24", Operation: "Venta",
			Cantidad: "24", TotalUsd: "200", TotalArs: "300000",
			Fecha: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		},
		// Compra 154 CEDEARs IBIT (ratio 10 -> 15.4 acciones) a USD 604.60
		{
			ID: 4, Ticker: "IBIT", Nombre: "iShares Bitcoin Trust ETF",
			Sector: sql.NullString{String: "Financial Services", Valid: true},
			Pais:   sql.NullString{String: "EEUU", Valid: true},
			RatioConversion: "10", Operation: "Compra",
			Cantidad: "154", TotalUsd: "604.60", TotalArs: "906900",
			Fecha: time.Date(2026, 9, 8, 0, 0, 0, 0, time.UTC),
		},
	}

	summary, err := BuildAccionesSummary(context.Background(), ops, provider, AccionesOptions{
		Currency: "USD",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if summary.TotalPositions != 2 {
		t.Fatalf("TotalPositions = %d; want 2", summary.TotalPositions)
	}

	// Default sort is tenencia DESC: IBIT (429.044) > NVDA (403.59)
	if summary.Positions[0].Ticker != "IBIT" || summary.Positions[1].Ticker != "NVDA" {
		t.Fatalf("unexpected order: %+v", summary.Positions)
	}

	nvda := summary.Positions[1]
	if math.Abs(nvda.Cantidad-3.0) > 1e-6 {
		t.Errorf("NVDA Cantidad = %f; want 3.0", nvda.Cantidad)
	}
	if math.Abs(nvda.PPC-175.0) > 1e-4 {
		t.Errorf("NVDA PPC = %f; want 175.0", nvda.PPC)
	}
	if math.Abs(nvda.Tenencia-403.59) > 1e-2 {
		t.Errorf("NVDA Tenencia = %f; want 403.59", nvda.Tenencia)
	}
	if summary.TopGanador.Ticker != "IBIT" {
		t.Errorf("TopGanador = %s; want IBIT", summary.TopGanador.Ticker)
	}
	if summary.TopPerdedor.Ticker != "NVDA" {
		t.Errorf("TopPerdedor = %s; want NVDA", summary.TopPerdedor.Ticker)
	}

	// Search by sector keeps portfolio totals intact while filtering table rows
	filtered, err := BuildAccionesSummary(context.Background(), ops, provider, AccionesOptions{
		Currency: "ARS",
		Search:   "tech",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filtered.Currency != "ARS" {
		t.Errorf("Currency = %s; want ARS", filtered.Currency)
	}
	if len(filtered.Positions) != 1 || filtered.Positions[0].Ticker != "NVDA" {
		t.Errorf("expected only NVDA after sector search, got %+v", filtered.Positions)
	}
	if math.Abs(filtered.Positions[0].Precio-(134.53*1500)) > 1e-2 {
		t.Errorf("ARS precio = %f; want %f", filtered.Positions[0].Precio, 134.53*1500)
	}
}

func TestBuildAccionesSummary_DistributionsAndCurrency(t *testing.T) {
	provider := &stubMarketData{
		usdRate: 1200,
		quotes: map[string]marketdata.Quote{
			"NVDA":   {Symbol: "NVDA", Price: 150},
			"MSFT":   {Symbol: "MSFT", Price: 200},
			"MELI":   {Symbol: "MELI", Price: 200},
			"BABA":   {Symbol: "BABA", Price: 100},
			"YPF":    {Symbol: "YPF", Price: 10},
			"CLOSED": {Symbol: "CLOSED", Price: 50},
		},
	}

	baseDate := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	ops := []sqlc.GetAccionesOperacionesRow{
		{
			ID: 1, Ticker: "NVDA", Nombre: "NVIDIA",
			Sector: sql.NullString{String: "Technology", Valid: true},
			Pais:   sql.NullString{String: "EEUU", Valid: true},
			RatioConversion: "1", Operation: "Compra",
			Cantidad: "2", TotalUsd: "250", TotalArs: "300000", Fecha: baseDate,
		},
		{
			ID: 2, Ticker: "MSFT", Nombre: "Microsoft",
			Sector: sql.NullString{String: "Technology", Valid: true},
			Pais:   sql.NullString{String: "EEUU", Valid: true},
			RatioConversion: "1", Operation: "Compra",
			Cantidad: "1", TotalUsd: "180", TotalArs: "216000", Fecha: baseDate,
		},
		{
			ID: 3, Ticker: "MELI", Nombre: "MercadoLibre",
			Sector: sql.NullString{String: "Consumer Cyclical", Valid: true},
			Pais:   sql.NullString{String: "Argentina", Valid: true},
			RatioConversion: "1", Operation: "Compra",
			Cantidad: "1", TotalUsd: "190", TotalArs: "228000", Fecha: baseDate,
		},
		{
			ID: 4, Ticker: "BABA", Nombre: "Alibaba",
			Sector: sql.NullString{String: "", Valid: false},
			Pais:   sql.NullString{String: "   ", Valid: true},
			RatioConversion: "1", Operation: "Compra",
			Cantidad: "2", TotalUsd: "180", TotalArs: "216000", Fecha: baseDate,
		},
		{
			ID: 5, Ticker: "YPF", Nombre: "YPF S.A.",
			Sector: sql.NullString{String: "Energy", Valid: true},
			Pais:   sql.NullString{String: "Argentina", Valid: true},
			RatioConversion: "1", Operation: "Compra",
			Cantidad: "10", TotalUsd: "90", TotalArs: "108000", Fecha: baseDate,
		},
		{
			ID: 6, Ticker: "CLOSED", Nombre: "Cerrada",
			Sector: sql.NullString{String: "Other", Valid: true},
			Pais:   sql.NullString{String: "Brasil", Valid: true},
			RatioConversion: "1", Operation: "Compra",
			Cantidad: "5", TotalUsd: "250", TotalArs: "300000", Fecha: baseDate,
		},
		{
			ID: 7, Ticker: "CLOSED", Nombre: "Cerrada",
			Sector: sql.NullString{String: "Other", Valid: true},
			Pais:   sql.NullString{String: "Brasil", Valid: true},
			RatioConversion: "1", Operation: "Venta",
			Cantidad: "5", TotalUsd: "250", TotalArs: "300000", Fecha: baseDate.AddDate(0, 1, 0),
		},
	}

	usdSummary, err := BuildAccionesSummary(context.Background(), ops, provider, AccionesOptions{
		Currency: "USD",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertDistribution := func(t *testing.T, name string, got []DistributionItem, want []DistributionItem) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s len = %d; want %d (%+v)", name, len(got), len(want), got)
		}
		var pctSum float64
		for i := range want {
			if got[i].Label != want[i].Label {
				t.Errorf("%s[%d].Label = %q; want %q", name, i, got[i].Label, want[i].Label)
			}
			if math.Abs(got[i].Amount-want[i].Amount) > 1e-6 {
				t.Errorf("%s[%d].Amount = %f; want %f", name, i, got[i].Amount, want[i].Amount)
			}
			if math.Abs(got[i].Percent-want[i].Percent) > 1e-6 {
				t.Errorf("%s[%d].Percent = %f; want %f", name, i, got[i].Percent, want[i].Percent)
			}
			if got[i].Color != want[i].Color {
				t.Errorf("%s[%d].Color = %q; want %q", name, i, got[i].Color, want[i].Color)
			}
			pctSum += got[i].Percent
		}
		if math.Abs(pctSum-100.0) > 1e-6 {
			t.Errorf("%s percent sum = %f; want 100.0", name, pctSum)
		}
	}

	assertDistribution(t, "USD ByPais", usdSummary.ByPais, []DistributionItem{
		{Label: "EEUU", Amount: 500, Percent: 50, Color: "#4A5567"},
		{Label: "Argentina", Amount: 300, Percent: 30, Color: "#6FA8C7"},
		{Label: "Sin país", Amount: 200, Percent: 20, Color: "#C9BBA0"},
	})

	assertDistribution(t, "USD BySector", usdSummary.BySector, []DistributionItem{
		{Label: "Technology", Amount: 500, Percent: 50, Color: "#4A5567"},
		{Label: "Consumer Cyclical", Amount: 200, Percent: 20, Color: "#6FA8C7"},
		{Label: "Sin sector", Amount: 200, Percent: 20, Color: "#C9BBA0"},
		{Label: "Energy", Amount: 100, Percent: 10, Color: "#8A94A0"},
	})

	assertDistribution(t, "USD ByTicker", usdSummary.ByTicker, []DistributionItem{
		{Label: "NVDA", Amount: 300, Percent: 30, Color: "#4A5567"},
		{Label: "BABA", Amount: 200, Percent: 20, Color: "#6FA8C7"},
		{Label: "MELI", Amount: 200, Percent: 20, Color: "#C9BBA0"},
		{Label: "MSFT", Amount: 200, Percent: 20, Color: "#8A94A0"},
		{Label: "YPF", Amount: 100, Percent: 10, Color: "#A8916B"},
	})

	// ARS conversion + search filter must keep distributions based on all active positions
	arsSummary, err := BuildAccionesSummary(context.Background(), ops, provider, AccionesOptions{
		Currency: "ARS",
		Search:   "nvda",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(arsSummary.Positions) != 1 || arsSummary.Positions[0].Ticker != "NVDA" {
		t.Fatalf("expected only NVDA in filtered Positions, got %+v", arsSummary.Positions)
	}

	assertDistribution(t, "ARS ByPais", arsSummary.ByPais, []DistributionItem{
		{Label: "EEUU", Amount: 600000, Percent: 50, Color: "#4A5567"},
		{Label: "Argentina", Amount: 360000, Percent: 30, Color: "#6FA8C7"},
		{Label: "Sin país", Amount: 240000, Percent: 20, Color: "#C9BBA0"},
	})
	assertDistribution(t, "ARS BySector", arsSummary.BySector, []DistributionItem{
		{Label: "Technology", Amount: 600000, Percent: 50, Color: "#4A5567"},
		{Label: "Consumer Cyclical", Amount: 240000, Percent: 20, Color: "#6FA8C7"},
		{Label: "Sin sector", Amount: 240000, Percent: 20, Color: "#C9BBA0"},
		{Label: "Energy", Amount: 120000, Percent: 10, Color: "#8A94A0"},
	})
	assertDistribution(t, "ARS ByTicker", arsSummary.ByTicker, []DistributionItem{
		{Label: "NVDA", Amount: 360000, Percent: 30, Color: "#4A5567"},
		{Label: "BABA", Amount: 240000, Percent: 20, Color: "#6FA8C7"},
		{Label: "MELI", Amount: 240000, Percent: 20, Color: "#C9BBA0"},
		{Label: "MSFT", Amount: 240000, Percent: 20, Color: "#8A94A0"},
		{Label: "YPF", Amount: 120000, Percent: 10, Color: "#A8916B"},
	})
}

func TestBuildAccionesSummary_DistributionPaletteWrapAndEmpty(t *testing.T) {
	emptySummary, err := BuildAccionesSummary(context.Background(), nil, &stubMarketData{usdRate: 1000}, AccionesOptions{Currency: "USD"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(emptySummary.ByPais) != 0 || len(emptySummary.BySector) != 0 || len(emptySummary.ByTicker) != 0 {
		t.Fatalf("expected empty distributions, got pais=%d sector=%d ticker=%d",
			len(emptySummary.ByPais), len(emptySummary.BySector), len(emptySummary.ByTicker))
	}

	tickers := []string{"T01", "T02", "T03", "T04", "T05", "T06", "T07", "T08", "T09", "T10", "T11", "T12"}
	quotes := make(map[string]marketdata.Quote, len(tickers))
	ops := make([]sqlc.GetAccionesOperacionesRow, 0, len(tickers))
	for i, tk := range tickers {
		price := float64(100 - i)
		quotes[tk] = marketdata.Quote{Symbol: tk, Price: price}
		ops = append(ops, sqlc.GetAccionesOperacionesRow{
			ID: int32(i + 1), Ticker: tk, Nombre: tk,
			RatioConversion: "1", Operation: "Compra",
			Cantidad: "1", TotalUsd: "50", TotalArs: "50000",
			Fecha: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		})
	}

	summary, err := BuildAccionesSummary(context.Background(), ops, &stubMarketData{usdRate: 1000, quotes: quotes}, AccionesOptions{Currency: "USD"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(summary.ByTicker) != 12 {
		t.Fatalf("len(ByTicker) = %d; want 12", len(summary.ByTicker))
	}
	if summary.ByTicker[0].Color != "#4A5567" {
		t.Errorf("ByTicker[0].Color = %q; want #4A5567", summary.ByTicker[0].Color)
	}
	if summary.ByTicker[9].Color != "#4E8CAE" {
		t.Errorf("ByTicker[9].Color = %q; want #4E8CAE", summary.ByTicker[9].Color)
	}
	if summary.ByTicker[10].Color != "#4A5567" {
		t.Errorf("ByTicker[10].Color = %q; want #4A5567 (cyclic wrap)", summary.ByTicker[10].Color)
	}
	if summary.ByTicker[11].Color != "#6FA8C7" {
		t.Errorf("ByTicker[11].Color = %q; want #6FA8C7 (cyclic wrap)", summary.ByTicker[11].Color)
	}
}
