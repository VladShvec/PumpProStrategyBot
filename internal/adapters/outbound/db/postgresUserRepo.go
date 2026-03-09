package db

import (
	"context"
	"fmt"
	"sync"
	"time"

	domain "pumpstrategy/internal/domain/user"
)

type InMemoryUserRepo struct {
	mu    sync.RWMutex
	users map[int64]domain.User // key: TelegramID
}

func NewInMemoryUserRepo() *InMemoryUserRepo {
	return &InMemoryUserRepo{
		users: make(map[int64]domain.User),
	}
}

func (r *InMemoryUserRepo) GetOrCreateByTelegramID(ctx context.Context, tgID int64, username string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if u, ok := r.users[tgID]; ok {
		// обновим username, если появился
		if username != "" && u.Username != username {
			u.Username = username
			r.users[tgID] = u
		}
		return u, nil
	}

	id := fmt.Sprintf("u_%d_%d", tgID, time.Now().UnixNano())
	u := domain.User{
		ID:         id,
		TelegramID: tgID,
		Username:   username,
	}
	r.users[tgID] = u
	return u, nil
}

func (r *InMemoryUserRepo) GetByTelegramID(ctx context.Context, tgID int64) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	u, ok := r.users[tgID]
	if !ok {
		return domain.User{}, fmt.Errorf("user not found")
	}
	return u, nil
}

func (r *InMemoryUserRepo) SetProvider(ctx context.Context, tgID int64, p domain.Provider) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, ok := r.users[tgID]
	if !ok {
		return fmt.Errorf("user not found")
	}
	u.Provider = &p
	// когда меняем провайдера — сбрасываем пару (чтобы не было несостыковок)
	u.SelectedPair = nil
	r.users[tgID] = u
	return nil
}

func (r *InMemoryUserRepo) SetSelectedPair(ctx context.Context, tgID int64, pair string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, ok := r.users[tgID]
	if !ok {
		return fmt.Errorf("user not found")
	}
	u.SelectedPair = &pair
	r.users[tgID] = u
	return nil
}
