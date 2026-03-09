package coinglass

import (
	"context"

	appmarket "pumpstrategy/internal/app/market"
)

type Client struct{}

func NewClient() *Client { return &Client{} }

func (c *Client) ListPairs(ctx context.Context) ([]appmarket.Pair, error) {
	// MOCK: позже заменим на реальный CoinGlass API
	return []appmarket.Pair{
		{Symbol: "BTC", Label: "BTC"},
		{Symbol: "ETH", Label: "ETH"},
		{Symbol: "SOL", Label: "SOL"},
	}, nil
}
