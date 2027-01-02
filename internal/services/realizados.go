package services

import (
	"sort"
	"strings"
	"time"

	sqlc "trackinv.com/db/sqlc"
)

type RealizadoItem struct {
	OperationID    int32
	Fecha          time.Time
	Ticker         string
	Instrumento    string
	Cantidad       float64
	CostoARS       float64
	CostoUSD       float64
	PrecioVentaARS float64
	PrecioVentaUSD float64
	UtilidadARS    float64
	UtilidadUSD    float64
	RendimientoUSD float64
	RendimientoARS float64
	DiasTenencia   int
}

type RealizadosFilter struct {
	Ticker     string
	FechaDesde *time.Time
	FechaHasta *time.Time
}

type RealizadosSummary struct {
	TotalCount       int
	TotalUtilidadUSD float64
	TotalUtilidadARS float64
	GanadorasCount   int
	RendPromedioUSD  float64
	Items            []RealizadoItem
}

// ComputeRealizados recorre cronológicamente las operaciones del usuario y calcula
// costo promedio, utilidad y rendimiento en cada venta.
func ComputeRealizados(ops []sqlc.GetAllOperationsByUserRow, filter RealizadosFilter) RealizadosSummary {
	type state struct {
		qty      float64
		costUSD  float64
		costARS  float64
		openedAt time.Time
	}

	byTicker := make(map[string]*state)
	all := make([]RealizadoItem, 0)

	for _, op := range ops {
		st, ok := byTicker[op.Ticker]
		if !ok {
			st = &state{}
			byTicker[op.Ticker] = st
		}

		qty := parseFloatOrDefault(op.Cantidad, 0)
		totUSD := parseFloatOrDefault(op.TotalUsd, 0)
		totARS := parseFloatOrDefault(op.TotalArs, 0)

		switch op.Operation {
		case "Compra":
			if st.qty <= 1e-9 {
				st.openedAt = op.Fecha
			}
			st.qty += qty
			st.costUSD += totUSD
			st.costARS += totARS
		case "Venta":
			var costoUSD, costoARS float64
			if st.qty > 1e-9 {
				sellRatio := qty / st.qty
				if sellRatio > 1 {
					sellRatio = 1
				}
				costoUSD = st.costUSD * sellRatio
				costoARS = st.costARS * sellRatio
				st.qty -= qty
				if st.qty <= 1e-9 {
					st.qty = 0
					st.costUSD = 0
					st.costARS = 0
				} else {
					st.costUSD -= costoUSD
					st.costARS -= costoARS
				}
			}

			utilUSD := totUSD - costoUSD
			utilARS := totARS - costoARS

			rendUSD := 0.0
			if costoUSD > 0 {
				rendUSD = (utilUSD / costoUSD) * 100
			}
			rendARS := 0.0
			if costoARS > 0 {
				rendARS = (utilARS / costoARS) * 100
			}

			precioVtaARS := 0.0
			precioVtaUSD := 0.0
			if qty > 0 {
				precioVtaARS = totARS / qty
				precioVtaUSD = totUSD / qty
			}

			dias := 0
			if !st.openedAt.IsZero() && op.Fecha.After(st.openedAt) {
				dias = int(op.Fecha.Sub(st.openedAt).Hours() / 24)
			}

			all = append(all, RealizadoItem{
				OperationID:    op.ID,
				Fecha:          op.Fecha,
				Ticker:         op.Ticker,
				Instrumento:    op.Instrumento,
				Cantidad:       qty,
				CostoARS:       costoARS,
				CostoUSD:       costoUSD,
				PrecioVentaARS: precioVtaARS,
				PrecioVentaUSD: precioVtaUSD,
				UtilidadARS:    utilARS,
				UtilidadUSD:    utilUSD,
				RendimientoUSD: rendUSD,
				RendimientoARS: rendARS,
				DiasTenencia:   dias,
			})

			if st.qty <= 1e-9 {
				st.openedAt = time.Time{}
			}
		}
	}

	// Filtrar
	needle := strings.ToUpper(strings.TrimSpace(filter.Ticker))
	filtered := make([]RealizadoItem, 0, len(all))
	var sumUtilUSD, sumUtilARS, sumRendUSD float64
	ganadoras := 0

	for _, item := range all {
		if needle != "" && !strings.Contains(strings.ToUpper(item.Ticker), needle) {
			continue
		}
		if filter.FechaDesde != nil && item.Fecha.Before(*filter.FechaDesde) {
			continue
		}
		if filter.FechaHasta != nil && !item.Fecha.Before(*filter.FechaHasta) {
			continue
		}
		filtered = append(filtered, item)
		sumUtilUSD += item.UtilidadUSD
		sumUtilARS += item.UtilidadARS
		sumRendUSD += item.RendimientoUSD
		if item.UtilidadUSD >= 0 {
			ganadoras++
		}
	}

	// Ordenar más recientes primero
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].Fecha.Equal(filtered[j].Fecha) {
			return filtered[i].OperationID > filtered[j].OperationID
		}
		return filtered[i].Fecha.After(filtered[j].Fecha)
	})

	avgRend := 0.0
	if len(filtered) > 0 {
		avgRend = sumRendUSD / float64(len(filtered))
	}

	return RealizadosSummary{
		TotalCount:       len(filtered),
		TotalUtilidadUSD: sumUtilUSD,
		TotalUtilidadARS: sumUtilARS,
		GanadorasCount:   ganadoras,
		RendPromedioUSD:  avgRend,
		Items:            filtered,
	}
}
