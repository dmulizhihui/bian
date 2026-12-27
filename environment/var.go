package environment

import (
	"fmt"
	"os"
)

const (
	Url = "https://api.binance.com"
	//Url         = "https://199.59.149.236:443"
)

// LoadCredentials reads Binance credentials from the process environment.
// Keeping secrets outside the source tree prevents accidental disclosure when
// the repository is cloned, forked, or mirrored.
func LoadCredentials() (apiKey, apiSecret, baseURL string, err error) {
	apiKey = os.Getenv("BINANCE_API_KEY")
	apiSecret = os.Getenv("BINANCE_API_SECRET")
	baseURL = os.Getenv("BINANCE_BASE_URL")
	if baseURL == "" {
		baseURL = Url
	}
	if apiKey == "" || apiSecret == "" {
		return "", "", "", fmt.Errorf("BINANCE_API_KEY and BINANCE_API_SECRET must be set")
	}
	return apiKey, apiSecret, baseURL, nil
}

// 自定义切片排序
type Coins struct {
	Name       string
	Numbers    float64
	PerPrices  float64
	SumPrices  float64
	UpdateTime uint64
	//kLines    []*binance_connector.KlinesResponse
}

type SortCoins []Coins

func (s SortCoins) Len() int           { return len(s) }
func (s SortCoins) Less(i, j int) bool { return s[i].SumPrices > s[j].SumPrices }
func (s SortCoins) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }
