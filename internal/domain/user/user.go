package user

type Provider string

const (
	ProviderByBit     Provider = "bybit"
	ProviderBinance   Provider = "binance"
	ProviderCoinGlass Provider = "coinglass"
)

type User struct {
	ID           string
	TelegramID   int64
	Username     string
	Provider     *Provider
	SelectedPair *string
}

func (u User) HasProvider() bool { return u.Provider != nil }
func (u User) HasPair() bool     { return u.SelectedPair != nil }
