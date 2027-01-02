package operation

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestFormatARDecimal(t *testing.T) {
	tests := []struct {
		raw      string
		decimals int
		want     string
	}{
		{"10160.0000", 2, "10.160,00"},
		{"254000.0000", 2, "254.000,00"},
		{"1976611.5500", 2, "1.976.611,55"},
		{"0.8300", 2, "0,83"},
		{"145.8900", 2, "145,89"},
	}

	for _, tc := range tests {
		got := FormatARDecimal(tc.raw, tc.decimals)
		if got != tc.want {
			t.Errorf("FormatARDecimal(%q, %d) = %q; want %q", tc.raw, tc.decimals, got, tc.want)
		}
	}
}

func TestFormatARQuantity(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{"25.00000000", "25"},
		{"400.00000000", "400"},
		{"0.02580000", "0,0258"},
		{"0.00320000", "0,0032"},
		{"1250.50000000", "1.250,5"},
	}

	for _, tc := range tests {
		got := FormatARQuantity(tc.raw)
		if got != tc.want {
			t.Errorf("FormatARQuantity(%q) = %q; want %q", tc.raw, got, tc.want)
		}
	}
}

func TestFormatDiasTranscurridos(t *testing.T) {
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
	tests := []struct {
		fecha time.Time
		want  string
	}{
		{time.Time{}, "—"},
		{now.Add(2 * time.Minute), "justo ahora"},
		{now.Add(-30 * time.Second), "justo ahora"},
		{now.Add(-1 * time.Minute), "1 min"},
		{now.Add(-30 * time.Minute), "30 min"},
		{now.Add(-1 * time.Hour), "1 hs"},
		{now.Add(-5 * time.Hour), "5 hs"},
		{time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC), "1 día"},
		{time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC), "3 días"},
		{time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC), "27 días"},
		{time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC), "1 mes"},
		{time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC), "2 meses"},
		{now.Add(-(11*30 + 12) * 24 * time.Hour), "11 meses"},
		{now.Add(-364 * 24 * time.Hour), "11 meses"},
		{now.Add(-365 * 24 * time.Hour), "1 año"},
		{now.Add(-730 * 24 * time.Hour), "2 años"},
	}

	for _, tc := range tests {
		got := FormatDiasTranscurridos(tc.fecha, now)
		if got != tc.want {
			t.Errorf("FormatDiasTranscurridos(%v) = %q; want %q", tc.fecha, got, tc.want)
		}
	}
}

func TestFilterValuesQueryURL(t *testing.T) {
	f := FilterValues{
		Ticker:     "NVDA",
		Tipo:       "Compra",
		FechaDesde: "2026-11-01",
	}

	got := f.QueryURL(2)
	want := "/operaciones?fecha_desde=2026-11-01&page=2&ticker=NVDA&tipo=Compra"
	if got != want {
		t.Errorf("QueryURL(2) = %q; want %q", got, want)
	}
	if f.ActiveCount() != 3 {
		t.Errorf("ActiveCount() = %d; want 3", f.ActiveCount())
	}
}

func TestRenderOperationsPageAndPartial(t *testing.T) {
	data := PageData{
		UserName:  "Martino",
		UserEmail: "martino@example.com",
		TodayISO:  "2027-01-01",
		Filters: FilterValues{
			Ticker:     "NVDA",
			Tipo:       "Compra",
			FechaDesde: "2026-12-01",
			FechaHasta: "2026-12-31",
		},
		TotalCount: 1,
		Page:       1,
		PageSize:   20,
		TotalPages: 1,
		Operations: []OperationRow{
			{
				ID:               1,
				FechaFmt:         "29 / 12 / 2026",
				Tipo:             "Compra",
				Ticker:           "NVDA",
				InstrumentoLabel: "Acción / Cedears",
				PrecioFmt:        "10.160,00",
				CantidadFmt:      "25",
				TotalARSFmt:      "254.000,00",
				TotalUSDFmt:      "145,89",
				DiasFmt:          "3 días",
			},
		},
	}

	var fullBuf bytes.Buffer
	if err := OperationsPage(data).Render(context.Background(), &fullBuf); err != nil {
		t.Fatalf("OperationsPage render failed: %v", err)
	}
	fullHTML := fullBuf.String()
	for _, needle := range []string{
		"CARGAR OPERACIÓN",
		"HISTORIAL",
		"(1 OPERACIÓN)",
		`id="filtros-toggle"`,
		`id="operaciones-filtros-panel"`,
		`name="ticker"`,
		`name="tipo"`,
		`name="fecha_desde"`,
		`name="fecha_hasta"`,
		`hx-get="/operaciones"`,
		"29 / 12 / 2026",
		"NVDA",
		"Acción / Cedears",
		"$ 254.000,00",
		"USD 145,89",
		"3 días",
	} {
		if !strings.Contains(fullHTML, needle) {
			t.Errorf("full page HTML missing %q", needle)
		}
	}
	for _, forbidden := range []string{`name="min_ars"`, `name="max_ars"`, `name="min_usd"`, `name="max_usd"`} {
		if strings.Contains(fullHTML, forbidden) {
			t.Errorf("full page HTML should not contain %q", forbidden)
		}
	}

	// Sin filtros activos, el panel arranca oculto (colapsado)
	collapsedData := data
	collapsedData.Filters = FilterValues{}
	var collapsedBuf bytes.Buffer
	if err := OperationsPage(collapsedData).Render(context.Background(), &collapsedBuf); err != nil {
		t.Fatalf("collapsed OperationsPage render failed: %v", err)
	}
	collapsedHTML := collapsedBuf.String()
	if !strings.Contains(collapsedHTML, `aria-expanded="false"`) {
		t.Errorf("expected aria-expanded=\"false\" when no filters active")
	}
	if !strings.Contains(collapsedHTML, `id="operaciones-filtros-panel" class="mb-5 hidden"`) {
		t.Errorf("expected filter panel to be hidden by default when no filters active")
	}

	var partialBuf bytes.Buffer
	if err := OperationsTablePartial(data, true).Render(context.Background(), &partialBuf); err != nil {
		t.Fatalf("OperationsTablePartial render failed: %v", err)
	}
	partialHTML := partialBuf.String()
	if !strings.Contains(partialHTML, `hx-swap-oob="true"`) {
		t.Errorf("partial HTML missing OOB count swap")
	}
	if !strings.Contains(partialHTML, `id="operaciones-historial"`) {
		t.Errorf("partial HTML missing #operaciones-historial")
	}
	if !strings.Contains(partialHTML, `id="filtros-active-badge"`) {
		t.Errorf("partial HTML missing OOB active badge")
	}
}

func TestTickerOptionHelpers(t *testing.T) {
	if (TickerOption{Ticker: "NVDA", Nombre: "NVIDIA Corporation"}).ShowNombre() != true {
		t.Errorf("expected ShowNombre() true when Nombre differs from Ticker")
	}
	if (TickerOption{Ticker: "NVDA", Nombre: "nvda"}).ShowNombre() != false {
		t.Errorf("expected ShowNombre() false when Nombre equals Ticker ignoring case")
	}
	if (TickerOption{Ticker: "NVDA", Nombre: ""}).ShowNombre() != false {
		t.Errorf("expected ShowNombre() false when Nombre is empty")
	}

	if got := (TickerOption{UsoCount: 0}).UsoLabel(); got != "" {
		t.Errorf("UsoLabel(0) = %q; want empty", got)
	}
	if got := (TickerOption{UsoCount: 1}).UsoLabel(); got != "1 op" {
		t.Errorf("UsoLabel(1) = %q; want %q", got, "1 op")
	}
	if got := (TickerOption{UsoCount: 4}).UsoLabel(); got != "4 ops" {
		t.Errorf("UsoLabel(4) = %q; want %q", got, "4 ops")
	}
}

func TestRenderTickerDropdownOrderAndAttributes(t *testing.T) {
	data := PageData{
		UserName:  "Martino",
		UserEmail: "martino@example.com",
		TodayISO:  "2027-01-01",
		TickerOptions: []TickerOption{
			{
				Ticker:           "BTC",
				Nombre:           "Bitcoin",
				Instrumento:      "Criptomonedas",
				InstrumentoLabel: "Cripto",
				UsoCount:         3,
			},
			{
				Ticker:           "AL30",
				Nombre:           "Bonar 2030 (Ley Argentina)",
				Instrumento:      "RentaFija",
				InstrumentoLabel: "Renta Fija",
				UsoCount:         1,
			},
			{
				Ticker:           "CUSTOM1",
				Nombre:           "CUSTOM1",
				Instrumento:      "Acciones",
				InstrumentoLabel: "Acción / Cedears",
				UsoCount:         0,
			},
			{
				Ticker:           "AAPL",
				Nombre:           "Apple Inc.",
				Instrumento:      "Acciones",
				InstrumentoLabel: "Acción / Cedears",
				UsoCount:         0,
			},
		},
	}

	var buf bytes.Buffer
	if err := CargarOperacionCard(data).Render(context.Background(), &buf); err != nil {
		t.Fatalf("CargarOperacionCard render failed: %v", err)
	}
	html := buf.String()

	for _, needle := range []string{
		`id="op-ticker"`,
		`autocomplete="off"`,
		`aria-controls="op-ticker-dropdown"`,
		`id="op-ticker-dropdown"`,
		`border-border-strong bg-[var(--toast-bg)]`,
		`backdrop-blur-md [box-shadow:var(--panel-shadow)]`,
		`data-ticker="BTC"`,
		`data-instrumento="Criptomonedas"`,
		`data-ticker="AL30"`,
		`data-instrumento="RentaFija"`,
		`data-ticker="CUSTOM1"`,
		`data-instrumento="Acciones"`,
		`data-ticker="AAPL"`,
		`3 ops`,
		`1 op`,
		`Bitcoin`,
		`Bonar 2030 (Ley Argentina)`,
		`Apple Inc.`,
		`Cripto`,
		`Renta Fija`,
		`Acción / Cedears`,
	} {
		if !strings.Contains(html, needle) {
			t.Errorf("CargarOperacionCard HTML missing %q", needle)
		}
	}

	// Verificar que CUSTOM1 (Nombre == Ticker) no renderice el párrafo duplicado de nombre
	if strings.Contains(html, `<p class="truncate text-xs text-muted-foreground">CUSTOM1</p>`) {
		t.Errorf("should not render redundant subtitle when Nombre equals Ticker")
	}

	// Verificar que se mantiene el orden exacto (más usados primero)
	idxBTC := strings.Index(html, `data-ticker="BTC"`)
	idxAL30 := strings.Index(html, `data-ticker="AL30"`)
	idxCustom := strings.Index(html, `data-ticker="CUSTOM1"`)
	idxAAPL := strings.Index(html, `data-ticker="AAPL"`)
	if !(idxBTC >= 0 && idxBTC < idxAL30 && idxAL30 < idxCustom && idxCustom < idxAAPL) {
		t.Errorf("unexpected dropdown order: BTC=%d AL30=%d CUSTOM1=%d AAPL=%d", idxBTC, idxAL30, idxCustom, idxAAPL)
	}
}
