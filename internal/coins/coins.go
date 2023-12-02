package coins

import "github.com/dev/price-tracker/internal/model"

var Supported = []model.Coin{
	{ID: "bitcoin", Symbol: "BTC"},
	{ID: "ethereum", Symbol: "ETH"},
	{ID: "cardano", Symbol: "ADA"},
	{ID: "solana", Symbol: "SOL"},
	{ID: "polkadot", Symbol: "DOT"},
}

func IsSupported(coinID string) bool {
	for _, c := range Supported {
		if c.ID == coinID {
			return true
		}
	}
	return false
}

func IDs() []string {
	ids := make([]string, len(Supported))
	for i, c := range Supported {
		ids[i] = c.ID
	}
	return ids
}
