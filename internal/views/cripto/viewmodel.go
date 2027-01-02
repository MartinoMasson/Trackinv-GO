package cripto

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"trackinv.com/internal/services"
	accviews "trackinv.com/internal/views/acciones"
)

type PositionRow struct {
	Ticker         string
	Nombre         string
	PPCFmt         string
	CantidadFmt    string
	PrecioFmt      string
	TenenciaFmt    string
	PesoFmt        string
	GPFmt          string
	GPIsPos        bool
	GPIsNeg        bool
	RendFmt        string
	RendIsPos      bool
	RendIsNeg      bool
	DiasFmt        string
}

type StableRow struct {
	Ticker      string
	CantidadFmt string
	USDFmt      string
}

type PageData struct {
	UserName            string
	UserEmail           string
	Currency            string
	Search              string
	SortBy              string
	SortDir             string
	FlashError          string
	FlashSuccess        string
	TenenciaLabel       string
	TotalTenenciaFmt    string
	RendLabel           string
	TotalGPFmt          string
	TotalGPPos          bool
	TotalRendPctFmt     string
	TotalRendPos        bool
	TotalRendNeg        bool
	TopGanador          accviews.MoverView
	TopPerdedor         accviews.MoverView
	Positions           []PositionRow
	Stablecoins         []StableRow
	TotalStablecoinsFmt string
}

var StablecoinOptions = []string{"USDT", "USDC", "DAI", "BUSD", "TUSD", "USDP", "FDUSD"}

func BuildPageData(
	userName, userEmail string,
	summary services.CriptoSummary,
	opts services.CriptoOptions,
	flashErr, flashOk string,
	now time.Time,
) PageData {
	curr := summary.Currency
	if curr != "ARS" {
		curr = "USD"
	}

	rows := make([]PositionRow, 0, len(summary.Positions))
	for _, p := range summary.Positions {
		dec := 2
		if p.Precio > 0 && p.Precio < 1 {
			dec = 4
		}
		rows = append(rows, PositionRow{
			Ticker:      p.Ticker,
			Nombre:      p.Nombre,
			PPCFmt:      accviews.FormatNumberAR(p.PPC, dec, false),
			CantidadFmt: accviews.FormatNumberAR(p.Cantidad, 6, true),
			PrecioFmt:   accviews.FormatNumberAR(p.Precio, dec, false),
			TenenciaFmt: accviews.FormatMoney(p.Tenencia, curr),
			PesoFmt:     fmt.Sprintf("%.2f%%", p.PesoCarteraPct),
			GPFmt:       accviews.FormatMoney(p.GP, curr),
			GPIsPos:     p.GP > 0.0001,
			GPIsNeg:     p.GP < -0.0001,
			RendFmt:     accviews.FormatSignedPercent(p.RendimientoPct),
			RendIsPos:   p.RendimientoPct > 0.0001,
			RendIsNeg:   p.RendimientoPct < -0.0001,
			DiasFmt:     accviews.FormatPosicion(p.OpenedAt, now),
		})
	}

	stables := make([]StableRow, 0, len(summary.Stablecoins))
	for _, s := range summary.Stablecoins {
		stables = append(stables, StableRow{
			Ticker:      s.Ticker,
			CantidadFmt: accviews.FormatNumberAR(s.Cantidad, 2, true),
			USDFmt:      accviews.FormatMoney(s.Cantidad, "USD"),
		})
	}

	toMover := func(m services.TopMover) accviews.MoverView {
		if !m.HasData {
			return accviews.MoverView{}
		}
		return accviews.MoverView{
			HasData:    true,
			Ticker:     m.Ticker,
			Nombre:     m.Nombre,
			VarFmt:     accviews.FormatSignedPercent(m.VarDiariaPct),
			IsPositive: m.VarDiariaPct > 0.0001,
			IsNegative: m.VarDiariaPct < -0.0001,
		}
	}

	return PageData{
		UserName:            userName,
		UserEmail:           userEmail,
		Currency:            curr,
		Search:              opts.Search,
		SortBy:              opts.SortBy,
		SortDir:             opts.SortDir,
		FlashError:          flashErr,
		FlashSuccess:        flashOk,
		TenenciaLabel:       "TENENCIA (" + curr + ")",
		TotalTenenciaFmt:    accviews.FormatMoney(summary.TotalTenencia, curr),
		RendLabel:           "RENDIMIENTO (" + curr + ")",
		TotalGPFmt:          accviews.FormatMoney(summary.TotalGP, curr),
		TotalGPPos:          summary.TotalGP > 0.0001,
		TotalRendPctFmt:     accviews.FormatSignedPercent(summary.TotalRendimientoPct),
		TotalRendPos:        summary.TotalRendimientoPct > 0.0001,
		TotalRendNeg:        summary.TotalRendimientoPct < -0.0001,
		TopGanador:          toMover(summary.TopGanador),
		TopPerdedor:         toMover(summary.TopPerdedor),
		Positions:           rows,
		Stablecoins:         stables,
		TotalStablecoinsFmt: accviews.FormatMoney(summary.TotalStablecoinsUSD, "USD"),
	}
}

func (d PageData) QueryURL(currency, search, sortBy, sortDir string) string {
	q := url.Values{}
	if currency != "" && currency != "USD" {
		q.Set("currency", currency)
	}
	if strings.TrimSpace(search) != "" {
		q.Set("q", strings.TrimSpace(search))
	}
	if sortBy != "" && !(sortBy == "tenencia" && sortDir == "desc") {
		q.Set("sort", sortBy)
		if sortDir != "" {
			q.Set("dir", sortDir)
		}
	}
	enc := q.Encode()
	if enc == "" {
		return "/cripto"
	}
	return "/cripto?" + enc
}

func (d PageData) CurrencyURL(c string) string {
	return d.QueryURL(c, d.Search, d.SortBy, d.SortDir)
}

func (d PageData) SortURL(col string) string {
	dir := "desc"
	if d.SortBy == col && d.SortDir == "desc" {
		dir = "asc"
	}
	return d.QueryURL(d.Currency, d.Search, col, dir)
}

func (d PageData) SortArrow(col string) string {
	if d.SortBy != col {
		return ""
	}
	if d.SortDir == "asc" {
		return " ↑"
	}
	return " ↓"
}
