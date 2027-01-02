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

type PagoRentaFijaItem struct {
	ID           int32
	Ticker       string
	Fecha        time.Time
	Renta        float64
	Amortizacion float64
	Total        float64
	Moneda       string
	Pagado       bool
}

type BonoPosition struct {
	Ticker            string
	Nombre            string
	Vencimiento       time.Time
	Frecuencia        string
	CantidadVN        float64
	PrecioX100        float64
	CostoTotal        float64
	Capital           float64
	CapitalUSD        float64
	CapitalARS        float64
	CuponesPagados    float64
	CuponesPagadosCnt int
	CuponesPend       float64
	CuponesPendCnt    int
	MesesPago         string
	MonedaPago        string
	PctCartera        float64
	TIR               float64
	TieneCronograma   bool
	Pagos             []PagoRentaFijaItem
}

type ProximoPagoInfo struct {
	HasData bool
	Fecha   time.Time
	Ticker  string
	Total   float64
	Moneda  string
}

type FlujoMensualBucket struct {
	MesKey   string // "2027-02"
	MesLabel string // "Feb 27"
	TotalUSD float64
	TotalARS float64
}

type RentaFijaSummary struct {
	MonedaFilter string // "ALL" | "USD" | "ARS"
	USDRate      float64
	CapitalUSD   float64
	CapitalARS   float64
	TirUSD       float64
	TirARS       float64
	ProximoPago  ProximoPagoInfo
	Bonos        []BonoPosition
	FlujoMensual []FlujoMensualBucket
	PagosFuturos []PagoRentaFijaItem
}

var mesesCortos = []string{"", "Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"}

func BuildRentaFijaSummary(
	ctx context.Context,
	ops []sqlc.GetRentaFijaOperacionesRow,
	metas []sqlc.GetRentaFijaMetaByUserRow,
	pagos []sqlc.GetPagosRentaFijaByUserRow,
	provider marketdata.Provider,
	monedaFilter string,
	now time.Time,
) (RentaFijaSummary, error) {
	mf := strings.ToUpper(strings.TrimSpace(monedaFilter))
	if mf != "USD" && mf != "ARS" {
		mf = "ALL"
	}

	usdRate := 1450.0
	if provider != nil {
		if r, err := provider.GetUSDRate(ctx); err == nil && r > 0 {
			usdRate = r
		}
	}

	metaMap := make(map[string]sqlc.GetRentaFijaMetaByUserRow, len(metas))
	for _, m := range metas {
		metaMap[m.Ticker] = m
	}

	pagosByTicker := make(map[string][]PagoRentaFijaItem)
	for _, p := range pagos {
		renta := parseFloatOrDefault(p.Renta, 0)
		amort := parseFloatOrDefault(p.Amortizacion, 0)
		item := PagoRentaFijaItem{
			ID:           p.ID,
			Ticker:       p.RentaFijaTicker,
			Fecha:        p.Fecha,
			Renta:        renta,
			Amortizacion: amort,
			Total:        renta + amort,
			Moneda:       p.Moneda,
			Pagado:       !p.Fecha.After(now),
		}
		pagosByTicker[p.RentaFijaTicker] = append(pagosByTicker[p.RentaFijaTicker], item)
	}

	type bondAcc struct {
		ticker   string
		nombre   string
		qty      float64
		costUSD  float64
		costARS  float64
		moneda   string
		openedAt time.Time
	}

	byTicker := make(map[string]*bondAcc)
	order := make([]string, 0)

	for _, op := range ops {
		acc, exists := byTicker[op.Ticker]
		if !exists {
			moneda := op.MonedaPrecio
			if moneda == "" {
				moneda = "USD"
			}
			acc = &bondAcc{
				ticker: op.Ticker,
				nombre: op.Nombre,
				moneda: moneda,
			}
			byTicker[op.Ticker] = acc
			order = append(order, op.Ticker)
		}

		qty := parseFloatOrDefault(op.Cantidad, 0)
		totUSD := parseFloatOrDefault(op.TotalUsd, 0)
		totARS := parseFloatOrDefault(op.TotalArs, 0)

		switch op.Operation {
		case "Compra":
			if acc.qty <= 1e-9 {
				acc.openedAt = op.Fecha
			}
			acc.qty += qty
			acc.costUSD += totUSD
			acc.costARS += totARS
		case "Venta":
			if acc.qty > 1e-9 {
				avgUSD := acc.costUSD / acc.qty
				avgARS := acc.costARS / acc.qty
				acc.qty -= qty
				if acc.qty <= 1e-9 {
					acc.qty = 0
					acc.costUSD = 0
					acc.costARS = 0
				} else {
					acc.costUSD = acc.qty * avgUSD
					acc.costARS = acc.qty * avgARS
				}
			}
		}
	}

	allBonos := make([]BonoPosition, 0, len(order))
	var totalCapUSD, totalCapARS, weightedTirUSD, weightedTirARS float64

	for _, ticker := range order {
		acc := byTicker[ticker]
		if acc.qty <= 1e-8 {
			continue
		}

		quote := marketdata.Quote{Symbol: ticker, Price: 100}
		if provider != nil {
			if q, err := provider.GetQuote(ctx, ticker); err == nil && q.Price > 0 {
				quote = q
			}
		}

		tickerPagos := pagosByTicker[ticker]
		monedaPago := acc.moneda
		if len(tickerPagos) > 0 && tickerPagos[0].Moneda != "" {
			monedaPago = tickerPagos[0].Moneda
		}
		if monedaPago == "USDT" {
			monedaPago = "USD"
		}

		// Valuación: precio es por cada 100 VN
		capitalUSD := acc.qty * quote.Price / 100.0
		capitalARS := capitalUSD * usdRate

		var costoTotal, capital, precioDisplay float64
		if monedaPago == "ARS" {
			costoTotal = acc.costARS
			capital = capitalARS
			precioDisplay = quote.Price * usdRate
		} else {
			costoTotal = acc.costUSD
			capital = capitalUSD
			precioDisplay = quote.Price
		}

		var pagados, pendientes float64
		var pagadosCnt, pendCnt int
		mesesSet := make(map[int]bool)
		futureCFs := make([]cashflowPoint, 0)

		for _, p := range tickerPagos {
			mesesSet[int(p.Fecha.Month())] = true
			if p.Pagado {
				pagados += p.Total
				pagadosCnt++
			} else {
				pendientes += p.Total
				pendCnt++
				futureCFs = append(futureCFs, cashflowPoint{fecha: p.Fecha, amount: p.Total})
			}
		}

		mesesPago := formatMesesSet(mesesSet)
		meta, hasMeta := metaMap[ticker]
		var venc time.Time
		frec := "NINGUNA"
		if hasMeta {
			venc = meta.Vencimiento
			frec = meta.Frecuencia
		} else if len(tickerPagos) > 0 {
			venc = tickerPagos[len(tickerPagos)-1].Fecha
		}

		tir := 0.0
		if capital > 0 && len(futureCFs) > 0 {
			tir = computeXIRR(now, capital, futureCFs) * 100
		}

		if monedaPago == "ARS" {
			totalCapARS += capital
			weightedTirARS += capital * tir
		} else {
			totalCapUSD += capital
			weightedTirUSD += capital * tir
		}

		allBonos = append(allBonos, BonoPosition{
			Ticker:            ticker,
			Nombre:            acc.nombre,
			Vencimiento:       venc,
			Frecuencia:        frec,
			CantidadVN:        acc.qty,
			PrecioX100:        precioDisplay,
			CostoTotal:        costoTotal,
			Capital:           capital,
			CapitalUSD:        capitalUSD,
			CapitalARS:        capitalARS,
			CuponesPagados:    pagados,
			CuponesPagadosCnt: pagadosCnt,
			CuponesPend:       pendientes,
			CuponesPendCnt:    pendCnt,
			MesesPago:         mesesPago,
			MonedaPago:        monedaPago,
			TIR:               tir,
			TieneCronograma:   len(tickerPagos) > 0 || hasMeta,
			Pagos:             tickerPagos,
		})
	}

	// Filtrar bonos por moneda
	filtered := make([]BonoPosition, 0, len(allBonos))
	var filteredCapTotal float64
	for _, b := range allBonos {
		if mf != "ALL" && b.MonedaPago != mf {
			continue
		}
		filtered = append(filtered, b)
		if mf == "ALL" {
			filteredCapTotal += b.CapitalUSD
		} else {
			filteredCapTotal += b.Capital
		}
	}

	for i := range filtered {
		if filteredCapTotal > 0 {
			if mf == "ALL" {
				filtered[i].PctCartera = (filtered[i].CapitalUSD / filteredCapTotal) * 100
			} else {
				filtered[i].PctCartera = (filtered[i].Capital / filteredCapTotal) * 100
			}
		}
	}

	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].CapitalUSD > filtered[j].CapitalUSD
	})

	// Pagos futuros y flujo mensual proyectado
	pagosFuturos := make([]PagoRentaFijaItem, 0)
	monthlyMap := make(map[string]*FlujoMensualBucket)
	var proximo ProximoPagoInfo

	for _, b := range filtered {
		for _, p := range b.Pagos {
			if p.Pagado {
				continue
			}
			pagosFuturos = append(pagosFuturos, p)
			if !proximo.HasData || p.Fecha.Before(proximo.Fecha) {
				proximo = ProximoPagoInfo{
					HasData: true,
					Fecha:   p.Fecha,
					Ticker:  p.Ticker,
					Total:   p.Total,
					Moneda:  p.Moneda,
				}
			}

			key := p.Fecha.Format("2006-01")
			bucket, ok := monthlyMap[key]
			if !ok {
				bucket = &FlujoMensualBucket{
					MesKey:   key,
					MesLabel: mesesCortos[int(p.Fecha.Month())] + " " + p.Fecha.Format("06"),
				}
				monthlyMap[key] = bucket
			}
			if p.Moneda == "ARS" {
				bucket.TotalARS += p.Total
			} else {
				bucket.TotalUSD += p.Total
			}
		}
	}

	sort.SliceStable(pagosFuturos, func(i, j int) bool {
		return pagosFuturos[i].Fecha.Before(pagosFuturos[j].Fecha)
	})

	flujoMensual := make([]FlujoMensualBucket, 0, len(monthlyMap))
	for _, b := range monthlyMap {
		flujoMensual = append(flujoMensual, *b)
	}
	sort.SliceStable(flujoMensual, func(i, j int) bool {
		return flujoMensual[i].MesKey < flujoMensual[j].MesKey
	})
	if len(flujoMensual) > 12 {
		flujoMensual = flujoMensual[:12]
	}

	tirUSD := 0.0
	if totalCapUSD > 0 {
		tirUSD = weightedTirUSD / totalCapUSD
	}
	tirARS := 0.0
	if totalCapARS > 0 {
		tirARS = weightedTirARS / totalCapARS
	}

	return RentaFijaSummary{
		MonedaFilter: mf,
		USDRate:      usdRate,
		CapitalUSD:   totalCapUSD,
		CapitalARS:   totalCapARS,
		TirUSD:       tirUSD,
		TirARS:       tirARS,
		ProximoPago:  proximo,
		Bonos:        filtered,
		FlujoMensual: flujoMensual,
		PagosFuturos: pagosFuturos,
	}, nil
}

func formatMesesSet(set map[int]bool) string {
	if len(set) == 0 {
		return "—"
	}
	nums := make([]int, 0, len(set))
	for m := range set {
		if m >= 1 && m <= 12 {
			nums = append(nums, m)
		}
	}
	sort.Ints(nums)
	parts := make([]string, 0, len(nums))
	for _, m := range nums {
		parts = append(parts, mesesCortos[m])
	}
	return strings.Join(parts, ", ")
}

type cashflowPoint struct {
	fecha  time.Time
	amount float64
}

// computeXIRR estima la tasa interna de retorno anual por bisección sobre flujos futuros.
func computeXIRR(start time.Time, initialOutflow float64, inflows []cashflowPoint) float64 {
	if initialOutflow <= 0 || len(inflows) == 0 {
		return 0
	}
	npv := func(rate float64) float64 {
		total := -initialOutflow
		for _, cf := range inflows {
			years := cf.fecha.Sub(start).Hours() / (24.0 * 365.0)
			if years < 0 {
				years = 0
			}
			total += cf.amount / math.Pow(1+rate, years)
		}
		return total
	}

	low, high := -0.95, 5.0
	fLow := npv(low)
	fHigh := npv(high)
	if fLow*fHigh > 0 {
		return 0
	}
	for i := 0; i < 60; i++ {
		mid := (low + high) / 2
		fMid := npv(mid)
		if math.Abs(fMid) < 1e-6 {
			return mid
		}
		if fLow*fMid < 0 {
			high = mid
		} else {
			low = mid
			fLow = fMid
		}
	}
	return (low + high) / 2
}
