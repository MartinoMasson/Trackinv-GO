package dashboard

import (
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"

	"trackinv.com/internal/marketdata"
	"trackinv.com/internal/services"
	accviews "trackinv.com/internal/views/acciones"
)

type DollarQuoteView struct {
	Code      string
	Label     string
	CompraFmt string
	VentaFmt  string
	RateFmt   string
	Active    bool
}

type DonutSegment struct {
	Name       string
	Color      string
	AmountFmt  string
	PercentFmt string
	HasYield   bool
	YieldFmt   string
	YieldPos   bool
	YieldNeg   bool
	DashArray  string
	DashOffset string
}

type ChartLabel struct {
	Text string
	X    float64
}

type PageData struct {
	UserName             string
	UserEmail            string
	Currency             string // "USD" | "ARS"
	Range                string // "3M" | "6M" | "1A" | "TODO"
	FlashError           string
	FlashSuccess         string
	CapitalFmt           string
	HasVarMensual        bool
	VarMensualFmt        string
	VarMensualPos        bool
	VarMensualNeg        bool
	TEAFmt               string
	TNAFmt               string
	TEAPos               bool
	RendBrutoFmt         string
	RendBrutoPos         bool
	LiquidezARSFmt       string
	LiquidezUSDFmt       string
	LiquidezARSRaw       string
	LiquidezUSDRaw       string
	TotalDepositadoFmt   string
	PromHistFmt          string
	PromAnioFmt          string
	USDRateCode          string
	USDRateLabel         string
	USDRateFmt           string
	DollarQuotes         []DollarQuoteView
	DollarRatesLive      bool
	DollarUpdatedFmt     string
	TotalOperaciones     int64
	TotalDepositosCount  int64
	Categories           []DonutSegment
	HasChart             bool
	CarteraPath          string
	CarteraAreaPath      string
	DepositadoPath       string
	ChartMaxFmt          string
	ChartMinFmt          string
	ChartLabels          []ChartLabel
}

func BuildPageData(
	userName, userEmail string,
	s services.DashboardSummary,
	flashErr, flashOk string,
) PageData {
	curr := s.Currency
	if curr != "ARS" {
		curr = "USD"
	}

	// SVG Donut: r = 64 -> circumference = 2 * pi * 64 ≈ 402.12386
	const circ = 2 * math.Pi * 64.0
	offset := 0.0
	segs := make([]DonutSegment, 0, len(s.Categories))
	for _, c := range s.Categories {
		segLen := (c.Percent / 100.0) * circ
		segs = append(segs, DonutSegment{
			Name:       c.Name,
			Color:      c.Color,
			AmountFmt:  accviews.FormatMoney(c.Amount, curr),
			PercentFmt: fmt.Sprintf("%.1f%%", c.Percent),
			HasYield:   c.HasYield,
			YieldFmt:   accviews.FormatSignedPercent(c.YieldPct),
			YieldPos:   c.YieldPct > 0.005,
			YieldNeg:   c.YieldPct < -0.005,
			DashArray:  fmt.Sprintf("%.2f %.2f", segLen, circ),
			DashOffset: fmt.Sprintf("%.2f", -offset),
		})
		offset += segLen
	}

	// SVG Line Chart (viewBox 0 0 600 220)
	hasChart := len(s.Series) >= 2
	var carteraPath, areaPath, depPath, minFmt, maxFmt string
	var labels []ChartLabel

	if hasChart {
		minV, maxV := s.Series[0].Cartera, s.Series[0].Cartera
		for _, pt := range s.Series {
			for _, v := range []float64{pt.Cartera, pt.Depositado} {
				if v < minV {
					minV = v
				}
				if v > maxV {
					maxV = v
				}
			}
		}
		if math.Abs(maxV-minV) < 1e-6 {
			maxV = minV + 100
		}
		pad := (maxV - minV) * 0.08
		minV -= pad
		if minV < 0 {
			minV = 0
		}
		maxV += pad

		minFmt = accviews.FormatMoney(minV, curr)
		maxFmt = accviews.FormatMoney(maxV, curr)

		const leftX, rightX = 12.0, 588.0
		const topY, botY = 16.0, 192.0
		n := len(s.Series)
		stepX := (rightX - leftX) / float64(n-1)

		yOf := func(v float64) float64 {
			ratio := (v - minV) / (maxV - minV)
			return botY - ratio*(botY-topY)
		}

		var cPts, dPts []string
		for i, pt := range s.Series {
			x := leftX + float64(i)*stepX
			cPts = append(cPts, fmt.Sprintf("%.1f,%.1f", x, yOf(pt.Cartera)))
			dPts = append(dPts, fmt.Sprintf("%.1f,%.1f", x, yOf(pt.Depositado)))
		}
		carteraPath = "M " + strings.Join(cPts, " L ")
		depositadoJoined := strings.Join(dPts, " L ")
		depPath = "M " + depositadoJoined
		areaPath = fmt.Sprintf("%s L %.1f,%.1f L %.1f,%.1f Z", carteraPath, rightX, botY, leftX, botY)

		// Hasta 5 etiquetas de eje X
		labelStep := 1
		if n > 5 {
			labelStep = (n - 1) / 4
			if labelStep < 1 {
				labelStep = 1
			}
		}
		for i := 0; i < n; i += labelStep {
			labels = append(labels, ChartLabel{
				Text: s.Series[i].Label,
				X:    leftX + float64(i)*stepX,
			})
		}
		if len(labels) == 0 || labels[len(labels)-1].Text != s.Series[n-1].Label {
			labels = append(labels, ChartLabel{
				Text: s.Series[n-1].Label,
				X:    rightX,
			})
		}
	}

	usdCode := marketdata.NormalizeDollarCode(s.USDRateCode)
	usdLabel := s.USDRateLabel
	if usdLabel == "" {
		usdLabel = marketdata.DollarLabel(usdCode)
	}

	dollarViews := make([]DollarQuoteView, 0, len(s.DollarQuotes))
	for _, dq := range s.DollarQuotes {
		compraFmt := "—"
		if dq.Compra > 0 {
			compraFmt = formatDollarARS(dq.Compra)
		}
		ventaFmt := "—"
		if dq.Venta > 0 {
			ventaFmt = formatDollarARS(dq.Venta)
		}
		dollarViews = append(dollarViews, DollarQuoteView{
			Code:      dq.Code,
			Label:     dq.Label,
			CompraFmt: compraFmt,
			VentaFmt:  ventaFmt,
			RateFmt:   formatDollarARS(dq.EffectiveRate()),
			Active:    dq.Code == usdCode,
		})
	}

	updatedFmt := ""
	if s.DollarRatesLive && !s.DollarUpdatedAt.IsZero() {
		updatedFmt = s.DollarUpdatedAt.In(time.Local).Format("02/01 15:04")
	}

	return PageData{
		UserName:            userName,
		UserEmail:           userEmail,
		Currency:            curr,
		Range:               s.Range,
		FlashError:          flashErr,
		FlashSuccess:        flashOk,
		CapitalFmt:          accviews.FormatMoney(s.CapitalActive, curr),
		HasVarMensual:       s.HasVarMensual,
		VarMensualFmt:       accviews.FormatSignedPercent(s.VarMensualPct),
		VarMensualPos:       s.VarMensualPct > 0.005,
		VarMensualNeg:       s.VarMensualPct < -0.005,
		TEAFmt:              accviews.FormatSignedPercent(s.TEA),
		TNAFmt:              accviews.FormatSignedPercent(s.TNA),
		TEAPos:              s.TEA >= 0,
		RendBrutoFmt:        accviews.FormatMoney(s.RendimientoBruto, curr),
		RendBrutoPos:        s.RendimientoBruto >= 0,
		LiquidezARSFmt:      accviews.FormatMoney(s.LiquidezARS, "ARS"),
		LiquidezUSDFmt:      accviews.FormatMoney(s.LiquidezUSD, "USD"),
		LiquidezARSRaw:      fmt.Sprintf("%.2f", s.LiquidezARS),
		LiquidezUSDRaw:      fmt.Sprintf("%.2f", s.LiquidezUSD),
		TotalDepositadoFmt:  accviews.FormatMoney(s.TotalDepositadoActive, curr),
		PromHistFmt:         accviews.FormatMoney(s.PromedioDepositosHist, curr),
		PromAnioFmt:         accviews.FormatMoney(s.PromedioDepositosAnio, curr),
		USDRateCode:         usdCode,
		USDRateLabel:        usdLabel,
		USDRateFmt:          formatDollarARS(s.USDRate),
		DollarQuotes:        dollarViews,
		DollarRatesLive:     s.DollarRatesLive,
		DollarUpdatedFmt:    updatedFmt,
		TotalOperaciones:    s.TotalOperaciones,
		TotalDepositosCount: s.TotalDepositosCount,
		Categories:          segs,
		HasChart:            hasChart,
		CarteraPath:         carteraPath,
		CarteraAreaPath:     areaPath,
		DepositadoPath:      depPath,
		ChartMaxFmt:         maxFmt,
		ChartMinFmt:         minFmt,
		ChartLabels:         labels,
	}
}

func (d PageData) DashboardURL(currency, evoRange, dolar string) string {
	q := url.Values{}
	if currency != "" {
		q.Set("currency", currency)
	}
	if evoRange != "" {
		q.Set("range", evoRange)
	}
	if dolar != "" {
		q.Set("dolar", dolar)
	}
	return "/dashboard?" + q.Encode()
}

func formatDollarARS(v float64) string {
	if math.Abs(v-math.Round(v)) < 0.005 {
		return "$ " + accviews.FormatNumberAR(v, 0, false)
	}
	return "$ " + accviews.FormatNumberAR(v, 2, false)
}
