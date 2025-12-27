package models

import "time"

type PriceResult struct {
	Price     float64
	FetcherID int64
	Timestamp time.Time
}

type PriceFetcher func() float64
