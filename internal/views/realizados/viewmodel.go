package realizados

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"trackinv.com/internal/services"
	accviews "trackinv.com/internal/views/acciones"
	opviews "trackinv.com/internal/views/operation"
)

type RowView struct {
	FechaFmt          string
	Ticker            string
	Instrumento       string
	CantidadFmt       string
	CostoARSFmt       string
	CostoUSDFmt       string
	PrecioVentaARSFmt string
	PrecioVentaUSDFmt string
	UtilidadARSFmt    string
	UtilidadARSPos    bool
	UtilidadUSDFmt    string
	UtilidadUSDPos    bool
	RendUSDFmt        string
	RendUSDPos        bool
	RendUSDNeg        bool
	RendARSFmt        string
	RendARSPos        bool
	RendARSNeg        bool
	DiasFmt           string
}

type PageData struct {
	UserName         string
	UserEmail        string
	Ticker           string
	FechaDesde       string
	FechaHasta       string
	TotalCount       int
	TotalUtilUSD     string
	TotalUtilUSDPos  bool
	TotalUtilARS     string
	TotalUtilARSPos  bool
	GanadorasFmt     string
	RendPromedioFmt  string
	RendPromedioPos  bool
	RendPromedioNeg  bool
	Page             int
	TotalPages       int
	Items            []RowView
}

func (d PageData) QueryURL(page int) string {
	q := url.Values{}
	if d.Ticker != "" {
		q.Set("ticker", d.Ticker)
	}
	if d.FechaDesde != "" {
		q.Set("fecha_desde", d.FechaDesde)
	}
	if d.FechaHasta != "" {
		q.Set("fecha_hasta", d.FechaHasta)
	}
	if page > 1 {
		q.Set("page", strconv.Itoa(page))
	}
	enc := q.Encode()
	if enc == "" {
		return "/realizados"
	}
	return "/realizados?" + enc
}

func BuildPageData(
	userName, userEmail string,
	ticker, fechaDesde, fechaHasta string,
	summary services.RealizadosSummary,
	page, pageSize int,
) PageData {
	total := len(summary.Items)
	totalPages := 1
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	slice := summary.Items[start:end]
	rows := make([]RowView, 0, len(slice))
	for _, it := range slice {
		rows = append(rows, RowView{
			FechaFmt:          it.Fecha.Format("02 / 01 / 2006"),
			Ticker:            it.Ticker,
			Instrumento:       opviews.FormatInstrumento(it.Instrumento),
			CantidadFmt:       accviews.FormatQuantity(it.Cantidad),
			CostoARSFmt:       accviews.FormatMoney(it.CostoARS, "ARS"),
			CostoUSDFmt:       accviews.FormatMoney(it.CostoUSD, "USD"),
			PrecioVentaARSFmt: "$ " + accviews.FormatNumberAR(it.PrecioVentaARS, 2, false),
			PrecioVentaUSDFmt: "USD " + accviews.FormatNumberAR(it.PrecioVentaUSD, 2, false),
			UtilidadARSFmt:    accviews.FormatMoney(it.UtilidadARS, "ARS"),
			UtilidadARSPos:    it.UtilidadARS >= 0,
			UtilidadUSDFmt:    accviews.FormatMoney(it.UtilidadUSD, "USD"),
			UtilidadUSDPos:    it.UtilidadUSD >= 0,
			RendUSDFmt:        accviews.FormatSignedPercent(it.RendimientoUSD),
			RendUSDPos:        it.RendimientoUSD > 0.005,
			RendUSDNeg:        it.RendimientoUSD < -0.005,
			RendARSFmt:        accviews.FormatSignedPercent(it.RendimientoARS),
			RendARSPos:        it.RendimientoARS > 0.005,
			RendARSNeg:        it.RendimientoARS < -0.005,
			DiasFmt:           formatDaysSimple(it.DiasTenencia),
		})
	}

	winRate := "0 / 0"
	if summary.TotalCount > 0 {
		pct := float64(summary.GanadorasCount) * 100 / float64(summary.TotalCount)
		winRate = fmt.Sprintf("%d / %d (%.0f%%)", summary.GanadorasCount, summary.TotalCount, pct)
	}

	return PageData{
		UserName:        userName,
		UserEmail:       userEmail,
		Ticker:          strings.ToUpper(strings.TrimSpace(ticker)),
		FechaDesde:      fechaDesde,
		FechaHasta:      fechaHasta,
		TotalCount:      summary.TotalCount,
		TotalUtilUSD:    accviews.FormatMoney(summary.TotalUtilidadUSD, "USD"),
		TotalUtilUSDPos: summary.TotalUtilidadUSD >= 0,
		TotalUtilARS:    accviews.FormatMoney(summary.TotalUtilidadARS, "ARS"),
		TotalUtilARSPos: summary.TotalUtilidadARS >= 0,
		GanadorasFmt:    winRate,
		RendPromedioFmt: accviews.FormatSignedPercent(summary.RendPromedioUSD),
		RendPromedioPos: summary.RendPromedioUSD > 0.005,
		RendPromedioNeg: summary.RendPromedioUSD < -0.005,
		Page:            page,
		TotalPages:      totalPages,
		Items:           rows,
	}
}

func formatDaysSimple(days int) string {
	if days <= 0 {
		return "Mismo día"
	}
	if days == 1 {
		return "1 día"
	}
	if days < 30 {
		return fmt.Sprintf("%d días", days)
	}
	months := days / 30
	rem := days % 30
	mLabel := fmt.Sprintf("%d meses", months)
	if months == 1 {
		mLabel = "1 mes"
	}
	if rem == 0 {
		return mLabel
	}
	dLabel := fmt.Sprintf("%d días", rem)
	if rem == 1 {
		dLabel = "1 día"
	}
	return mLabel + " y " + dLabel
}
