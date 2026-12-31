package mock

import (
	"context"

	"trackinv.com/internal/marketdata"
)

type Client struct{}

func (c *Client) GetQuote(
	ctx context.Context,
	symbol string,
) (marketdata.Quote, error) {

	return marketdata.Quote{
		Symbol: symbol,
		Price:  250.50,
	}, nil
}
