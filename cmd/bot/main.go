package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	appmarket "pumpstrategy/internal/app/market"
	appuser "pumpstrategy/internal/app/user"
	domain "pumpstrategy/internal/domain/user"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"pumpstrategy/internal/adapters/inbound/telegram"
	"pumpstrategy/internal/adapters/outbound/db"
	"pumpstrategy/internal/adapters/outbound/providers"
	"pumpstrategy/internal/adapters/outbound/providers/binance"
	"pumpstrategy/internal/adapters/outbound/providers/bybit"
	"pumpstrategy/internal/adapters/outbound/providers/coinGlass"
	"pumpstrategy/internal/platform/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	bot, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		log.Fatalf("telegram init: %v", err)
	}
	log.Printf("bot started as @%s", bot.Self.UserName)

	userRepo := db.NewInMemoryUserRepo()

	registerUC := appuser.NewRegisterUseCase(userRepo)
	selectProviderUC := appuser.NewSelectProviderUseCase(userRepo)
	selectPairUC := appuser.NewSelectPairUseCase(userRepo)

	reg := providers.NewRegistry(map[domain.Provider]appmarket.ProviderClient{
		domain.ProviderByBit:     bybit.NewClient(),
		domain.ProviderBinance:   binance.NewClient(),
		domain.ProviderCoinGlass: coinglass.NewClient(),
	})

	listPairsUC := appmarket.NewListPairsUseCase(reg)

	// Telegram router
	router := telegram.NewRouter(
		bot,
		userRepo,
		registerUC,
		selectProviderUC,
		selectPairUC,
		listPairsUC,
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := router.Run(ctx); err != nil {
		log.Fatalf("router: %v", err)
	}
}
