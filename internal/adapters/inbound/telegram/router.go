package telegram

import (
	"context"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	appmarket "pumpstrategy/internal/app/market"
	appuser "pumpstrategy/internal/app/user"
	domain "pumpstrategy/internal/domain/user"
)

type Router struct {
	bot *tgbotapi.BotAPI

	registerUC       *appuser.RegisterUseCase
	selectProviderUC *appuser.SelectProviderUseCase
	selectPairUC     *appuser.SelectPairUseCase
	listPairsUC      *appmarket.ListPairsUseCase

	userRepo appuser.Repo // чтобы читать текущее состояние (GetByTelegramID)
}

func NewRouter(
	bot *tgbotapi.BotAPI,
	userRepo appuser.Repo,
	registerUC *appuser.RegisterUseCase,
	selectProviderUC *appuser.SelectProviderUseCase,
	selectPairUC *appuser.SelectPairUseCase,
	listPairsUC *appmarket.ListPairsUseCase,
) *Router {
	return &Router{
		bot:              bot,
		userRepo:         userRepo,
		registerUC:       registerUC,
		selectProviderUC: selectProviderUC,
		selectPairUC:     selectPairUC,
		listPairsUC:      listPairsUC,
	}
}

func (r *Router) Run(ctx context.Context) error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30

	updates := r.bot.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			log.Println("telegram router: stopping")
			r.bot.StopReceivingUpdates()
			return nil

		case upd := <-updates:
			if upd.Message != nil {
				r.onMessage(ctx, upd.Message)
			} else if upd.CallbackQuery != nil {
				r.onCallback(ctx, upd.CallbackQuery)
			}
		}
	}
}

func (r *Router) onMessage(ctx context.Context, m *tgbotapi.Message) {
	chatID := m.Chat.ID
	tgID := m.From.ID
	username := ""
	if m.From != nil {
		username = m.From.UserName
	}

	if m.Text == "/start" {
		u, err := r.registerUC.Execute(ctx, tgID, username)
		if err != nil {
			_, _ = r.bot.Send(tgbotapi.NewMessage(chatID, "❌ register error"))
			return
		}
		_ = u // пока не используем

		msg := tgbotapi.NewMessage(chatID, "Выбери сервис источника данных:")
		msg.ReplyMarkup = ProviderKeyboard()
		_, _ = r.bot.Send(msg)
		return
	}

	_, _ = r.bot.Send(tgbotapi.NewMessage(chatID, "Напиши /start"))
}

func (r *Router) onCallback(ctx context.Context, q *tgbotapi.CallbackQuery) {
	chatID := q.Message.Chat.ID
	tgID := q.From.ID
	data := q.Data

	// 1) provider selected
	if p, ok := ParseProviderCallback(data); ok {
		// простая валидация enum
		if p != domain.ProviderByBit && p != domain.ProviderBinance && p != domain.ProviderCoinGlass {
			_, _ = r.bot.Send(tgbotapi.NewMessage(chatID, "❌ unknown provider"))
			return
		}

		if err := r.selectProviderUC.Execute(ctx, tgID, p); err != nil {
			_, _ = r.bot.Send(tgbotapi.NewMessage(chatID, "❌ save provider error"))
			return
		}

		pairs, err := r.listPairsUC.Execute(ctx, p)
		if err != nil {
			_, _ = r.bot.Send(tgbotapi.NewMessage(chatID, "❌ cannot load pairs"))
			return
		}

		msg := tgbotapi.NewMessage(chatID, "Выбери торговую пару:")
		msg.ReplyMarkup = PairsKeyboard(pairs)
		_, _ = r.bot.Send(msg)
		_ = r.answerCallback(q.ID)
		return
	}

	// 2) pair selected
	if pair, ok := ParsePairCallback(data); ok {
		if err := r.selectPairUC.Execute(ctx, tgID, pair); err != nil {
			_, _ = r.bot.Send(tgbotapi.NewMessage(chatID, "❌ save pair error"))
			return
		}

		_, _ = r.bot.Send(tgbotapi.NewMessage(chatID, "✅ Сохранено. Пара: "+pair))
		_ = r.answerCallback(q.ID)
		return
	}

	_ = r.answerCallback(q.ID)
}

func (r *Router) answerCallback(callbackID string) error {
	_, err := r.bot.Request(tgbotapi.NewCallback(callbackID, ""))
	return err
}
