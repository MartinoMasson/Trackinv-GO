package acciones

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"trackinv.com/internal/services"
)

func TestBuildAndRenderAccionesPage(t *testing.T) {
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
	summary := services.AccionesSummary{
		Currency:             "USD",
		USDRate:              1450,
		TotalPositions:       2,
		TotalTenencia:        3469.26,
		TotalCosto:           3470.60,
		TotalGP:              -1.34,
		TotalRendimientoPct:  -0.04,
		RendimientoDiarioPct: -0.33,
		TopGanador: services.TopMover{
			HasData: true, Ticker: "IBIT", Nombre: "iShares Bitcoin Trust ETF", VarDiariaPct: 2.05,
		},
		TopPerdedor: services.TopMover{
			HasData: true, Ticker: "NVDA", Nombre: "NVIDIA Corporation", VarDiariaPct: -1.57,
		},
		ByPais: []services.DistributionItem{
			{Label: "EEUU", Amount: 2469.26, Percent: 71.1754, Color: "#4A5567"},
			{Label: "Argentina", Amount: 1000.00, Percent: 28.8246, Color: "#6FA8C7"},
		},
		BySector: []services.DistributionItem{
			{Label: "Financial Services", Amount: 2000.00, Percent: 57.6492, Color: "#4A5567"},
			{Label: "Technology", Amount: 1469.26, Percent: 42.3508, Color: "#6FA8C7"},
		},
		ByTicker: []services.DistributionItem{
			{Label: "BRK.B", Amount: 2000.00, Percent: 57.6492, Color: "#4A5567"},
			{Label: "NVDA", Amount: 1469.26, Percent: 42.3508, Color: "#6FA8C7"},
		},
		Positions: []services.AccionPosition{
			{
				Ticker:         "BRK.B",
				Nombre:         "Berkshire Hathaway Inc.",
				Sector:         "Financial Services",
				Pais:           "EEUU",
				Cantidad:       1.2727,
				PPC:            473.46,
				Precio:         586.57,
				Tenencia:       746.54,
				PesoCarteraPct: 21.55,
				GP:             143.96,
				RendimientoPct: 23.89,
				VarDiariaPct:   -0.81,
				OpenedAt:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	opts := services.AccionesOptions{
		Currency: "USD",
		SortBy:   "tenencia",
		SortDir:  "desc",
	}

	data := BuildPageData("Martino", "martino@example.com", summary, opts, now)

	if len(data.Charts) != 3 {
		t.Fatalf("len(data.Charts) = %d; want 3", len(data.Charts))
	}
	wantTitles := []string{"POR PAÍS", "POR SECTOR", "POR TICKER"}
	for i, wt := range wantTitles {
		if data.Charts[i].Title != wt {
			t.Errorf("Charts[%d].Title = %q; want %q", i, data.Charts[i].Title, wt)
		}
		if data.Charts[i].TotalFmt != "USD 3.469,26" {
			t.Errorf("Charts[%d].TotalFmt = %q; want USD 3.469,26", i, data.Charts[i].TotalFmt)
		}
	}

	var fullBuf bytes.Buffer
	if err := AccionesPage(data).Render(context.Background(), &fullBuf); err != nil {
		t.Fatalf("AccionesPage render failed: %v", err)
	}
	html := fullBuf.String()
	for _, needle := range []string{
		"TENENCIA USD",
		"USD 3.469,26",
		"RENDIMIENTO USD",
		"USD -1,34",
		"RENDIMIENTO (%)",
		"-0.04%",
		"RENDIMIENTO DIARIO(%)",
		"-0.33%",
		"TOP GANADOR (VAR. DIARIA)",
		"IBIT",
		"+2.05%",
		"TOP PERDEDOR (VAR. DIARIA)",
		"NVDA",
		"-1.57%",
		"ACCIONES / CEDEARS",
		"BRK.B",
		"Berkshire Hathaway Inc.",
		"1,2727",
		"473,46",
		"586,57",
		"USD 746,54",
		"21.55%",
		"USD 143,96",
		"+23.89%",
		"Financial Services",
		"EEUU",
		"1 año",
		`id="acciones-graficos"`,
		"POR PAÍS",
		"POR SECTOR",
		"POR TICKER",
		`viewBox="0 0 160 160"`,
		`stroke="#4A5567"`,
		`stroke="#6FA8C7"`,
		`stroke-dasharray=`,
		`stroke-dashoffset=`,
		"<title>EEUU: USD 2.469,26 (71.2%)</title>",
		"<title>Argentina: USD 1.000,00 (28.8%)</title>",
		"<title>Technology: USD 1.469,26 (42.4%)</title>",
		"font-mono",
	} {
		if !strings.Contains(html, needle) {
			t.Errorf("rendered HTML missing %q", needle)
		}
	}

	var partialBuf bytes.Buffer
	if err := AccionesTablePartial(data, true).Render(context.Background(), &partialBuf); err != nil {
		t.Fatalf("AccionesTablePartial render failed: %v", err)
	}
	partialHTML := partialBuf.String()
	for _, needle := range []string{
		`id="acciones-kpis"`,
		`id="acciones-currency-toggle"`,
		`id="acciones-hidden-state"`,
		`id="acciones-graficos"`,
		`id="acciones-contenido"`,
		`hx-swap-oob="true"`,
		"POR PAÍS",
		"POR SECTOR",
		"POR TICKER",
	} {
		if !strings.Contains(partialHTML, needle) {
			t.Errorf("partial HTML missing %q", needle)
		}
	}
}

func TestDistributionCharts_ARSAndEmptyState(t *testing.T) {
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)

	arsSummary := services.AccionesSummary{
		Currency:       "ARS",
		USDRate:        1200,
		TotalPositions: 2,
		TotalTenencia:  1200000,
		ByPais: []services.DistributionItem{
			{Label: "EEUU", Amount: 720000, Percent: 60, Color: "#4A5567"},
			{Label: "Sin país", Amount: 480000, Percent: 40, Color: "#6FA8C7"},
		},
		BySector: []services.DistributionItem{
			{Label: "Technology", Amount: 720000, Percent: 60, Color: "#4A5567"},
			{Label: "Sin sector", Amount: 480000, Percent: 40, Color: "#6FA8C7"},
		},
		ByTicker: []services.DistributionItem{
			{Label: "NVDA", Amount: 720000, Percent: 60, Color: "#4A5567"},
			{Label: "MELI", Amount: 480000, Percent: 40, Color: "#6FA8C7"},
		},
	}

	arsData := BuildPageData("Martino", "martino@example.com", arsSummary, services.AccionesOptions{
		Currency: "ARS",
		SortBy:   "tenencia",
		SortDir:  "desc",
	}, now)

	var oobBuf bytes.Buffer
	if err := AccionesTablePartial(arsData, true).Render(context.Background(), &oobBuf); err != nil {
		t.Fatalf("AccionesTablePartial ARS render failed: %v", err)
	}
	oobHTML := oobBuf.String()
	for _, needle := range []string{
		`id="acciones-graficos" hx-swap-oob="true"`,
		"$ 1.200.000,00",
		"$ 720.000,00",
		"$ 480.000,00",
		"60.0%",
		"40.0%",
		"Sin país",
		"Sin sector",
		"<title>Sin país: $ 480.000,00 (40.0%)</title>",
	} {
		if !strings.Contains(oobHTML, needle) {
			t.Errorf("ARS OOB HTML missing %q", needle)
		}
	}

	emptyData := BuildPageData("Martino", "martino@example.com", services.AccionesSummary{
		Currency:       "USD",
		TotalPositions: 0,
	}, services.AccionesOptions{Currency: "USD"}, now)

	if len(emptyData.Charts) != 0 {
		t.Fatalf("expected 0 charts for empty portfolio, got %d", len(emptyData.Charts))
	}

	var emptyBuf bytes.Buffer
	if err := AccionesPage(emptyData).Render(context.Background(), &emptyBuf); err != nil {
		t.Fatalf("AccionesPage empty render failed: %v", err)
	}
	emptyHTML := emptyBuf.String()
	if !strings.Contains(emptyHTML, `id="acciones-graficos"`) {
		t.Errorf("empty page should keep #acciones-graficos container for OOB swaps")
	}
	for _, forbidden := range []string{"POR PAÍS", "POR SECTOR", "POR TICKER"} {
		if strings.Contains(emptyHTML, forbidden) {
			t.Errorf("empty page should not render %q", forbidden)
		}
	}
}

func TestFormatPosicion(t *testing.T) {
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		openedAt time.Time
		want     string
	}{
		{name: "zero", openedAt: time.Time{}, want: "—"},
		{name: "future", openedAt: now.Add(5 * time.Minute), want: "justo ahora"},
		{name: "seconds", openedAt: now.Add(-30 * time.Second), want: "justo ahora"},
		{name: "1 min", openedAt: now.Add(-1 * time.Minute), want: "1 min"},
		{name: "30 min", openedAt: now.Add(-30 * time.Minute), want: "30 min"},
		{name: "59 min", openedAt: now.Add(-59*time.Minute - 50*time.Second), want: "59 min"},
		{name: "1 hs", openedAt: now.Add(-1 * time.Hour), want: "1 hs"},
		{name: "2 hs", openedAt: now.Add(-2 * time.Hour), want: "2 hs"},
		{name: "23 hs", openedAt: now.Add(-23 * time.Hour), want: "23 hs"},
		{name: "1 dia", openedAt: now.Add(-24 * time.Hour), want: "1 día"},
		{name: "2 dias", openedAt: now.Add(-48 * time.Hour), want: "2 días"},
		{name: "29 dias", openedAt: now.Add(-29 * 24 * time.Hour), want: "29 días"},
		{name: "1 mes", openedAt: now.Add(-30 * 24 * time.Hour), want: "1 mes"},
		{name: "2 meses", openedAt: now.Add(-65 * 24 * time.Hour), want: "2 meses"},
		{name: "11 meses y 12 dias compactado", openedAt: now.Add(-(11*30 + 12) * 24 * time.Hour), want: "11 meses"},
		{name: "364 dias tope 11 meses", openedAt: now.Add(-364 * 24 * time.Hour), want: "11 meses"},
		{name: "1 año", openedAt: now.Add(-365 * 24 * time.Hour), want: "1 año"},
		{name: "1 año y varios meses compactado", openedAt: now.Add(-500 * 24 * time.Hour), want: "1 año"},
		{name: "2 años", openedAt: now.Add(-730 * 24 * time.Hour), want: "2 años"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatPosicion(tc.openedAt, now); got != tc.want {
				t.Errorf("FormatPosicion() = %q; want %q", got, tc.want)
			}
		})
	}
}
