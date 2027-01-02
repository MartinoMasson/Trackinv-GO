package mock

import (
	"context"
	"strings"

	"trackinv.com/internal/marketdata"
)

type Client struct{}

var mockQuotes = map[string]marketdata.Quote{
	// Acciones / CEDEARs (USD por acción)
	"BRK.B": {Symbol: "BRK.B", Price: 586.57, ChangePercent: -0.81},
	"GOOGL": {Symbol: "GOOGL", Price: 280.49, ChangePercent: -0.55},
	"IBIT":  {Symbol: "IBIT", Price: 27.86, ChangePercent: 2.05},
	"NVDA":  {Symbol: "NVDA", Price: 134.53, ChangePercent: -1.57},
	"AAPL":  {Symbol: "AAPL", Price: 229.80, ChangePercent: 0.64},
	"MSFT":  {Symbol: "MSFT", Price: 425.10, ChangePercent: 0.42},
	"META":  {Symbol: "META", Price: 598.40, ChangePercent: 1.12},
	"SPY":   {Symbol: "SPY", Price: 592.30, ChangePercent: -0.18},
	"MELI":  {Symbol: "MELI", Price: 1980.00, ChangePercent: 1.45},
	"KO":    {Symbol: "KO", Price: 62.45, ChangePercent: 0.25},
	"AMZN":  {Symbol: "AMZN", Price: 215.30, ChangePercent: 0.91},
	"TSLA":  {Symbol: "TSLA", Price: 342.10, ChangePercent: -1.22},
	"YPFD":  {Symbol: "YPFD", Price: 38.40, ChangePercent: 1.85},
	"GGAL":  {Symbol: "GGAL", Price: 61.20, ChangePercent: 1.10},
	"PAMP":  {Symbol: "PAMP", Price: 78.50, ChangePercent: 0.55},

	// Criptomonedas (USD/USDT por unidad)
	"BTC":   {Symbol: "BTC", Price: 94250.00, ChangePercent: 1.84},
	"ETH":   {Symbol: "ETH", Price: 3380.50, ChangePercent: 1.15},
	"SOL":   {Symbol: "SOL", Price: 192.40, ChangePercent: 3.12},
	"BNB":   {Symbol: "BNB", Price: 685.20, ChangePercent: 0.45},
	"ADA":   {Symbol: "ADA", Price: 0.89, ChangePercent: -1.30},
	"XRP":   {Symbol: "XRP", Price: 2.18, ChangePercent: 2.40},
	"LINK":  {Symbol: "LINK", Price: 22.75, ChangePercent: -0.65},
	"DOT":   {Symbol: "DOT", Price: 7.45, ChangePercent: -0.95},

	// Renta Fija / Bonos / ONs (precio por cada 100 VN en USD)
	"AL30":  {Symbol: "AL30", Price: 68.50, ChangePercent: 0.45},
	"GD30":  {Symbol: "GD30", Price: 71.20, ChangePercent: 0.32},
	"GD35":  {Symbol: "GD35", Price: 65.80, ChangePercent: 0.28},
	"AE38":  {Symbol: "AE38", Price: 69.10, ChangePercent: -0.15},
	"AL35":  {Symbol: "AL35", Price: 64.90, ChangePercent: 0.19},
	"DNCAO": {Symbol: "DNCAO", Price: 101.40, ChangePercent: 0.12},
	"YMCQO": {Symbol: "YMCQO", Price: 103.20, ChangePercent: 0.08},
	"YMCHO": {Symbol: "YMCHO", Price: 102.60, ChangePercent: 0.05},
	"BPO27": {Symbol: "BPO27", Price: 94.30, ChangePercent: 0.22},
	"TX26":  {Symbol: "TX26", Price: 112.50, ChangePercent: 0.35},
}

func (c *Client) GetQuote(
	ctx context.Context,
	symbol string,
) (marketdata.Quote, error) {
	upper := strings.ToUpper(strings.TrimSpace(symbol))
	if q, ok := mockQuotes[upper]; ok {
		return q, nil
	}
	return marketdata.Quote{
		Symbol:        upper,
		Price:         100.00,
		ChangePercent: 0.0,
	}, nil
}

func (c *Client) GetUSDRate(ctx context.Context) (float64, error) {
	return 1450.0, nil
}

func (c *Client) GetDollarRates(ctx context.Context) ([]marketdata.DollarQuote, error) {
	return marketdata.DefaultFallbackDollarQuotes(1450.0), nil
}
