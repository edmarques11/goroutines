package fetcher

import (
	"buscador/internal/models"
	"math/rand"
	"sync"
	"time"
)

func executeFetcher(fetcherFunc models.PriceFetcher, priceChannel chan<- models.PriceResult, fetcherID int64, wg *sync.WaitGroup) {
	defer wg.Done()
	priceChannel <- models.PriceResult{Price: fetcherFunc(), FetcherID: fetcherID, Timestamp: time.Now()}
}

func ExecuteFetchers(priceChannel chan<- models.PriceResult) {
	var wg sync.WaitGroup
	wg.Add(4)

	go executeFetcher(fetchPriceFromSite1, priceChannel, 1, &wg)
	go executeFetcher(fetchPriceFromSite2, priceChannel, 2, &wg)
	go executeFetcher(fetchPriceFromSite3, priceChannel, 3, &wg)

	go func() {
		defer wg.Done()
		fetchAndSendMultiplePrices(priceChannel)
	}()

	wg.Wait()
	close(priceChannel)
}

func fetchPriceFromSite1() float64 {
	time.Sleep(1 * time.Second)
	return rand.Float64() * 100
}

func fetchPriceFromSite2() float64 {
	time.Sleep(3 * time.Second)
	return rand.Float64() * 100
}

func fetchPriceFromSite3() float64 {
	time.Sleep(2 * time.Second)
	return rand.Float64() * 100
}

func fetchAndSendMultiplePrices(priceChannel chan<- models.PriceResult) {
	time.Sleep(5 * time.Second)

	prices := []models.PriceResult{
		{Price: rand.Float64() * 100, FetcherID: 0, Timestamp: time.Now()},
		{Price: rand.Float64() * 100, FetcherID: 0, Timestamp: time.Now()},
		{Price: rand.Float64() * 100, FetcherID: 0, Timestamp: time.Now()},
		{Price: rand.Float64() * 100, FetcherID: 0, Timestamp: time.Now()},
	}

	for _, price := range prices {
		priceChannel <- price
	}
}
