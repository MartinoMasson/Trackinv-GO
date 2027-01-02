package acciones

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"trackinv.com/internal/services"
)

type MoverView struct {
	HasData     bool
	Ticker      string
	Nombre      string
	VarFmt      string
	IsPositive  bool
	IsNegative  bool
}

type PositionRow struct {
	Ticker          string
	Nombre          string
	CantidadFmt     string
	PPCFmt          string
	PrecioFmt       string
	TenenciaFmt     string
	PesoFmt         string
	GPFmt           string
	GPIsPositive    bool
	GPIsNegative    bool
	RendFmt         string
	RendIsPositive  bool
	RendIsNegative  bool
	VarFmt          string
	VarIsPositive   bool
	VarIsNegative   bool
	Sector          string
	Pais            string
	PosicionFmt     string
}

type PieSliceView struct {
	Label      string
	Color      string
	AmountFmt  string
	PercentFmt string
	DashArray  string
	DashOffset string
	Tooltip    string
}

type PieChartCard struct {
	Title    string
	TotalFmt string
	Slices   []PieSliceView
}

type PageData struct {
	UserName  string
	UserEmail string

	Currency string // "USD" | "ARS"
	Search   string
	SortBy   string
	SortDir  string

	TotalPositions int

	TenenciaLabel         string
	TotalTenenciaFmt      string
	RendimientoLabel      string
	TotalGPFmt            string
	TotalGPIsPositive     bool
	TotalGPIsNegative     bool
	TotalRendPctFmt       string
	TotalRendIsPositive   bool
	TotalRendIsNegative   bool
	RendDiarioPctFmt      string
	RendDiarioIsPositive  bool
	RendDiarioIsNegative  bool
	TopGanador            MoverView
	TopPerdedor           MoverView

	Charts    []PieChartCard
	Positions []PositionRow
}

func BuildPageData(
	userName string,
	userEmail string,
	summary services.AccionesSummary,
	opts services.AccionesOptions,
	now time.Time,
) PageData {
	currency := summary.Currency
	if currency != "ARS" {
		currency = "USD"
	}

	data := PageData{
		UserName:             userName,
		UserEmail:            userEmail,
		Currency:             currency,
		Search:               opts.Search,
		SortBy:               opts.SortBy,
		SortDir:              opts.SortDir,
		TotalPositions:       summary.TotalPositions,
		TenenciaLabel:        "TENENCIA " + currency,
		TotalTenenciaFmt:     FormatMoney(summary.TotalTenencia, currency),
		RendimientoLabel:     "RENDIMIENTO " + currency,
		TotalGPFmt:           FormatMoney(summary.TotalGP, currency),
		TotalGPIsPositive:    summary.TotalGP > 0.0001,
		TotalGPIsNegative:    summary.TotalGP < -0.0001,
		TotalRendPctFmt:      FormatSignedPercent(summary.TotalRendimientoPct),
		TotalRendIsPositive:  summary.TotalRendimientoPct > 0.0001,
		TotalRendIsNegative:  summary.TotalRendimientoPct < -0.0001,
		RendDiarioPctFmt:     FormatSignedPercent(summary.RendimientoDiarioPct),
		RendDiarioIsPositive: summary.RendimientoDiarioPct > 0.0001,
		RendDiarioIsNegative: summary.RendimientoDiarioPct < -0.0001,
		TopGanador:           buildMoverView(summary.TopGanador),
		TopPerdedor:          buildMoverView(summary.TopPerdedor),
	}

	rows := make([]PositionRow, 0, len(summary.Positions))
	for _, p := range summary.Positions {
		sector := strings.TrimSpace(p.Sector)
		if sector == "" {
			sector = "—"
		}
		pais := strings.TrimSpace(p.Pais)
		if pais == "" {
			pais = "—"
		}
		rows = append(rows, PositionRow{
			Ticker:         p.Ticker,
			Nombre:         p.Nombre,
			CantidadFmt:    FormatQuantity(p.Cantidad),
			PPCFmt:         FormatNumberAR(p.PPC, 2, false),
			PrecioFmt:      FormatNumberAR(p.Precio, 2, false),
			TenenciaFmt:    FormatMoney(p.Tenencia, currency),
			PesoFmt:        fmt.Sprintf("%.2f%%", p.PesoCarteraPct),
			GPFmt:          FormatMoney(p.GP, currency),
			GPIsPositive:   p.GP > 0.0001,
			GPIsNegative:   p.GP < -0.0001,
			RendFmt:        FormatSignedPercent(p.RendimientoPct),
			RendIsPositive: p.RendimientoPct > 0.0001,
			RendIsNegative: p.RendimientoPct < -0.0001,
			VarFmt:         FormatSignedPercent(p.VarDiariaPct),
			VarIsPositive:  p.VarDiariaPct > 0.0001,
			VarIsNegative:  p.VarDiariaPct < -0.0001,
			Sector:         sector,
			Pais:           pais,
			PosicionFmt:    FormatPosicion(p.OpenedAt, now),
		})
	}
	data.Positions = rows

	if len(summary.ByPais) > 0 || len(summary.BySector) > 0 || len(summary.ByTicker) > 0 {
		data.Charts = []PieChartCard{
			buildPieChartCard("POR PAÍS", summary.TotalTenencia, currency, summary.ByPais),
			buildPieChartCard("POR SECTOR", summary.TotalTenencia, currency, summary.BySector),
			buildPieChartCard("POR TICKER", summary.TotalTenencia, currency, summary.ByTicker),
		}
	}

	return data
}

const (
	accionesPieRadius        = 56.0
	accionesPieCircumference = 2 * math.Pi * accionesPieRadius
)

var fallbackPiePalette = []string{
	"#4A5567", "#6FA8C7", "#C9BBA0", "#8A94A0", "#A8916B",
	"#B8C2CC", "#5B7A94", "#D9CBAA", "#707C89", "#4E8CAE",
}

func buildPieChartCard(
	title string,
	total float64,
	currency string,
	items []services.DistributionItem,
) PieChartCard {
	slices := make([]PieSliceView, 0, len(items))
	offset := 0.0
	for i, item := range items {
		segLen := (item.Percent / 100.0) * accionesPieCircumference
		color := strings.TrimSpace(item.Color)
		if color == "" {
			color = fallbackPiePalette[i%len(fallbackPiePalette)]
		}
		amountFmt := FormatMoney(item.Amount, currency)
		percentFmt := fmt.Sprintf("%.1f%%", item.Percent)
		dashOffset := "0.00"
		if offset > 0 {
			dashOffset = fmt.Sprintf("%.2f", -offset)
		}
		slices = append(slices, PieSliceView{
			Label:      item.Label,
			Color:      color,
			AmountFmt:  amountFmt,
			PercentFmt: percentFmt,
			DashArray:  fmt.Sprintf("%.2f %.2f", segLen, accionesPieCircumference),
			DashOffset: dashOffset,
			Tooltip:    fmt.Sprintf("%s: %s (%s)", item.Label, amountFmt, percentFmt),
		})
		offset += segLen
	}

	return PieChartCard{
		Title:    title,
		TotalFmt: FormatMoney(total, currency),
		Slices:   slices,
	}
}

func buildMoverView(m services.TopMover) MoverView {
	if !m.HasData {
		return MoverView{}
	}
	return MoverView{
		HasData:    true,
		Ticker:     m.Ticker,
		Nombre:     m.Nombre,
		VarFmt:     FormatSignedPercent(m.VarDiariaPct),
		IsPositive: m.VarDiariaPct > 0.0001,
		IsNegative: m.VarDiariaPct < -0.0001,
	}
}

func (d PageData) QueryURL(currency string, search string, sortBy string, sortDir string) string {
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
	encoded := q.Encode()
	if encoded == "" {
		return "/acciones"
	}
	return "/acciones?" + encoded
}

func (d PageData) SortURL(col string) string {
	nextDir := "desc"
	if d.SortBy == col && d.SortDir == "desc" {
		nextDir = "asc"
	}
	return d.QueryURL(d.Currency, d.Search, col, nextDir)
}

func (d PageData) CurrencyURL(target string) string {
	return d.QueryURL(target, d.Search, d.SortBy, d.SortDir)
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

func FormatMoney(v float64, currency string) string {
	prefix := "USD "
	if currency == "ARS" {
		prefix = "$ "
	}
	return prefix + FormatNumberAR(v, 2, false)
}

func FormatSignedPercent(v float64) string {
	if math.Abs(v) < 0.005 {
		return "0.00%"
	}
	if v > 0 {
		return fmt.Sprintf("+%.2f%%", v)
	}
	return fmt.Sprintf("%.2f%%", v)
}

func FormatQuantity(v float64) string {
	return FormatNumberAR(v, 4, true)
}

func FormatNumberAR(v float64, decimals int, trimTrailingZeros bool) string {
	if math.Abs(v) < 1e-9 {
		v = 0
	}
	neg := v < 0
	if neg {
		v = math.Abs(v)
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	parts := strings.SplitN(s, ".", 2)
	intPart := addThousandDots(parts[0])
	decPart := ""
	if len(parts) == 2 {
		decPart = parts[1]
		if trimTrailingZeros {
			decPart = strings.TrimRight(decPart, "0")
		}
	}

	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteString(intPart)
	if decPart != "" {
		b.WriteByte(',')
		b.WriteString(decPart)
	}
	return b.String()
}

func addThousandDots(s string) string {
	n := len(s)
	if n <= 3 {
		return s
	}
	var b strings.Builder
	rem := n % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if n > rem {
			b.WriteByte('.')
		}
	}
	for i := rem; i < n; i += 3 {
		if i > rem {
			b.WriteByte('.')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// FormatPosicion devuelve la antigüedad de la posición en formato compacto
// ("justo ahora", "1 min", "30 min", "1 hs", "2 hs", "1 día", "2 días", "1 mes", "2 meses", "1 año", "2 años").
func FormatPosicion(openedAt time.Time, now time.Time) string {
	if openedAt.IsZero() {
		return "—"
	}

	diff := now.Sub(openedAt)
	if diff < time.Minute {
		return "justo ahora"
	}
	if diff < time.Hour {
		mins := int(diff / time.Minute)
		return fmt.Sprintf("%d min", mins)
	}
	if diff < 24*time.Hour {
		hours := int(diff / time.Hour)
		return fmt.Sprintf("%d hs", hours)
	}

	days := int(diff / (24 * time.Hour))
	if days == 1 {
		return "1 día"
	}
	if days < 30 {
		return fmt.Sprintf("%d días", days)
	}

	if days < 365 {
		months := days / 30
		if months > 11 {
			months = 11
		}
		if months == 1 {
			return "1 mes"
		}
		return fmt.Sprintf("%d meses", months)
	}

	years := days / 365
	if years == 1 {
		return "1 año"
	}
	return fmt.Sprintf("%d años", years)
}
