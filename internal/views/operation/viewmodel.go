package operation

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type FilterValues struct {
	FechaDesde string
	FechaHasta string
	Tipo       string
	Ticker     string
}

func (f FilterValues) ActiveCount() int {
	n := 0
	if f.FechaDesde != "" {
		n++
	}
	if f.FechaHasta != "" {
		n++
	}
	if f.Tipo != "" {
		n++
	}
	if f.Ticker != "" {
		n++
	}
	return n
}

func (f FilterValues) HasActiveFilters() bool {
	return f.ActiveCount() > 0
}

func (f FilterValues) QueryURL(page int) string {
	q := url.Values{}
	if f.FechaDesde != "" {
		q.Set("fecha_desde", f.FechaDesde)
	}
	if f.FechaHasta != "" {
		q.Set("fecha_hasta", f.FechaHasta)
	}
	if f.Tipo != "" {
		q.Set("tipo", f.Tipo)
	}
	if f.Ticker != "" {
		q.Set("ticker", f.Ticker)
	}
	if page > 1 {
		q.Set("page", strconv.Itoa(page))
	}
	encoded := q.Encode()
	if encoded == "" {
		return "/operaciones"
	}
	return "/operaciones?" + encoded
}

type OperationRow struct {
	ID               int32
	FechaFmt         string
	Tipo             string
	Ticker           string
	InstrumentoLabel string
	PrecioFmt        string
	CantidadFmt      string
	TotalARSFmt      string
	TotalUSDFmt      string
	DiasFmt          string
}

type OperationForm struct {
	IsEdit       bool
	ID           int32
	Fecha        string
	Tipo         string
	Ticker       string
	Instrumento  string
	MonedaPrecio string
	Precio       string
	Cantidad     string
	Cotizacion   string
}

type TickerOption struct {
	Ticker           string
	Nombre           string
	Instrumento      string
	InstrumentoLabel string
	UsoCount         int64
}

func (t TickerOption) ShowNombre() bool {
	n := strings.TrimSpace(t.Nombre)
	return n != "" && !strings.EqualFold(n, strings.TrimSpace(t.Ticker))
}

func (t TickerOption) DisplayInstrumentoLabel() string {
	if strings.TrimSpace(t.InstrumentoLabel) != "" {
		return t.InstrumentoLabel
	}
	return FormatInstrumento(t.Instrumento)
}

func (t TickerOption) UsoLabel() string {
	if t.UsoCount <= 0 {
		return ""
	}
	if t.UsoCount == 1 {
		return "1 op"
	}
	return fmt.Sprintf("%d ops", t.UsoCount)
}

type PageData struct {
	UserName      string
	UserEmail     string
	TodayISO      string
	Form          OperationForm
	FormError     string
	FormSuccess   string
	Filters       FilterValues
	Operations    []OperationRow
	TickerOptions []TickerOption
	TotalCount    int64
	Page          int
	PageSize      int
	TotalPages    int
	FilterError   string
}

func (d PageData) CountLabel() string {
	if d.TotalCount == 1 {
		return "(1 OPERACIÓN)"
	}
	return fmt.Sprintf("(%d OPERACIONES)", d.TotalCount)
}

func (d PageData) ShowingFrom() int64 {
	if d.TotalCount == 0 {
		return 0
	}
	return int64((d.Page-1)*d.PageSize + 1)
}

func (d PageData) ShowingTo() int64 {
	to := int64(d.Page * d.PageSize)
	if to > d.TotalCount {
		return d.TotalCount
	}
	return to
}

func FormatInstrumento(raw string) string {
	switch raw {
	case "Acciones":
		return "Acción / Cedears"
	case "RentaFija":
		return "Renta Fija"
	case "Criptomonedas":
		return "Cripto"
	default:
		return raw
	}
}

func FormatFecha(t time.Time) string {
	return t.Format("02 / 01 / 2006")
}

// FormatARDecimal formatea un string numérico de PostgreSQL al estilo argentino (10.160,00).
func FormatARDecimal(raw string, decimals int) string {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return raw
	}
	return formatFloatAR(v, decimals, false)
}

// FormatARQuantity formatea cantidades removiendo ceros decimales sobrantes (25 o 0,0258).
func FormatARQuantity(raw string) string {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return raw
	}
	return formatFloatAR(v, 8, true)
}

func formatFloatAR(v float64, decimals int, trimTrailingZeros bool) string {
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

// FormatDiasTranscurridos devuelve la antigüedad en formato compacto
// ("justo ahora", "1 min", "30 min", "1 hs", "2 hs", "1 día", "2 días", "1 mes", "2 meses", "1 año", "2 años").
func FormatDiasTranscurridos(fecha time.Time, now time.Time) string {
	if fecha.IsZero() {
		return "—"
	}

	diff := now.Sub(fecha)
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
