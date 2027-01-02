package rentafija

import (
	"fmt"
	"math"
	"time"

	"trackinv.com/internal/services"
	accviews "trackinv.com/internal/views/acciones"
)

type BonoRow struct {
	Ticker            string
	Nombre            string
	VencimientoFmt    string
	CantidadVNFmt     string
	PrecioFmt         string
	CostoTotalFmt     string
	CapitalFmt        string
	CuponesPagadosFmt string
	CuponesPagadosCnt int
	CuponesPendFmt    string
	CuponesPendCnt    int
	MesesPago         string
	MonedaPago        string
	PctCarteraFmt     string
	TIRFmt            string
	TIRPos            bool
	TIRNeg            bool
	TieneCronograma   bool
}

type PagoRow struct {
	ID              int32
	Ticker          string
	FechaFmt        string
	RentaFmt        string
	AmortizacionFmt string
	TotalFmt        string
	Moneda          string
	Pagado          bool
}

type MonthlyBar struct {
	MesLabel   string
	TotalLabel string
	HeightPct  int
}

type PageData struct {
	UserName         string
	UserEmail        string
	MonedaFilter     string // "ALL" | "USD" | "ARS"
	FlashError       string
	FlashSuccess     string
	TodayISO         string
	EditTicker       string
	CapitalUSDFmt    string
	CapitalARSFmt    string
	TirUSDFmt        string
	TirUSDPos        bool
	TirARSFmt        string
	TirARSPos        bool
	HasProximo       bool
	ProximoFechaFmt  string
	ProximoDetalle   string
	Bonos            []BonoRow
	MonthlyBars      []MonthlyBar
	PagosFuturos     []PagoRow
	EditTickerPagos  []PagoRow
}

func BuildPageData(
	userName, userEmail string,
	summary services.RentaFijaSummary,
	editTicker string,
	flashErr, flashOk string,
	now time.Time,
) PageData {
	rows := make([]BonoRow, 0, len(summary.Bonos))
	var editPagos []PagoRow

	for _, b := range summary.Bonos {
		venc := "—"
		if !b.Vencimiento.IsZero() {
			venc = b.Vencimiento.Format("02 / 01 / 2006")
		}
		curr := b.MonedaPago
		if curr != "ARS" {
			curr = "USD"
		}
		rows = append(rows, BonoRow{
			Ticker:            b.Ticker,
			Nombre:            b.Nombre,
			VencimientoFmt:    venc,
			CantidadVNFmt:     accviews.FormatNumberAR(b.CantidadVN, 0, true),
			PrecioFmt:         accviews.FormatNumberAR(b.PrecioX100, 2, false),
			CostoTotalFmt:     accviews.FormatMoney(b.CostoTotal, curr),
			CapitalFmt:        accviews.FormatMoney(b.Capital, curr),
			CuponesPagadosFmt: accviews.FormatMoney(b.CuponesPagados, curr),
			CuponesPagadosCnt: b.CuponesPagadosCnt,
			CuponesPendFmt:    accviews.FormatMoney(b.CuponesPend, curr),
			CuponesPendCnt:    b.CuponesPendCnt,
			MesesPago:         b.MesesPago,
			MonedaPago:        b.MonedaPago,
			PctCarteraFmt:     fmt.Sprintf("%.2f%%", b.PctCartera),
			TIRFmt:            accviews.FormatSignedPercent(b.TIR),
			TIRPos:            b.TIR > 0.005,
			TIRNeg:            b.TIR < -0.005,
			TieneCronograma:   b.TieneCronograma,
		})

		if editTicker != "" && b.Ticker == editTicker {
			for _, p := range b.Pagos {
				pc := p.Moneda
				if pc != "ARS" {
					pc = "USD"
				}
				editPagos = append(editPagos, PagoRow{
					ID:              p.ID,
					Ticker:          p.Ticker,
					FechaFmt:        p.Fecha.Format("02 / 01 / 2006"),
					RentaFmt:        accviews.FormatMoney(p.Renta, pc),
					AmortizacionFmt: accviews.FormatMoney(p.Amortizacion, pc),
					TotalFmt:        accviews.FormatMoney(p.Total, pc),
					Moneda:          p.Moneda,
					Pagado:          p.Pagado,
				})
			}
		}
	}

	// Barras del flujo mensual proyectado
	maxVal := 0.0
	for _, m := range summary.FlujoMensual {
		v := m.TotalUSD
		if summary.MonedaFilter == "ARS" {
			v = m.TotalARS
		} else if summary.MonedaFilter == "ALL" && summary.USDRate > 0 {
			v = m.TotalUSD + m.TotalARS/summary.USDRate
		}
		if v > maxVal {
			maxVal = v
		}
	}
	bars := make([]MonthlyBar, 0, len(summary.FlujoMensual))
	for _, m := range summary.FlujoMensual {
		v := m.TotalUSD
		curr := "USD"
		if summary.MonedaFilter == "ARS" {
			v = m.TotalARS
			curr = "ARS"
		} else if summary.MonedaFilter == "ALL" && summary.USDRate > 0 {
			v = m.TotalUSD + m.TotalARS/summary.USDRate
		}
		pct := 0
		if maxVal > 0 {
			pct = int(math.Round((v / maxVal) * 100))
			if pct < 6 && v > 0 {
				pct = 6
			}
		}
		bars = append(bars, MonthlyBar{
			MesLabel:   m.MesLabel,
			TotalLabel: accviews.FormatMoney(v, curr),
			HeightPct:  pct,
		})
	}

	futuros := make([]PagoRow, 0, len(summary.PagosFuturos))
	for _, p := range summary.PagosFuturos {
		pc := p.Moneda
		if pc != "ARS" {
			pc = "USD"
		}
		futuros = append(futuros, PagoRow{
			ID:              p.ID,
			Ticker:          p.Ticker,
			FechaFmt:        p.Fecha.Format("02 / 01 / 2006"),
			RentaFmt:        accviews.FormatMoney(p.Renta, pc),
			AmortizacionFmt: accviews.FormatMoney(p.Amortizacion, pc),
			TotalFmt:        accviews.FormatMoney(p.Total, pc),
			Moneda:          p.Moneda,
			Pagado:          p.Pagado,
		})
	}

	proxFecha := "—"
	proxDet := "Sin pagos programados"
	if summary.ProximoPago.HasData {
		proxFecha = summary.ProximoPago.Fecha.Format("02 / 01 / 2006")
		pc := summary.ProximoPago.Moneda
		if pc != "ARS" {
			pc = "USD"
		}
		proxDet = fmt.Sprintf("%s · %s", summary.ProximoPago.Ticker, accviews.FormatMoney(summary.ProximoPago.Total, pc))
	}

	return PageData{
		UserName:        userName,
		UserEmail:       userEmail,
		MonedaFilter:    summary.MonedaFilter,
		FlashError:      flashErr,
		FlashSuccess:    flashOk,
		TodayISO:        now.Format("2006-01-02"),
		EditTicker:      editTicker,
		CapitalUSDFmt:   accviews.FormatMoney(summary.CapitalUSD, "USD"),
		CapitalARSFmt:   accviews.FormatMoney(summary.CapitalARS, "ARS"),
		TirUSDFmt:       accviews.FormatSignedPercent(summary.TirUSD),
		TirUSDPos:       summary.TirUSD >= 0,
		TirARSFmt:       accviews.FormatSignedPercent(summary.TirARS),
		TirARSPos:       summary.TirARS >= 0,
		HasProximo:      summary.ProximoPago.HasData,
		ProximoFechaFmt: proxFecha,
		ProximoDetalle:  proxDet,
		Bonos:           rows,
		MonthlyBars:     bars,
		PagosFuturos:    futuros,
		EditTickerPagos: editPagos,
	}
}
