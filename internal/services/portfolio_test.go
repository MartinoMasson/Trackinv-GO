package services

import (
	"context"
	"math"
	"testing"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/marketdata"
)

func TestComputeRealizados_WeightedAverageSale(t *testing.T) {
	ops := []sqlc.GetAllOperationsByUserRow{
		{
			ID: 1, Ticker: "AAPL", Instrumento: "Acciones", Operation: "Compra",
			Cantidad: "10", TotalUsd: "1000", TotalArs: "1000000",
			Fecha: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			ID: 2, Ticker: "AAPL", Instrumento: "Acciones", Operation: "Venta",
			Cantidad: "4", TotalUsd: "600", TotalArs: "660000",
			Fecha: time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC),
		},
	}

	res := ComputeRealizados(ops, RealizadosFilter{Ticker: "aap"})
	if res.TotalCount != 1 {
		t.Fatalf("TotalCount = %d; want 1", res.TotalCount)
	}
	item := res.Items[0]
	if math.Abs(item.CostoUSD-400) > 1e-4 {
		t.Errorf("CostoUSD = %f; want 400", item.CostoUSD)
	}
	if math.Abs(item.UtilidadUSD-200) > 1e-4 {
		t.Errorf("UtilidadUSD = %f; want 200", item.UtilidadUSD)
	}
	if math.Abs(item.RendimientoUSD-50) > 1e-2 {
		t.Errorf("RendimientoUSD = %f; want 50", item.RendimientoUSD)
	}
	if item.DiasTenencia != 40 {
		t.Errorf("DiasTenencia = %d; want 40", item.DiasTenencia)
	}
}

func TestBuildCriptoAndRentaFijaAndDashboard(t *testing.T) {
	provider := &stubMarketData{
		usdRate: 1450,
		quotes: map[string]marketdata.Quote{
			"BTC":  {Symbol: "BTC", Price: 100000, ChangePercent: 2.0},
			"AL30": {Symbol: "AL30", Price: 70, ChangePercent: 0.5},
		},
	}
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	criptoOps := []sqlc.GetCriptoOperacionesRow{
		{
			ID: 1, Ticker: "BTC", Nombre: "Bitcoin", Operation: "Compra",
			Cantidad: "0.01", TotalUsd: "800", TotalArs: "1160000",
			Fecha: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		},
	}
	stables := []sqlc.GetStablecoinsByUserRow{
		{Ticker: "USDT", Cantidad: "500"},
	}

	cSum, err := BuildCriptoSummary(context.Background(), criptoOps, stables, provider, CriptoOptions{Currency: "USD"})
	if err != nil {
		t.Fatalf("BuildCriptoSummary error: %v", err)
	}
	if math.Abs(cSum.TotalTenenciaUSD-1000) > 1e-2 {
		t.Errorf("Cripto TotalTenenciaUSD = %f; want 1000", cSum.TotalTenenciaUSD)
	}
	if math.Abs(cSum.TotalStablecoinsUSD-500) > 1e-2 {
		t.Errorf("TotalStablecoinsUSD = %f; want 500", cSum.TotalStablecoinsUSD)
	}

	rfOps := []sqlc.GetRentaFijaOperacionesRow{
		{
			ID: 2, Ticker: "AL30", Nombre: "Bonar 2030", Operation: "Compra",
			MonedaPrecio: "USD", Cantidad: "1000", TotalUsd: "600", TotalArs: "870000",
			Fecha: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		},
	}
	rfPagos := []sqlc.GetPagosRentaFijaByUserRow{
		{
			ID: 1, RentaFijaTicker: "AL30", Fecha: time.Date(2027, 7, 9, 0, 0, 0, 0, time.UTC),
			Renta: "50", Amortizacion: "800", Moneda: "USD",
		},
	}

	rfSum, err := BuildRentaFijaSummary(context.Background(), rfOps, nil, rfPagos, provider, "ALL", now)
	if err != nil {
		t.Fatalf("BuildRentaFijaSummary error: %v", err)
	}
	if math.Abs(rfSum.CapitalUSD-700) > 1e-2 {
		t.Errorf("RF CapitalUSD = %f; want 700", rfSum.CapitalUSD)
	}
	if !rfSum.ProximoPago.HasData || rfSum.ProximoPago.Ticker != "AL30" {
		t.Errorf("expected ProximoPago AL30, got %+v", rfSum.ProximoPago)
	}

	dash, err := BuildDashboardSummary(context.Background(), DashboardInputs{
		UserInfo: sqlc.GetUserDashboardInfoRow{
			ID: 1, Name: "Martino", LiquidezArs: "145000", LiquidezUsd: "100",
		},
		CriptoOps:      criptoOps,
		RentaFijaOps:   rfOps,
		RentaFijaPagos: rfPagos,
		Stablecoins:    stables,
		Depositos: []sqlc.GetDepositosByUserRow{
			{ID: 1, Fecha: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), MontoUsd: "2000", MontoArs: "2900000"},
		},
	}, provider, "USD", "1A", now)
	if err != nil {
		t.Fatalf("BuildDashboardSummary error: %v", err)
	}
	// 1000 BTC + 500 USDT + 700 AL30 + (100 + 145000/1450 = 200) liquidez = 2400 USD
	if math.Abs(dash.CapitalUSD-2400) > 1e-2 {
		t.Errorf("Dashboard CapitalUSD = %f; want 2400", dash.CapitalUSD)
	}
	if math.Abs(dash.RendimientoBrutoUSD-400) > 1e-2 {
		t.Errorf("Dashboard RendimientoBrutoUSD = %f; want 400", dash.RendimientoBrutoUSD)
	}
}

type stubDollarProvider struct {
	stubMarketData
	dollars []marketdata.DollarQuote
}

func (s *stubDollarProvider) GetDollarRates(_ context.Context) ([]marketdata.DollarQuote, error) {
	return s.dollars, nil
}

func TestBuildDashboardSummary_DynamicDollarReference(t *testing.T) {
	ts := time.Date(2026, 12, 31, 15, 30, 0, 0, time.UTC)
	provider := &stubDollarProvider{
		stubMarketData: stubMarketData{
			usdRate: 1200,
			quotes: map[string]marketdata.Quote{
				"BTC": {Symbol: "BTC", Price: 100000},
			},
		},
		dollars: []marketdata.DollarQuote{
			{Code: "oficial", Label: "OFICIAL", Compra: 1050, Venta: 1100, UpdatedAt: ts},
			{Code: "blue", Label: "BLUE", Compra: 1280, Venta: 1300, UpdatedAt: ts},
			{Code: "mep", Label: "MEP", Compra: 1190, Venta: 1200, UpdatedAt: ts},
			{Code: "ccl", Label: "CCL", Compra: 1240, Venta: 1250, UpdatedAt: ts},
			{Code: "cripto", Label: "CRIPTO", Compra: 1260, Venta: 1275, UpdatedAt: ts},
		},
	}

	in := DashboardInputs{
		UserInfo: sqlc.GetUserDashboardInfoRow{
			ID: 1, Name: "Martino", LiquidezArs: "0", LiquidezUsd: "100",
		},
		DollarCode: "blue",
	}

	dash, err := BuildDashboardSummary(context.Background(), in, provider, "ARS", "1A", ts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dash.USDRate != 1300 {
		t.Errorf("USDRate = %v; want 1300 (blue)", dash.USDRate)
	}
	if dash.USDRateCode != "blue" || dash.USDRateLabel != "BLUE" {
		t.Errorf("got code=%q label=%q; want blue/BLUE", dash.USDRateCode, dash.USDRateLabel)
	}
	if !dash.DollarRatesLive {
		t.Errorf("expected DollarRatesLive=true")
	}
	if len(dash.DollarQuotes) != 5 {
		t.Errorf("len(DollarQuotes) = %d; want 5", len(dash.DollarQuotes))
	}
	if math.Abs(dash.CapitalARS-130000) > 1e-2 {
		t.Errorf("CapitalARS = %v; want 130000", dash.CapitalARS)
	}
}
