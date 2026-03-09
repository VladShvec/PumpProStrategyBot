package user

import (
	"context"

	domain "pumpstrategy/internal/domain/user"
)

type SelectProviderUseCase struct {
	repo Repo
}

func NewSelectProviderUseCase(repo Repo) *SelectProviderUseCase {
	return &SelectProviderUseCase{repo: repo}
}

func (uc *SelectProviderUseCase) Execute(ctx context.Context, tgID int64, p domain.Provider) error {
	return uc.repo.SetProvider(ctx, tgID, p)
}
