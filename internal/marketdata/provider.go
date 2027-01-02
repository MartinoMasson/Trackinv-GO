package marketdata

import "context"

type Provider interface {
	GetQuote(ctx context.Context, symbol string) (Quote, error)
	GetUSDRate(ctx context.Context) (float64, error)
}

type DollarRatesProvider interface {
	GetDollarRates(ctx context.Context) ([]DollarQuote, error)
}

type rateOverrideProvider struct {
	Provider
	usdRate float64
}

func (p *rateOverrideProvider) GetUSDRate(_ context.Context) (float64, error) {
	return p.usdRate, nil
}

func (p *rateOverrideProvider) GetDollarRates(ctx context.Context) ([]DollarQuote, error) {
	if dp, ok := p.Provider.(DollarRatesProvider); ok {
		return dp.GetDollarRates(ctx)
	}
	return DefaultFallbackDollarQuotes(p.usdRate), nil
}

// WithUSDRate devuelve un Provider que usa usdRate fijo para GetUSDRate,
// delegando el resto de consultas al proveedor original.
func WithUSDRate(base Provider, usdRate float64) Provider {
	if base == nil || usdRate <= 0 {
		return base
	}
	return &rateOverrideProvider{
		Provider: base,
		usdRate:  usdRate,
	}
}
