package market

import (
	"context"

	domain "pumpstrategy/internal/domain/user"
)

type Pair struct {
	Symbol string // BTCUSDT
	Label  string // BTC/USDT (optional)
}

type ProviderClient interface {
	ListPairs(ctx context.Context) ([]Pair, error)
}

type ProviderRegistry interface {
	Get(p domain.Provider) (ProviderClient, error)
}
