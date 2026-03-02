package model

import "fmt"

type Quote struct {
	CurrentPrice       float64 `json:"c"`
	Change             float64 `json:"d"`
	PercentChange      float64 `json:"dp"`
	HighPriceOfTheDay  float64 `json:"h"`
	LowPriceOfTheDay   float64 `json:"l"`
	OpenPriceOfTheDay  float64 `json:"o"`
	PreviousClosePrice float64 `json:"pc"`
}

func (q *Quote) String() string {
	return fmt.Sprintf("\n==============================================================================================\nCurrent Price: %v\nChange: %v\nPercent Change: %v\nHigh Price of the Day: %v\nLow Price of the Day: %v\nOpen Price of the day: %v\nPrevious Close Price: %v\n==============================================================================================",
		q.CurrentPrice, q.Change, q.PercentChange, q.HighPriceOfTheDay, q.LowPriceOfTheDay, q.OpenPriceOfTheDay, q.PreviousClosePrice)
}
