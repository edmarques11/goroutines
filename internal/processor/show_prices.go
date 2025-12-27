package processor

import (
	"buscador/internal/models"
	"fmt"
)

func ShowPriceAVG(priceChannel <-chan models.PriceResult, done chan<- bool) {
	var totalPrice float64
	countPrices := 0

	for price := range priceChannel {
		totalPrice += price.Price
		countPrices++

		avgPrice := totalPrice / float64(countPrices)
		fmt.Printf("[%s] Fetcher: %d - Price: %.2f - Average: %.2f\n", price.Timestamp.Format("02/Jan/2006 15:04:06"), price.FetcherID, price.Price, avgPrice)
	}

	done <- true

	close(done)
}
