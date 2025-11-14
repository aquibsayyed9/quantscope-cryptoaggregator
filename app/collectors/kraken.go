package collectors

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"pricaggregator/shared"
	"time"
)

type BidAsk struct {
	Price float64 `json:"price"`
	Qty   float64 `json:"qty"`
}

type Data struct {
	Symbol   string   `json:"symbol"`
	Bids     []BidAsk `json:"bids"`
	Asks     []BidAsk `json:"asks"`
	Checksum int      `json:"checksum"`
}

type KrakenData struct {
	Channel string `json:"channel"`
	Type    string `json:"type"`
	Data    Data   `json:"data"`
}

type KrakenTickerData struct {
	Channel string `json:"channel"`
	Type    string `json:"type"`
	Data    []struct {
		Symbol    string  `json:"symbol"`
		Bid       float64 `json:"bid"`
		BidQty    float64 `json:"bid_qty"`
		Ask       float64 `json:"ask"`
		AskQty    float64 `json:"ask_qty"`
		Last      float64 `json:"last"`
		Volume    float64 `json:"volume"`
		Vwap      float64 `json:"vwap"`
		Low       float64 `json:"low"`
		High      float64 `json:"high"`
		Change    float64 `json:"change"`
		ChangePct float64 `json:"change_pct"`
	} `json:"data"`
}

func GetMessageKraken(addr string, priceChannel chan shared.PriceUpdate) (string, error) {
	conn, _, err := websocket.DefaultDialer.Dial(addr, nil)
	if err != nil {
		fmt.Println("Error when connecting to Kraken: ", err)
	}
	defer conn.Close()

	subscribeMsg := []byte(`{
		"method":"subscribe",
		"params": {
			"channel": "ticker",
			"symbol": ["BTC/USD"]
		}
	}`)
	err = conn.WriteMessage(websocket.TextMessage, subscribeMsg)
	if err != nil {
		fmt.Println("Error in subscribing to Kraken socket:", err)
		return "", nil
	}

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("Error in reading message, moving to next read", err)
		}
		//fmt.Println("full message dump from Kraken:", string(msg))
		var krakenData KrakenTickerData
		err = json.Unmarshal(msg, &krakenData)
		if err != nil {
			fmt.Println("Error in unmarshaling kraken data", err)
			return "", err
		}
		if len(krakenData.Data) == 0 {
			continue
		}
		prc := krakenData.Data[0].Last
		priceChannel <- shared.PriceUpdate{Exchange: "Kraken", Price: prc, Updated: time.Now()}

	}
}
