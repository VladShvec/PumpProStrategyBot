package user

import (
	"context"

	domain "pumpstrategy/internal/domain/user"
)

type Repo interface {
	GetOrCreateByTelegramID(ctx context.Context, tgID int64, username string) (domain.User, error)
	GetByTelegramID(ctx context.Context, tgID int64) (domain.User, error)

	SetProvider(ctx context.Context, tgID int64, p domain.Provider) error
	SetSelectedPair(ctx context.Context, tgID int64, pair string) error
}
