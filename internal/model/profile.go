package model

import "fmt"

type Profile struct {
	Country              string  `json:"country"`
	Currency             string  `json:"currency"`
	Exchange             string  `json:"exchange"`
	Ipo                  string  `json:"ipo"`
	MarketCapitalization float64 `json:"marketCapitalization"`
	Name                 string  `json:"name"`
	Phone                string  `json:"phone"`
	ShareOutstanding     float64 `json:"shareOutstanding"`
	Ticker               string  `json:"ticker"`
	WebUrl               string  `json:"weburl"`
	Logo                 string  `json:"logo"`
	FinnhubIndustry      string  `json:"finnhubIndustry"`
}

func (p *Profile) String() string {
	return fmt.Sprintf("\n==============================================================================================\nCountry: %v\nCurrency: %v\nExchange: %v\nIpo: %v\nMarket Capitalization: %v\nName: %v\nPhone: %v\nShare Outstanding: %v\nTicker: %v\nWeb URL: %v\nLogo: %v\nIndustry: %v\n==============================================================================================",
		p.Country, p.Currency, p.Exchange, p.Ipo, p.MarketCapitalization, p.Name, p.Phone, p.ShareOutstanding, p.Ticker, p.WebUrl, p.Logo, p.FinnhubIndustry)
}
