package market

import (
	"context"
	"fmt"

	domain "pumpstrategy/internal/domain/user"
)

type ListPairsUseCase struct {
	reg ProviderRegistry
}

func NewListPairsUseCase(reg ProviderRegistry) *ListPairsUseCase {
	return &ListPairsUseCase{reg: reg}
}

func (uc *ListPairsUseCase) Execute(ctx context.Context, p domain.Provider) ([]Pair, error) {
	client, err := uc.reg.Get(p)
	if err != nil {
		return nil, err
	}
	pairs, err := client.ListPairs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list pairs (%s): %w", p, err)
	}
	return pairs, nil
}
