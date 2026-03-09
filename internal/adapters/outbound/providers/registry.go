package providers

import (
	"fmt"

	appmarket "pumpstrategy/internal/app/market"
	domain "pumpstrategy/internal/domain/user"
)

type Registry struct {
	clients map[domain.Provider]appmarket.ProviderClient
}

func NewRegistry(clients map[domain.Provider]appmarket.ProviderClient) *Registry {
	return &Registry{clients: clients}
}

func (r *Registry) Get(p domain.Provider) (appmarket.ProviderClient, error) {
	c, ok := r.clients[p]
	if !ok {
		return nil, fmt.Errorf("unknown provider: %s", p)
	}
	return c, nil
}
