package user

import (
	"context"

	domain "pumpstrategy/internal/domain/user"
)

type RegisterUseCase struct {
	repo Repo
}

func NewRegisterUseCase(repo Repo) *RegisterUseCase {
	return &RegisterUseCase{repo: repo}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, tgID int64, username string) (domain.User, error) {
	return uc.repo.GetOrCreateByTelegramID(ctx, tgID, username)
}
