package user

import "context"

type SelectPairUseCase struct {
	repo Repo
}

func NewSelectPairUseCase(repo Repo) *SelectPairUseCase {
	return &SelectPairUseCase{repo: repo}
}

func (uc *SelectPairUseCase) Execute(ctx context.Context, tgID int64, pair string) error {
	return uc.repo.SetSelectedPair(ctx, tgID, pair)
}
