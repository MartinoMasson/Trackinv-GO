package services

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	sqlc "trackinv.com/db/sqlc"
	"trackinv.com/internal/marketdata"
)

type PortfolioCategory struct {
	Name       string
	Color      string
	Amount     float64
	Percent    float64
	HasYield   bool
	YieldPct   float64
}

type EvolucionPoint struct {
	Fecha      time.Time
	Label      string
	Cartera    float64
	Depositado float64
}

type DashboardSummary struct {
	Currency              string // "USD" | "ARS"
	Range                 string // "3M" | "6M" | "1A" | "TODO"
	USDRate               float64
	USDRateCode           string // "oficial" | "blue" | "mep" | "ccl" | "cripto"
	USDRateLabel          string // "OFICIAL" | "BLUE" | "MEP" | "CCL" | "CRIPTO"
	DollarQuotes          []marketdata.DollarQuote
	DollarRatesLive       bool
	DollarUpdatedAt       time.Time
	CapitalUSD            float64
	CapitalARS            float64
	CapitalActive         float64
	VarMensualPct         float64
	HasVarMensual         bool
	TEA                   float64
	TNA                   float64
	RendimientoBrutoUSD   float64
	RendimientoBrutoARS   float64
	RendimientoBruto      float64
	LiquidezARS           float64
	LiquidezUSD           float64
	Categories            []PortfolioCategory
	Series                []EvolucionPoint
	TotalDepositadoUSD    float64
	TotalDepositadoARS    float64
	TotalDepositadoActive float64
	PromedioDepositosHist float64
	PromedioDepositosAnio float64
	TotalOperaciones      int64
	TotalDepositosCount   int64
}

type DashboardInputs struct {
	UserInfo       sqlc.GetUserDashboardInfoRow
	AccionesOps    []sqlc.GetAccionesOperacionesRow
	CriptoOps      []sqlc.GetCriptoOperacionesRow
	RentaFijaOps   []sqlc.GetRentaFijaOperacionesRow
	RentaFijaMetas []sqlc.GetRentaFijaMetaByUserRow
	RentaFijaPagos []sqlc.GetPagosRentaFijaByUserRow
	Stablecoins    []sqlc.GetStablecoinsByUserRow
	Depositos      []sqlc.GetDepositosByUserRow
	Evoluciones    []sqlc.GetEvolucionesByUserRow
	DollarCode     string
}

func BuildDashboardSummary(
	ctx context.Context,
	in DashboardInputs,
	provider marketdata.Provider,
	currency string,
	evoRange string,
	now time.Time,
) (DashboardSummary, error) {
	curr := strings.ToUpper(strings.TrimSpace(currency))
	if curr != "ARS" {
		curr = "USD"
	}
	rng := strings.ToUpper(strings.TrimSpace(evoRange))
	switch rng {
	case "3M", "6M", "1A", "TODO":
	default:
		rng = "1A"
	}

	selectedDollarCode := marketdata.NormalizeDollarCode(in.DollarCode)
	usdRate := 1450.0
	var dollarQuotes []marketdata.DollarQuote
	dollarRatesLive := false
	var dollarUpdatedAt time.Time

	if provider != nil {
		if dp, ok := provider.(marketdata.DollarRatesProvider); ok {
			if quotes, err := dp.GetDollarRates(ctx); err == nil && len(quotes) > 0 {
				dollarQuotes = quotes
				for _, dq := range quotes {
					if dq.IsLive() {
						dollarRatesLive = true
						if dq.UpdatedAt.After(dollarUpdatedAt) {
							dollarUpdatedAt = dq.UpdatedAt
						}
					}
				}
				if sel, ok := marketdata.FindDollarQuote(quotes, selectedDollarCode); ok && sel.EffectiveRate() > 0 {
					usdRate = sel.EffectiveRate()
				}
			}
		}
		if len(dollarQuotes) == 0 {
			if r, err := provider.GetUSDRate(ctx); err == nil && r > 0 {
				usdRate = r
			}
			dollarQuotes = marketdata.DefaultFallbackDollarQuotes(usdRate)
		}
	} else {
		dollarQuotes = marketdata.DefaultFallbackDollarQuotes(usdRate)
	}

	effectiveProvider := marketdata.WithUSDRate(provider, usdRate)

	accionesUSD, _ := BuildAccionesSummary(ctx, in.AccionesOps, effectiveProvider, AccionesOptions{Currency: "USD"})
	accionesARS, _ := BuildAccionesSummary(ctx, in.AccionesOps, effectiveProvider, AccionesOptions{Currency: "ARS"})

	criptoUSD, _ := BuildCriptoSummary(ctx, in.CriptoOps, in.Stablecoins, effectiveProvider, CriptoOptions{Currency: "USD"})
	criptoARS, _ := BuildCriptoSummary(ctx, in.CriptoOps, in.Stablecoins, effectiveProvider, CriptoOptions{Currency: "ARS"})

	rfSummary, _ := BuildRentaFijaSummary(ctx, in.RentaFijaOps, in.RentaFijaMetas, in.RentaFijaPagos, effectiveProvider, "ALL", now)

	var rfValUSD, rfValARS, rfCostUSD, rfCostARS float64
	for _, b := range rfSummary.Bonos {
		rfValUSD += b.CapitalUSD
		rfValARS += b.CapitalARS
		if b.MonedaPago == "ARS" {
			rfCostARS += b.CostoTotal
			if usdRate > 0 {
				rfCostUSD += b.CostoTotal / usdRate
			}
		} else {
			rfCostUSD += b.CostoTotal
			rfCostARS += b.CostoTotal * usdRate
		}
	}
	rfYieldUSD := 0.0
	if rfCostUSD > 0 {
		rfYieldUSD = ((rfValUSD - rfCostUSD) / rfCostUSD) * 100
	}
	rfYieldARS := 0.0
	if rfCostARS > 0 {
		rfYieldARS = ((rfValARS - rfCostARS) / rfCostARS) * 100
	}

	liqARS := parseFloatOrDefault(in.UserInfo.LiquidezArs, 0)
	liqUSD := parseFloatOrDefault(in.UserInfo.LiquidezUsd, 0)

	// Unificamos el tipo de cambio de referencia en todo el dashboard (mejora sobre PENDIENTES.md 4.3).
	liqTotalARS := liqARS + liqUSD*usdRate
	liqTotalUSD := liqUSD
	if usdRate > 0 {
		liqTotalUSD += liqARS / usdRate
	}

	stableUSD := criptoUSD.TotalStablecoinsUSD
	stableARS := stableUSD * usdRate

	capitalUSD := accionesUSD.TotalTenencia + rfValUSD + criptoUSD.TotalTenenciaUSD + stableUSD + liqTotalUSD
	capitalARS := accionesARS.TotalTenencia + rfValARS + criptoUSD.TotalTenenciaARS + stableARS + liqTotalARS

	// Depósitos
	var sumDepUSD, sumDepARS, sumDepAnioUSD, sumDepAnioARS float64
	var cntAnio int
	thisYear := now.Year()

	sortedDeps := make([]sqlc.GetDepositosByUserRow, len(in.Depositos))
	copy(sortedDeps, in.Depositos)
	sort.SliceStable(sortedDeps, func(i, j int) bool {
		return sortedDeps[i].Fecha.Before(sortedDeps[j].Fecha)
	})

	for _, d := range sortedDeps {
		ars := parseFloatOrDefault(d.MontoArs, 0)
		usd := parseFloatOrDefault(d.MontoUsd, 0)
		sumDepARS += ars
		sumDepUSD += usd
		if d.Fecha.Year() == thisYear {
			sumDepAnioARS += ars
			sumDepAnioUSD += usd
			cntAnio++
		}
	}

	rendBrutoUSD := capitalUSD - sumDepUSD
	rendBrutoARS := capitalARS - sumDepARS

	capitalActive := capitalUSD
	rendBrutoActive := rendBrutoUSD
	totalDepActive := sumDepUSD
	if curr == "ARS" {
		capitalActive = capitalARS
		rendBrutoActive = rendBrutoARS
		totalDepActive = sumDepARS
	}

	promHist := 0.0
	if len(sortedDeps) > 0 {
		promHist = totalDepActive / float64(len(sortedDeps))
	}
	promAnio := 0.0
	if cntAnio > 0 {
		if curr == "ARS" {
			promAnio = sumDepAnioARS / float64(cntAnio)
		} else {
			promAnio = sumDepAnioUSD / float64(cntAnio)
		}
	}

	// TEA / TNA estimadas sobre depósitos y capital actual
	tea, tna := estimatePortfolioAnnualizedReturn(sortedDeps, capitalUSD, capitalARS, curr, now)

	// Distribución de cartera (PALETTE exacta de theme.js)
	rawCats := []struct {
		name     string
		color    string
		usd      float64
		ars      float64
		hasYield bool
		yieldUSD float64
		yieldARS float64
	}{
		{"Acciones / Cedears", "#4A5567", accionesUSD.TotalTenencia, accionesARS.TotalTenencia, accionesUSD.TotalCosto > 0, accionesUSD.TotalRendimientoPct, accionesARS.TotalRendimientoPct},
		{"Renta fija", "#6FA8C7", rfValUSD, rfValARS, rfCostUSD > 0, rfYieldUSD, rfYieldARS},
		{"Criptomonedas", "#C9BBA0", criptoUSD.TotalTenenciaUSD, criptoUSD.TotalTenenciaARS, criptoUSD.TotalCosto > 0, criptoUSD.TotalRendimientoPct, criptoARS.TotalRendimientoPct},
		{"Stablecoins", "#8A94A0", stableUSD, stableARS, false, 0, 0},
		{"Liquidez", "#A8916B", liqTotalUSD, liqTotalARS, false, 0, 0},
	}

	categories := make([]PortfolioCategory, 0, len(rawCats))
	for _, c := range rawCats {
		val := c.usd
		y := c.yieldUSD
		if curr == "ARS" {
			val = c.ars
			y = c.yieldARS
		}
		if val <= 0.005 {
			continue
		}
		pct := 0.0
		if capitalActive > 0 {
			pct = math.Round((val/capitalActive)*1000) / 10
		}
		categories = append(categories, PortfolioCategory{
			Name:     c.name,
			Color:    c.color,
			Amount:   val,
			Percent:  pct,
			HasYield: c.hasYield,
			YieldPct: y,
		})
	}
	sort.SliceStable(categories, func(i, j int) bool {
		return categories[i].Amount > categories[j].Amount
	})

	// Evolución
	allSeries := make([]EvolucionPoint, 0, len(in.Evoluciones)+1)
	depAccumAt := func(t time.Time) float64 {
		sum := 0.0
		for _, d := range sortedDeps {
			if !d.Fecha.After(t) {
				if curr == "ARS" {
					sum += parseFloatOrDefault(d.MontoArs, 0)
				} else {
					sum += parseFloatOrDefault(d.MontoUsd, 0)
				}
			}
		}
		return sum
	}

	for _, e := range in.Evoluciones {
		val := parseFloatOrDefault(e.CarteraUsd, 0)
		if curr == "ARS" {
			val = parseFloatOrDefault(e.CarteraArs, 0)
		}
		allSeries = append(allSeries, EvolucionPoint{
			Fecha:      e.Fecha,
			Label:      mesesCortos[int(e.Fecha.Month())] + " " + e.Fecha.Format("06"),
			Cartera:    val,
			Depositado: depAccumAt(e.Fecha),
		})
	}
	// Punto actual en vivo
	if capitalActive > 0 || len(allSeries) > 0 {
		allSeries = append(allSeries, EvolucionPoint{
			Fecha:      now,
			Label:      "Hoy",
			Cartera:    capitalActive,
			Depositado: totalDepActive,
		})
	}

	var varMensual float64
	hasVarMensual := false
	if len(allSeries) >= 2 {
		prev := allSeries[len(allSeries)-2].Cartera
		if prev > 0 {
			varMensual = ((capitalActive - prev) / prev) * 100
			hasVarMensual = true
		}
	}

	series := filterEvolucionRange(allSeries, rng, now)

	return DashboardSummary{
		Currency:              curr,
		Range:                 rng,
		USDRate:               usdRate,
		USDRateCode:           selectedDollarCode,
		USDRateLabel:          marketdata.DollarLabel(selectedDollarCode),
		DollarQuotes:          dollarQuotes,
		DollarRatesLive:       dollarRatesLive,
		DollarUpdatedAt:       dollarUpdatedAt,
		CapitalUSD:            capitalUSD,
		CapitalARS:            capitalARS,
		CapitalActive:         capitalActive,
		VarMensualPct:         varMensual,
		HasVarMensual:         hasVarMensual,
		TEA:                   tea,
		TNA:                   tna,
		RendimientoBrutoUSD:   rendBrutoUSD,
		RendimientoBrutoARS:   rendBrutoARS,
		RendimientoBruto:      rendBrutoActive,
		LiquidezARS:           liqARS,
		LiquidezUSD:           liqUSD,
		Categories:            categories,
		Series:                series,
		TotalDepositadoUSD:    sumDepUSD,
		TotalDepositadoARS:    sumDepARS,
		TotalDepositadoActive: totalDepActive,
		PromedioDepositosHist: promHist,
		PromedioDepositosAnio: promAnio,
		TotalOperaciones:      in.UserInfo.TotalOperaciones,
		TotalDepositosCount:   in.UserInfo.TotalDepositos,
	}, nil
}

func filterEvolucionRange(all []EvolucionPoint, rng string, now time.Time) []EvolucionPoint {
	if rng == "TODO" || len(all) <= 2 {
		return all
	}
	var cutoff time.Time
	switch rng {
	case "3M":
		cutoff = now.AddDate(0, -3, 0)
	case "6M":
		cutoff = now.AddDate(0, -6, 0)
	default: // 1A
		cutoff = now.AddDate(-1, 0, 0)
	}
	out := make([]EvolucionPoint, 0, len(all))
	for _, pt := range all {
		if !pt.Fecha.Before(cutoff) {
			out = append(out, pt)
		}
	}
	if len(out) == 0 {
		return all
	}
	return out
}

func estimatePortfolioAnnualizedReturn(
	deps []sqlc.GetDepositosByUserRow,
	capUSD, capARS float64,
	curr string,
	now time.Time,
) (teaPct float64, tnaPct float64) {
	finalVal := capUSD
	if curr == "ARS" {
		finalVal = capARS
	}
	if finalVal <= 0 || len(deps) == 0 {
		return 0, 0
	}

	type cf struct {
		years  float64
		amount float64 // negativo = aporte, positivo = retiro/valor final
	}
	flows := make([]cf, 0, len(deps)+1)
	first := deps[0].Fecha
	for _, d := range deps {
		amt := parseFloatOrDefault(d.MontoUsd, 0)
		if curr == "ARS" {
			amt = parseFloatOrDefault(d.MontoArs, 0)
		}
		if amt == 0 {
			continue
		}
		years := d.Fecha.Sub(first).Hours() / (24.0 * 365.0)
		flows = append(flows, cf{years: years, amount: -amt})
	}
	totalYears := now.Sub(first).Hours() / (24.0 * 365.0)
	if totalYears < 1.0/365.0 {
		return 0, 0
	}
	flows = append(flows, cf{years: totalYears, amount: finalVal})

	npv := func(r float64) float64 {
		s := 0.0
		for _, f := range flows {
			s += f.amount / math.Pow(1+r, f.years)
		}
		return s
	}

	low, high := -0.95, 5.0
	fLow := npv(low)
	fHigh := npv(high)
	if fLow*fHigh > 0 {
		return 0, 0
	}
	for i := 0; i < 60; i++ {
		mid := (low + high) / 2
		fMid := npv(mid)
		if math.Abs(fMid) < 1e-6 {
			tea := mid
			monthly := math.Pow(1+tea, 1.0/12.0) - 1
			return tea * 100, monthly * 12 * 100
		}
		if fLow*fMid < 0 {
			high = mid
		} else {
			low = mid
			fLow = fMid
		}
	}
	tea := (low + high) / 2
	monthly := math.Pow(1+tea, 1.0/12.0) - 1
	return tea * 100, monthly * 12 * 100
}
