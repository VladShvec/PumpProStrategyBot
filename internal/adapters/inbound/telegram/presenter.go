package telegram

import (
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	appmarket "pumpstrategy/internal/app/market"
	domain "pumpstrategy/internal/domain/user"
)

const (
	cbProviderPrefix = "provider:"
	cbPairPrefix     = "pair:"
)

func ProviderKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Bybit", cbProviderPrefix+string(domain.ProviderByBit)),
			tgbotapi.NewInlineKeyboardButtonData("Binance", cbProviderPrefix+string(domain.ProviderBinance)),
			tgbotapi.NewInlineKeyboardButtonData("CoinGlass", cbProviderPrefix+string(domain.ProviderCoinGlass)),
		),
	)
}

// Пары лучше пагинировать, но для MVP покажем до 8 штук.
func PairsKeyboard(pairs []appmarket.Pair) tgbotapi.InlineKeyboardMarkup {
	max := len(pairs)
	if max > 8 {
		max = 8
	}

	rows := make([][]tgbotapi.InlineKeyboardButton, 0, max)
	for i := 0; i < max; i++ {
		label := pairs[i].Label
		if label == "" {
			label = pairs[i].Symbol
		}
		label = strings.TrimSpace(label)
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(label, cbPairPrefix+pairs[i].Symbol),
		))
	}
	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

func ParseProviderCallback(data string) (domain.Provider, bool) {
	if !strings.HasPrefix(data, cbProviderPrefix) {
		return "", false
	}
	return domain.Provider(strings.TrimPrefix(data, cbProviderPrefix)), true
}

func ParsePairCallback(data string) (string, bool) {
	if !strings.HasPrefix(data, cbPairPrefix) {
		return "", false
	}
	return strings.TrimPrefix(data, cbPairPrefix), true
}
