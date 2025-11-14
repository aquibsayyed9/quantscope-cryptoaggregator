package collectors

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"log"
	"pricaggregator/shared"
	"strconv"
	"time"
)

type CoinbaseTrade struct {
	Type        string    `json:"type"`
	Sequence    int64     `json:"sequence"`
	ProductID   string    `json:"product_id"`
	Price       string    `json:"price"`
	Open24H     string    `json:"open_24h"`
	Volume24H   string    `json:"volume_24h"`
	Low24H      string    `json:"low_24h"`
	High24H     string    `json:"high_24h"`
	Volume30D   string    `json:"volume_30d"`
	BestBid     string    `json:"best_bid"`
	BestBidSize string    `json:"best_bid_size"`
	BestAsk     string    `json:"best_ask"`
	BestAskSize string    `json:"best_ask_size"`
	Side        string    `json:"side"`
	Time        time.Time `json:"time"`
	TradeID     int       `json:"trade_id"`
	LastSize    string    `json:"last_size"`
}

func GetMessageCoinBase(addr string, priceChannel chan shared.PriceUpdate) {
	conn, _, err := websocket.DefaultDialer.Dial(addr, nil)
	if err != nil {
		log.Fatal("Error connecting to coinbase socket:", err)
	}
	defer conn.Close()

	subscribeMsg := []byte(`{"type":"subscribe", "product_ids":["BTC-USD"], "channels":["ticker"]}`)
	err = conn.WriteMessage(websocket.TextMessage, subscribeMsg)
	if err != nil {
		log.Fatal("Error subscribing to coinbase socket:", err)
	}
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			fmt.Println(err)
			return
		}

		var coinbaseTrade CoinbaseTrade
		if err := json.Unmarshal(message, &coinbaseTrade); err != nil {
			log.Fatal("error when unmarshalling CoinBase response", err)
		}

		// fmt.Printf("Coinbase Price:%s\n", coinbaseTrade.Price)
		prc, _ := strconv.ParseFloat(coinbaseTrade.Price, 64)
		priceChannel <- shared.PriceUpdate{Exchange: "Coinbase", Price: prc, Updated: time.Now()}
	}
}
