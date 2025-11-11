package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"pricaggregator/collectors"
	"pricaggregator/shared"
	"time"
)

var (
	priceChannel chan shared.PriceUpdate
	priceData    *shared.PriceData
)

func main() {
	priceChannel = make(chan shared.PriceUpdate, 100)
	priceData = &shared.PriceData{
		Latest: make(map[string]float64),
	}

	go collectors.GetMessageBinance("wss://stream.binance.com:9443/ws/btcusdt@trade", priceChannel)
	go collectors.GetMessageCoinBase("wss://ws-feed.exchange.coinbase.com", priceChannel)
	go collectors.GetMessageKraken("wss://ws.kraken.com/v2", priceChannel)
	go processMessages()
	startWebServer()
}

func processMessages() {
	for update := range priceChannel {
		priceData.Mu.Lock()

		priceData.Latest[update.Exchange] = update.Price
		priceData.Updated = time.Now()

		if len(priceData.Latest) > 0 {
			sum := 0.0
			for _, price := range priceData.Latest {
				sum += price
			}
			priceData.Average = sum / float64(len(priceData.Latest))
		}

		priceData.Mu.Unlock()

		fmt.Printf("Binance: %.2f | Coinbase: %.2f | Kraken: %.2f | Avg: %.2f\n",
			priceData.Latest["Binance"],
			priceData.Latest["Coinbase"],
			priceData.Latest["Kraken"],
			priceData.Average)
	}
}

func startWebServer() {
	r := gin.Default()
	r.LoadHTMLGlob("web/*.html")
	r.Static("/static", "./web")

	// Main dashboard page
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// HTMX endpoint - returns HTML fragment with latest prices
	r.GET("/prices", func(c *gin.Context) {
		priceData.Mu.RLock()
		defer priceData.Mu.RUnlock()

		html := fmt.Sprintf(`
		<div class="price-card">
			<div class="exchange">Binance</div>
			<div class="price">$%.2f</div>
		</div>
		<div class="price-card">
			<div class="exchange">Coinbase</div>
			<div class="price">$%.2f</div>
		</div>
		<div class="price-card">
			<div class="exchange">Kraken</div>
			<div class="price">$%.2f</div>
		</div>
		<div class="price-card highlight">
			<div class="exchange">Average</div>
			<div class="price">$%.2f</div>
		</div>
		`, priceData.Latest["Binance"], priceData.Latest["Coinbase"], priceData.Latest["Kraken"], priceData.Average)

		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, html)
	})

	// API endpoint (JSON)
	r.GET("/api/prices", func(c *gin.Context) {
		priceData.Mu.RLock()
		defer priceData.Mu.RUnlock()

		c.JSON(http.StatusOK, gin.H{
			"prices":  priceData.Latest,
			"average": priceData.Average,
			"updated": priceData.Updated,
		})
	})

	log.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}
