package marketdata

import (
	"strings"
	"time"
)

const DefaultDollarCode = "mep"

type Quote struct {
	Symbol        string
	Price         float64
	ChangePercent float64
}

type DollarQuote struct {
	Code      string // "oficial", "blue", "mep", "ccl", "cripto"
	Label     string // "OFICIAL", "BLUE", "MEP", "CCL", "CRIPTO"
	Compra    float64
	Venta     float64
	UpdatedAt time.Time
}

// EffectiveRate devuelve la cotización de referencia usada para valuar activos
// (venta, o compra si venta no está informada).
func (d DollarQuote) EffectiveRate() float64 {
	if d.Venta > 0 {
		return d.Venta
	}
	return d.Compra
}

// IsLive indica si la cotización provino de una fuente en tiempo real con timestamp.
func (d DollarQuote) IsLive() bool {
	return !d.UpdatedAt.IsZero()
}

func NormalizeDollarCode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "oficial":
		return "oficial"
	case "blue":
		return "blue"
	case "mep", "bolsa":
		return "mep"
	case "ccl", "contadoconliqui":
		return "ccl"
	case "cripto", "crypto":
		return "cripto"
	default:
		return DefaultDollarCode
	}
}

func IsValidDollarCode(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "oficial", "blue", "mep", "bolsa", "ccl", "contadoconliqui", "cripto", "crypto":
		return true
	default:
		return false
	}
}

func DollarLabel(code string) string {
	switch NormalizeDollarCode(code) {
	case "oficial":
		return "OFICIAL"
	case "blue":
		return "BLUE"
	case "ccl":
		return "CCL"
	case "cripto":
		return "CRIPTO"
	default:
		return "MEP"
	}
}

func FindDollarQuote(quotes []DollarQuote, code string) (DollarQuote, bool) {
	target := NormalizeDollarCode(code)
	for _, q := range quotes {
		if q.Code == target {
			return q, true
		}
	}
	return DollarQuote{}, false
}

func DefaultFallbackDollarQuotes(baseRate float64) []DollarQuote {
	if baseRate <= 0 {
		baseRate = 1450.0
	}
	return []DollarQuote{
		{Code: "oficial", Label: "OFICIAL", Compra: baseRate - 40, Venta: baseRate - 20},
		{Code: "blue", Label: "BLUE", Compra: baseRate - 10, Venta: baseRate + 15},
		{Code: "mep", Label: "MEP", Compra: baseRate - 5, Venta: baseRate},
		{Code: "ccl", Label: "CCL", Compra: baseRate + 15, Venta: baseRate + 25},
		{Code: "cripto", Label: "CRIPTO", Compra: baseRate + 10, Venta: baseRate + 20},
	}
}
