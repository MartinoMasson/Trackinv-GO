package marketdata

import "context"

type Provider interface {
	GetQuote(ctx context.Context, symbol string) (Quote, error)
}
