package services

import (
	"context"
	"sort"
	"strings"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/marketdata"
)

type CriptoOptions struct {
	Currency string // "USD" | "ARS"
	Search   string
	SortBy   string
	SortDir  string
}

type CriptoPosition struct {
	Ticker         string
	Nombre         string
	Cantidad       float64
	PPC            float64
	Precio         float64
	Tenencia       float64
	TenenciaUSD    float64
	TenenciaARS    float64
	Costo          float64
	PesoCarteraPct float64
	GP             float64
	RendimientoPct float64
	OpenedAt       time.Time
}

type StablecoinItem struct {
	Ticker   string
	Cantidad float64
}

type CriptoSummary struct {
	Currency            string
	USDRate             float64
	TotalTenencia       float64
	TotalTenenciaUSD    float64
	TotalTenenciaARS    float64
	TotalCosto          float64
	TotalGP             float64
	TotalRendimientoPct float64
	TopGanador          TopMover
	TopPerdedor         TopMover
	Positions           []CriptoPosition
	Stablecoins         []StablecoinItem
	TotalStablecoinsUSD float64
}

func NormalizeCriptoOptions(opts CriptoOptions) CriptoOptions {
	currency := strings.ToUpper(strings.TrimSpace(opts.Currency))
	if currency != "ARS" {
		currency = "USD"
	}
	sortBy := strings.ToLower(strings.TrimSpace(opts.SortBy))
	switch sortBy {
	case "ticker", "ppc", "cantidad", "precio", "tenencia", "peso", "gp", "rendimiento", "posicion":
	default:
		sortBy = "tenencia"
	}
	sortDir := strings.ToLower(strings.TrimSpace(opts.SortDir))
	if sortDir != "asc" && sortDir != "desc" {
		sortDir = "desc"
	}
	return CriptoOptions{
		Currency: currency,
		Search:   strings.TrimSpace(opts.Search),
		SortBy:   sortBy,
		SortDir:  sortDir,
	}
}

func BuildCriptoSummary(
	ctx context.Context,
	ops []sqlc.GetCriptoOperacionesRow,
	stables []sqlc.GetStablecoinsByUserRow,
	provider marketdata.Provider,
	opts CriptoOptions,
) (CriptoSummary, error) {
	opts = NormalizeCriptoOptions(opts)

	usdRate := 1450.0
	if provider != nil {
		if r, err := provider.GetUSDRate(ctx); err == nil && r > 0 {
			usdRate = r
		}
	}

	byTicker := make(map[string]*positionAccumulator)
	order := make([]string, 0)

	for _, op := range ops {
		acc, exists := byTicker[op.Ticker]
		if !exists {
			acc = &positionAccumulator{
				ticker: op.Ticker,
				nombre: op.Nombre,
				ratio:  1,
			}
			byTicker[op.Ticker] = acc
			order = append(order, op.Ticker)
		}

		opQty := parseFloatOrDefault(op.Cantidad, 0)
		totalUSD := parseFloatOrDefault(op.TotalUsd, 0)
		totalARS := parseFloatOrDefault(op.TotalArs, 0)

		switch op.Operation {
		case "Compra":
			if acc.qty <= 1e-9 {
				acc.openedAt = op.Fecha
			}
			acc.qty += opQty
			acc.costUSD += totalUSD
			acc.costARS += totalARS
		case "Venta":
			if acc.qty > 1e-9 {
				avgUSD := acc.costUSD / acc.qty
				avgARS := acc.costARS / acc.qty
				acc.qty -= opQty
				if acc.qty <= 1e-9 {
					acc.qty = 0
					acc.costUSD = 0
					acc.costARS = 0
					acc.openedAt = time.Time{}
				} else {
					acc.costUSD = acc.qty * avgUSD
					acc.costARS = acc.qty * avgARS
				}
			}
		}
	}

	all := make([]CriptoPosition, 0, len(order))
	var totalTenencia, totalTenenciaUSD, totalTenenciaARS, totalCosto float64

	for _, ticker := range order {
		acc := byTicker[ticker]
		if acc.qty <= 1e-8 {
			continue
		}

		quote := marketdata.Quote{Symbol: ticker}
		if provider != nil {
			if q, err := provider.GetQuote(ctx, ticker); err == nil {
				quote = q
			}
		}

		tenUSD := acc.qty * quote.Price
		tenARS := tenUSD * usdRate

		var ppc, precio, costo, tenencia float64
		if opts.Currency == "ARS" {
			costo = acc.costARS
			ppc = costo / acc.qty
			precio = quote.Price * usdRate
			tenencia = tenARS
		} else {
			costo = acc.costUSD
			ppc = costo / acc.qty
			precio = quote.Price
			tenencia = tenUSD
		}

		gp := tenencia - costo
		rendPct := 0.0
		if costo > 0 {
			rendPct = (gp / costo) * 100
		}

		totalTenencia += tenencia
		totalTenenciaUSD += tenUSD
		totalTenenciaARS += tenARS
		totalCosto += costo

		all = append(all, CriptoPosition{
			Ticker:         acc.ticker,
			Nombre:         acc.nombre,
			Cantidad:       acc.qty,
			PPC:            ppc,
			Precio:         precio,
			Tenencia:       tenencia,
			TenenciaUSD:    tenUSD,
			TenenciaARS:    tenARS,
			Costo:          costo,
			GP:             gp,
			RendimientoPct: rendPct,
			OpenedAt:       acc.openedAt,
		})
	}

	summary := CriptoSummary{
		Currency:         opts.Currency,
		USDRate:          usdRate,
		TotalTenencia:    totalTenencia,
		TotalTenenciaUSD: totalTenenciaUSD,
		TotalTenenciaARS: totalTenenciaARS,
		TotalCosto:       totalCosto,
		TotalGP:          totalTenencia - totalCosto,
	}
	if totalCosto > 0 {
		summary.TotalRendimientoPct = (summary.TotalGP / totalCosto) * 100
	}

	for i := range all {
		if totalTenencia > 0 {
			all[i].PesoCarteraPct = (all[i].Tenencia / totalTenencia) * 100
		}
		p := all[i]
		if !summary.TopGanador.HasData || p.RendimientoPct > summary.TopGanador.VarDiariaPct {
			summary.TopGanador = TopMover{
				HasData:      true,
				Ticker:       p.Ticker,
				Nombre:       p.Nombre,
				VarDiariaPct: p.RendimientoPct,
			}
		}
		if !summary.TopPerdedor.HasData || p.RendimientoPct < summary.TopPerdedor.VarDiariaPct {
			summary.TopPerdedor = TopMover{
				HasData:      true,
				Ticker:       p.Ticker,
				Nombre:       p.Nombre,
				VarDiariaPct: p.RendimientoPct,
			}
		}
	}

	// Search filter
	filtered := all
	if opts.Search != "" {
		needle := strings.ToLower(opts.Search)
		filtered = make([]CriptoPosition, 0, len(all))
		for _, p := range all {
			if strings.Contains(strings.ToLower(p.Ticker), needle) ||
				strings.Contains(strings.ToLower(p.Nombre), needle) {
				filtered = append(filtered, p)
			}
		}
	}

	asc := opts.SortDir == "asc"
	sort.SliceStable(filtered, func(i, j int) bool {
		a, b := filtered[i], filtered[j]
		var cmp int
		switch opts.SortBy {
		case "ticker":
			cmp = strings.Compare(strings.ToLower(a.Ticker), strings.ToLower(b.Ticker))
		case "ppc":
			cmp = compareFloat(a.PPC, b.PPC)
		case "cantidad":
			cmp = compareFloat(a.Cantidad, b.Cantidad)
		case "precio":
			cmp = compareFloat(a.Precio, b.Precio)
		case "peso":
			cmp = compareFloat(a.PesoCarteraPct, b.PesoCarteraPct)
		case "gp":
			cmp = compareFloat(a.GP, b.GP)
		case "rendimiento":
			cmp = compareFloat(a.RendimientoPct, b.RendimientoPct)
		case "posicion":
			if a.OpenedAt.Before(b.OpenedAt) {
				cmp = 1
			} else if a.OpenedAt.After(b.OpenedAt) {
				cmp = -1
			}
		default:
			cmp = compareFloat(a.Tenencia, b.Tenencia)
		}
		if cmp == 0 {
			return a.Ticker < b.Ticker
		}
		if asc {
			return cmp < 0
		}
		return cmp > 0
	})
	summary.Positions = filtered

	stableItems := make([]StablecoinItem, 0, len(stables))
	for _, s := range stables {
		qty := parseFloatOrDefault(s.Cantidad, 0)
		if qty <= 0 {
			continue
		}
		stableItems = append(stableItems, StablecoinItem{
			Ticker:   s.Ticker,
			Cantidad: qty,
		})
		summary.TotalStablecoinsUSD += qty
	}
	summary.Stablecoins = stableItems

	return summary, nil
}
