package dolarapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"trackinv.com/internal/marketdata"
)

const (
	DefaultEndpoint      = "https://dolarapi.com/v1/dolares"
	DefaultTTL           = 5 * time.Minute
	DefaultRetryCooldown = 30 * time.Second
	DefaultHTTPTimeout   = 4 * time.Second
)

type apiDollarResponse struct {
	Moneda             string  `json:"moneda"`
	Casa               string  `json:"casa"`
	Nombre             string  `json:"nombre"`
	Compra             float64 `json:"compra"`
	Venta              float64 `json:"venta"`
	FechaActualizacion string  `json:"fechaActualizacion"`
}

type dollarSpec struct {
	casa  string
	code  string
	label string
}

var canonicalDollars = []dollarSpec{
	{casa: "oficial", code: "oficial", label: "OFICIAL"},
	{casa: "blue", code: "blue", label: "BLUE"},
	{casa: "bolsa", code: "mep", label: "MEP"},
	{casa: "contadoconliqui", code: "ccl", label: "CCL"},
	{casa: "cripto", code: "cripto", label: "CRIPTO"},
}

type Option func(*Client)

func WithEndpoint(endpoint string) Option {
	return func(c *Client) {
		if strings.TrimSpace(endpoint) != "" {
			c.endpoint = endpoint
		}
	}
}

func WithTTL(ttl time.Duration) Option {
	return func(c *Client) {
		if ttl > 0 {
			c.ttl = ttl
		}
	}
}

func WithRetryCooldown(d time.Duration) Option {
	return func(c *Client) {
		if d > 0 {
			c.retryCooldown = d
		}
	}
}

func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// Client combina cotizaciones reales de dólares desde DolarAPI (con caché TTL y fallback)
// con un Provider subyacente para cotizaciones de acciones, bonos y cripto.
type Client struct {
	fallback      marketdata.Provider
	endpoint      string
	ttl           time.Duration
	retryCooldown time.Duration
	httpClient    *http.Client

	mu          sync.RWMutex
	fetchMu     sync.Mutex
	cached      []marketdata.DollarQuote
	fetchedAt   time.Time
	lastAttempt time.Time
}

func NewClient(fallback marketdata.Provider, opts ...Option) *Client {
	c := &Client{
		fallback:      fallback,
		endpoint:      DefaultEndpoint,
		ttl:           DefaultTTL,
		retryCooldown: DefaultRetryCooldown,
		httpClient: &http.Client{
			Timeout: DefaultHTTPTimeout,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Client) GetQuote(ctx context.Context, symbol string) (marketdata.Quote, error) {
	if c.fallback != nil {
		return c.fallback.GetQuote(ctx, symbol)
	}
	return marketdata.Quote{Symbol: strings.ToUpper(strings.TrimSpace(symbol))}, nil
}

func (c *Client) GetUSDRate(ctx context.Context) (float64, error) {
	quotes, err := c.GetDollarRates(ctx)
	if err == nil {
		if q, ok := marketdata.FindDollarQuote(quotes, marketdata.DefaultDollarCode); ok && q.EffectiveRate() > 0 {
			return q.EffectiveRate(), nil
		}
		for _, q := range quotes {
			if q.EffectiveRate() > 0 {
				return q.EffectiveRate(), nil
			}
		}
	}
	if c.fallback != nil {
		return c.fallback.GetUSDRate(ctx)
	}
	return 1450.0, nil
}

func (c *Client) GetDollarRates(ctx context.Context) ([]marketdata.DollarQuote, error) {
	now := time.Now()

	c.mu.RLock()
	if len(c.cached) > 0 && now.Sub(c.fetchedAt) < c.ttl {
		out := cloneDollarQuotes(c.cached)
		c.mu.RUnlock()
		return out, nil
	}
	if !c.lastAttempt.IsZero() && now.Sub(c.lastAttempt) < c.retryCooldown {
		if len(c.cached) > 0 {
			out := cloneDollarQuotes(c.cached)
			c.mu.RUnlock()
			return out, nil
		}
		c.mu.RUnlock()
		return c.fallbackDollarQuotes(ctx), nil
	}
	c.mu.RUnlock()

	c.fetchMu.Lock()
	defer c.fetchMu.Unlock()

	now = time.Now()
	c.mu.RLock()
	if len(c.cached) > 0 && now.Sub(c.fetchedAt) < c.ttl {
		out := cloneDollarQuotes(c.cached)
		c.mu.RUnlock()
		return out, nil
	}
	if !c.lastAttempt.IsZero() && now.Sub(c.lastAttempt) < c.retryCooldown {
		if len(c.cached) > 0 {
			out := cloneDollarQuotes(c.cached)
			c.mu.RUnlock()
			return out, nil
		}
		c.mu.RUnlock()
		return c.fallbackDollarQuotes(ctx), nil
	}
	c.mu.RUnlock()

	fetched, err := c.fetchFromAPI(ctx)
	now = time.Now()
	if err != nil {
		slog.Warn("no se pudieron obtener cotizaciones de DolarAPI; usando caché/fallback", "err", err)
		c.mu.Lock()
		c.lastAttempt = now
		stale := cloneDollarQuotes(c.cached)
		c.mu.Unlock()
		if len(stale) > 0 {
			return stale, nil
		}
		return c.fallbackDollarQuotes(ctx), nil
	}

	c.mu.Lock()
	c.cached = fetched
	c.fetchedAt = now
	c.lastAttempt = now
	out := cloneDollarQuotes(c.cached)
	c.mu.Unlock()

	return out, nil
}

func (c *Client) fetchFromAPI(ctx context.Context) ([]marketdata.DollarQuote, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "TrackInv/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("dolarapi respondió HTTP %d", resp.StatusCode)
	}

	var raw []apiDollarResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("error decodificando respuesta de dolarapi: %w", err)
	}

	byCasa := make(map[string]apiDollarResponse, len(raw))
	for _, item := range raw {
		casa := strings.ToLower(strings.TrimSpace(item.Casa))
		if casa != "" {
			byCasa[casa] = item
		}
	}

	quotes := make([]marketdata.DollarQuote, 0, len(canonicalDollars))
	for _, spec := range canonicalDollars {
		item, ok := byCasa[spec.casa]
		if !ok {
			continue
		}
		if item.Venta <= 0 && item.Compra <= 0 {
			continue
		}
		updatedAt := parseTimestamp(item.FechaActualizacion)
		if updatedAt.IsZero() {
			updatedAt = time.Now()
		}
		quotes = append(quotes, marketdata.DollarQuote{
			Code:      spec.code,
			Label:     spec.label,
			Compra:    item.Compra,
			Venta:     item.Venta,
			UpdatedAt: updatedAt,
		})
	}

	if len(quotes) == 0 {
		return nil, fmt.Errorf("dolarapi no devolvió cotizaciones válidas")
	}

	return quotes, nil
}

func (c *Client) fallbackDollarQuotes(ctx context.Context) []marketdata.DollarQuote {
	if c.fallback != nil {
		if dp, ok := c.fallback.(marketdata.DollarRatesProvider); ok {
			if quotes, err := dp.GetDollarRates(ctx); err == nil && len(quotes) > 0 {
				return quotes
			}
		}
		if rate, err := c.fallback.GetUSDRate(ctx); err == nil && rate > 0 {
			return marketdata.DefaultFallbackDollarQuotes(rate)
		}
	}
	return marketdata.DefaultFallbackDollarQuotes(1450.0)
}

func parseTimestamp(raw string) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return time.Time{}
}

func cloneDollarQuotes(src []marketdata.DollarQuote) []marketdata.DollarQuote {
	if len(src) == 0 {
		return nil
	}
	dst := make([]marketdata.DollarQuote, len(src))
	copy(dst, src)
	return dst
}
