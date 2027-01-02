package services

import (
	"context"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/marketdata"
)

var accionesPalette = []string{
	"#4A5567", "#6FA8C7", "#C9BBA0", "#8A94A0", "#A8916B",
	"#B8C2CC", "#5B7A94", "#D9CBAA", "#707C89", "#4E8CAE",
}

type DistributionItem struct {
	Label   string
	Amount  float64
	Percent float64
	Color   string
}

type AccionesOptions struct {
	Currency string // "USD" | "ARS"
	Search   string
	SortBy   string // "tenencia" | "ticker" | "cantidad" | "ppc" | "precio" | "peso" | "gp" | "rendimiento" | "var_diaria" | "sector" | "pais" | "posicion"
	SortDir  string // "asc" | "desc"
}

type AccionPosition struct {
	Ticker         string
	Nombre         string
	Sector         string
	Pais           string
	Cantidad       float64
	PPC            float64
	Precio         float64
	Tenencia       float64
	Costo          float64
	PesoCarteraPct float64
	GP             float64
	RendimientoPct float64
	VarDiariaPct   float64
	OpenedAt       time.Time
}

type TopMover struct {
	HasData      bool
	Ticker       string
	Nombre       string
	VarDiariaPct float64
}

type AccionesSummary struct {
	Currency             string
	USDRate              float64
	TotalPositions       int
	TotalTenencia        float64
	TotalCosto           float64
	TotalGP              float64
	TotalRendimientoPct  float64
	RendimientoDiarioPct float64
	TopGanador           TopMover
	TopPerdedor          TopMover
	ByPais               []DistributionItem
	BySector             []DistributionItem
	ByTicker             []DistributionItem
	Positions            []AccionPosition
}

type positionAccumulator struct {
	ticker   string
	nombre   string
	sector   string
	pais     string
	ratio    float64
	qty      float64
	costUSD  float64
	costARS  float64
	openedAt time.Time
}

func NormalizeAccionesOptions(opts AccionesOptions) AccionesOptions {
	currency := strings.ToUpper(strings.TrimSpace(opts.Currency))
	if currency != "ARS" {
		currency = "USD"
	}

	sortBy := strings.ToLower(strings.TrimSpace(opts.SortBy))
	switch sortBy {
	case "ticker", "cantidad", "ppc", "precio", "tenencia", "peso", "gp", "rendimiento", "var_diaria", "sector", "pais", "posicion":
	default:
		sortBy = "tenencia"
	}

	sortDir := strings.ToLower(strings.TrimSpace(opts.SortDir))
	if sortDir != "asc" && sortDir != "desc" {
		sortDir = "desc"
	}

	return AccionesOptions{
		Currency: currency,
		Search:   strings.TrimSpace(opts.Search),
		SortBy:   sortBy,
		SortDir:  sortDir,
	}
}

func BuildAccionesSummary(
	ctx context.Context,
	ops []sqlc.GetAccionesOperacionesRow,
	provider marketdata.Provider,
	opts AccionesOptions,
) (AccionesSummary, error) {
	opts = NormalizeAccionesOptions(opts)

	usdRate := 1.0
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
			ratio := parseFloatOrDefault(op.RatioConversion, 1)
			if ratio <= 0 {
				ratio = 1
			}
			acc = &positionAccumulator{
				ticker: op.Ticker,
				nombre: op.Nombre,
				sector: op.Sector.String,
				pais:   op.Pais.String,
				ratio:  ratio,
			}
			byTicker[op.Ticker] = acc
			order = append(order, op.Ticker)
		}

		rawQty := parseFloatOrDefault(op.Cantidad, 0)
		opQty := rawQty / acc.ratio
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

	allPositions := make([]AccionPosition, 0, len(order))
	var totalTenencia, totalCosto, totalPrevTenencia float64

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

		var ppc, precio, costo float64
		if opts.Currency == "ARS" {
			costo = acc.costARS
			ppc = costo / acc.qty
			precio = quote.Price * usdRate
		} else {
			costo = acc.costUSD
			ppc = costo / acc.qty
			precio = quote.Price
		}

		tenencia := acc.qty * precio
		gp := tenencia - costo
		rendPct := 0.0
		if costo > 0 {
			rendPct = (gp / costo) * 100
		}

		totalTenencia += tenencia
		totalCosto += costo

		denom := 1 + quote.ChangePercent/100
		if denom > 0.001 {
			totalPrevTenencia += tenencia / denom
		} else {
			totalPrevTenencia += tenencia
		}

		allPositions = append(allPositions, AccionPosition{
			Ticker:         acc.ticker,
			Nombre:         acc.nombre,
			Sector:         acc.sector,
			Pais:           acc.pais,
			Cantidad:       acc.qty,
			PPC:            ppc,
			Precio:         precio,
			Tenencia:       tenencia,
			Costo:          costo,
			GP:             gp,
			RendimientoPct: rendPct,
			VarDiariaPct:   quote.ChangePercent,
			OpenedAt:       acc.openedAt,
		})
	}

	summary := AccionesSummary{
		Currency:       opts.Currency,
		USDRate:        usdRate,
		TotalPositions: len(allPositions),
		TotalTenencia:  totalTenencia,
		TotalCosto:     totalCosto,
		TotalGP:        totalTenencia - totalCosto,
	}

	if totalCosto > 0 {
		summary.TotalRendimientoPct = (summary.TotalGP / totalCosto) * 100
	}
	if totalPrevTenencia > 0 {
		summary.RendimientoDiarioPct = ((totalTenencia - totalPrevTenencia) / totalPrevTenencia) * 100
	}

	for i := range allPositions {
		if totalTenencia > 0 {
			allPositions[i].PesoCarteraPct = (allPositions[i].Tenencia / totalTenencia) * 100
		}

		pos := allPositions[i]
		if !summary.TopGanador.HasData || pos.VarDiariaPct > summary.TopGanador.VarDiariaPct {
			summary.TopGanador = TopMover{
				HasData:      true,
				Ticker:       pos.Ticker,
				Nombre:       pos.Nombre,
				VarDiariaPct: pos.VarDiariaPct,
			}
		}
		if !summary.TopPerdedor.HasData || pos.VarDiariaPct < summary.TopPerdedor.VarDiariaPct {
			summary.TopPerdedor = TopMover{
				HasData:      true,
				Ticker:       pos.Ticker,
				Nombre:       pos.Nombre,
				VarDiariaPct: pos.VarDiariaPct,
			}
		}
	}

	summary.ByPais = buildDistribution(allPositions, totalTenencia, func(p AccionPosition) string {
		if v := strings.TrimSpace(p.Pais); v != "" {
			return v
		}
		return "Sin país"
	})
	summary.BySector = buildDistribution(allPositions, totalTenencia, func(p AccionPosition) string {
		if v := strings.TrimSpace(p.Sector); v != "" {
			return v
		}
		return "Sin sector"
	})
	summary.ByTicker = buildDistribution(allPositions, totalTenencia, func(p AccionPosition) string {
		if v := strings.TrimSpace(p.Ticker); v != "" {
			return v
		}
		return "Sin ticker"
	})

	filtered := filterPositions(allPositions, opts.Search)
	sortPositions(filtered, opts.SortBy, opts.SortDir)
	summary.Positions = filtered

	return summary, nil
}

func buildDistribution(
	positions []AccionPosition,
	totalTenencia float64,
	keyFn func(AccionPosition) string,
) []DistributionItem {
	if len(positions) == 0 || totalTenencia <= 1e-9 {
		return nil
	}

	grouped := make(map[string]float64)
	for _, pos := range positions {
		if pos.Tenencia <= 1e-9 {
			continue
		}
		label := keyFn(pos)
		grouped[label] += pos.Tenencia
	}

	if len(grouped) == 0 {
		return nil
	}

	items := make([]DistributionItem, 0, len(grouped))
	for label, amount := range grouped {
		items = append(items, DistributionItem{
			Label:   label,
			Amount:  amount,
			Percent: (amount / totalTenencia) * 100,
		})
	}

	sort.SliceStable(items, func(i, j int) bool {
		if math.Abs(items[i].Amount-items[j].Amount) > 1e-9 {
			return items[i].Amount > items[j].Amount
		}
		if li, lj := strings.ToLower(items[i].Label), strings.ToLower(items[j].Label); li != lj {
			return li < lj
		}
		return items[i].Label < items[j].Label
	})

	for i := range items {
		items[i].Color = accionesPalette[i%len(accionesPalette)]
	}

	return items
}

func filterPositions(positions []AccionPosition, search string) []AccionPosition {
	if search == "" {
		return positions
	}
	needle := strings.ToLower(search)
	out := make([]AccionPosition, 0, len(positions))
	for _, p := range positions {
		if strings.Contains(strings.ToLower(p.Ticker), needle) ||
			strings.Contains(strings.ToLower(p.Nombre), needle) ||
			strings.Contains(strings.ToLower(p.Sector), needle) ||
			strings.Contains(strings.ToLower(p.Pais), needle) {
			out = append(out, p)
		}
	}
	return out
}

func sortPositions(positions []AccionPosition, sortBy string, sortDir string) {
	asc := sortDir == "asc"
	sort.SliceStable(positions, func(i, j int) bool {
		a, b := positions[i], positions[j]
		var cmp int
		switch sortBy {
		case "ticker":
			cmp = strings.Compare(strings.ToLower(a.Ticker), strings.ToLower(b.Ticker))
		case "cantidad":
			cmp = compareFloat(a.Cantidad, b.Cantidad)
		case "ppc":
			cmp = compareFloat(a.PPC, b.PPC)
		case "precio":
			cmp = compareFloat(a.Precio, b.Precio)
		case "peso":
			cmp = compareFloat(a.PesoCarteraPct, b.PesoCarteraPct)
		case "gp":
			cmp = compareFloat(a.GP, b.GP)
		case "rendimiento":
			cmp = compareFloat(a.RendimientoPct, b.RendimientoPct)
		case "var_diaria":
			cmp = compareFloat(a.VarDiariaPct, b.VarDiariaPct)
		case "sector":
			cmp = strings.Compare(strings.ToLower(a.Sector), strings.ToLower(b.Sector))
		case "pais":
			cmp = strings.Compare(strings.ToLower(a.Pais), strings.ToLower(b.Pais))
		case "posicion":
			// Más antigua = mayor antigüedad
			if a.OpenedAt.Before(b.OpenedAt) {
				cmp = 1
			} else if a.OpenedAt.After(b.OpenedAt) {
				cmp = -1
			}
		default: // tenencia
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
}

func compareFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func parseFloatOrDefault(raw string, fallback float64) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return fallback
	}
	return v
}
