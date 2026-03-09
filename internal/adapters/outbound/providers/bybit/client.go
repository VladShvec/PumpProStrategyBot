package bybit

import (
	"context"

	appmarket "pumpstrategy/internal/app/market"
)

type Client struct{}

func NewClient() *Client { return &Client{} }

func (c *Client) ListPairs(ctx context.Context) ([]appmarket.Pair, error) {
	// MOCK: позже заменим на реальный Bybit API
	return []appmarket.Pair{
		{Symbol: "BTCUSDT", Label: "BTC/USDT"},
		{Symbol: "ETHUSDT", Label: "ETH/USDT"},
		{Symbol: "SOLUSDT", Label: "SOL/USDT"},
	}, nil
}
