package main

import (
	"buscador/internal/fetcher"
	"buscador/internal/models"
	"buscador/internal/processor"
	"fmt"
	"time"
)

func main() {
	start := time.Now()

	priceChannel := make(chan models.PriceResult, 5)
	done := make(chan bool, 1)

	go fetcher.ExecuteFetchers(priceChannel)
	go processor.ShowPriceAVG(priceChannel, done)

	<-done

	fmt.Printf("Time taken: %s\n", time.Since(start))
}
