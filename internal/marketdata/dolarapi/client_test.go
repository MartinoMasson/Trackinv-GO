package dolarapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"trackinv.com/internal/marketdata"
	mockmarket "trackinv.com/internal/marketdata/mock"
)

const sampleDolarAPIJSON = `[
  {"moneda":"USD","casa":"oficial","nombre":"Oficial","compra":1120.5,"venta":1160.5,"fechaActualizacion":"2026-12-31T15:00:00.000Z"},
  {"moneda":"USD","casa":"blue","nombre":"Blue","compra":1220,"venta":1240,"fechaActualizacion":"2026-12-31T15:05:00.000Z"},
  {"moneda":"USD","casa":"bolsa","nombre":"Bolsa","compra":1195.2,"venta":1205.8,"fechaActualizacion":"2026-12-31T15:04:00.000Z"},
  {"moneda":"USD","casa":"contadoconliqui","nombre":"Contado con liquidación","compra":1210,"venta":1225.4,"fechaActualizacion":"2026-12-31T15:03:00.000Z"},
  {"moneda":"USD","casa":"mayorista","nombre":"Mayorista","compra":1110,"venta":1115,"fechaActualizacion":"2026-12-31T15:00:00.000Z"},
  {"moneda":"USD","casa":"cripto","nombre":"Cripto","compra":1218,"venta":1235.9,"fechaActualizacion":"2026-12-31T15:06:00.000Z"},
  {"moneda":"USD","casa":"tarjeta","nombre":"Tarjeta","compra":1450,"venta":1508,"fechaActualizacion":"2026-12-31T15:00:00.000Z"}
]`

func TestClient_FetchCacheAndDefaultUSDRate(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleDolarAPIJSON))
	}))
	defer srv.Close()

	client := NewClient(
		&mockmarket.Client{},
		WithEndpoint(srv.URL),
		WithTTL(5*time.Minute),
	)

	quotes, err := client.GetDollarRates(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(quotes) != 5 {
		t.Fatalf("got %d quotes, want 5", len(quotes))
	}

	wantOrder := []struct {
		code  string
		label string
		venta float64
	}{
		{"oficial", "OFICIAL", 1160.5},
		{"blue", "BLUE", 1240},
		{"mep", "MEP", 1205.8},
		{"ccl", "CCL", 1225.4},
		{"cripto", "CRIPTO", 1235.9},
	}
	for i, want := range wantOrder {
		if quotes[i].Code != want.code || quotes[i].Label != want.label || quotes[i].Venta != want.venta {
			t.Errorf("quote[%d] = %+v; want %+v", i, quotes[i], want)
		}
		if !quotes[i].IsLive() {
			t.Errorf("quote[%d] expected IsLive()=true", i)
		}
	}

	// Segunda llamada debe servirse de caché sin golpear el servidor HTTP
	rate, err := client.GetUSDRate(context.Background())
	if err != nil {
		t.Fatalf("unexpected GetUSDRate error: %v", err)
	}
	if rate != 1205.8 {
		t.Errorf("GetUSDRate() = %v; want 1205.8 (MEP venta)", rate)
	}
	if hits.Load() != 1 {
		t.Errorf("server hits = %d; want 1 (cached)", hits.Load())
	}

	// GetQuote delega al fallback (mock)
	q, err := client.GetQuote(context.Background(), "AAPL")
	if err != nil || q.Price <= 0 {
		t.Errorf("expected delegated quote for AAPL, got %+v, err=%v", q, err)
	}
}

func TestClient_StaleCacheFallbackOnAPIError(t *testing.T) {
	var shouldFail atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if shouldFail.Load() {
			http.Error(w, "upstream down", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleDolarAPIJSON))
	}))
	defer srv.Close()

	client := NewClient(
		&mockmarket.Client{},
		WithEndpoint(srv.URL),
		WithTTL(10*time.Millisecond),
		WithRetryCooldown(10*time.Millisecond),
	)

	rate1, err := client.GetUSDRate(context.Background())
	if err != nil || rate1 != 1205.8 {
		t.Fatalf("initial rate = %v, err = %v; want 1205.8", rate1, err)
	}

	shouldFail.Store(true)
	time.Sleep(15 * time.Millisecond)

	// Aunque expire el TTL y falle DolarAPI, debe devolver el último valor cacheado
	rate2, err := client.GetUSDRate(context.Background())
	if err != nil || rate2 != 1205.8 {
		t.Fatalf("stale fallback rate = %v, err = %v; want 1205.8", rate2, err)
	}
}

func TestClient_OfflineFallbackOnInitialFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	client := NewClient(
		&mockmarket.Client{},
		WithEndpoint(srv.URL),
	)

	quotes, err := client.GetDollarRates(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(quotes) != 5 {
		t.Fatalf("got %d fallback quotes, want 5", len(quotes))
	}
	if quotes[0].IsLive() {
		t.Errorf("fallback quote should have IsLive()=false")
	}

	rate, err := client.GetUSDRate(context.Background())
	if err != nil || rate != 1450.0 {
		t.Fatalf("fallback GetUSDRate() = %v, err = %v; want 1450.0", rate, err)
	}

	if _, ok := marketdata.FindDollarQuote(quotes, "ccl"); !ok {
		t.Errorf("expected fallback quotes to include ccl")
	}
}
