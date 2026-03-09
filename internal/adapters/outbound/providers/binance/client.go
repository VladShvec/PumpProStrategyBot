package binance

import (
	"context"

	appmarket "pumpstrategy/internal/app/market"
)

type Client struct{}

func NewClient() *Client { return &Client{} }

func (c *Client) ListPairs(ctx context.Context) ([]appmarket.Pair, error) {
	// MOCK: позже заменим на реальный Binance API
	return []appmarket.Pair{
		{Symbol: "BTCUSDT", Label: "BTC/USDT"},
		{Symbol: "BNBUSDT", Label: "BNB/USDT"},
		{Symbol: "XRPUSDT", Label: "XRP/USDT"},
	}, nil
}
