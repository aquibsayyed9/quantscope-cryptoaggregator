package collectors

import (
	"encoding/json"
	"github.com/gorilla/websocket"
	"log"
	"pricaggregator/shared"
	"strconv"
	"time"
)

type BinanceTrade struct {
	EventType    string `json:"e"`
	EventTime    int64  `json:"E"`
	Symbol       string `json:"s"`
	TradeID      int64  `json:"t"`
	Price        string `json:"p"`
	Quantity     string `json:"q"`
	TradeTime    int64  `json:"T"`
	IsBuyerMaker bool   `json:"m"`
	IsBestMatch  bool   `json:"M"`
}

func GetMessageBinance(addr string, priceChannel chan shared.PriceUpdate) {
	conn, _, err := websocket.DefaultDialer.Dial(addr, nil)
	if err != nil {
		log.Fatal("Error connecting to websocket:", err)
	}
	defer conn.Close()

	for {
		_, response, err := conn.ReadMessage()
		if err != nil {
			log.Fatal("error reading message", err)
			return
		}
		var trade BinanceTrade
		if err := json.Unmarshal(response, &trade); err != nil {
			log.Fatal("error when unmarshaling Binance response", err)
		}

		// fmt.Printf("Binance Price:%s\n", trade.Price)
		prc, _ := strconv.ParseFloat(trade.Price, 64)
		priceChannel <- shared.PriceUpdate{Exchange: "Binance", Price: prc, Updated: time.Now()}
	}
}
