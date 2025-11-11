# Real-Time Crypto Price Aggregator

WebSocket-based system that aggregates real-time Bitcoin prices across multiple cryptocurrency exchanges and calculates average market price.

## Features

- Concurrent WebSocket connections to Binance, Coinbase, and Kraken
- Real-time price aggregation using Go channels and goroutines
- HTTP API to query current prices
- Live web dashboard showing prices from all exchanges

## Architecture
```
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│   Binance   │  │  Coinbase   │  │   Kraken    │
│  WebSocket  │  │  WebSocket  │  │  WebSocket  │
└──────┬──────┘  └──────┬──────┘  └──────┬──────┘
       │                │                │
       └────────┬───────┴────────┬───────┘
                │                │
           [Price Channel]       │
                │                │
        ┌───────▼────────────────▼───────┐
        │   Aggregator (goroutine)       │
        │   - Collects prices            │
        │   - Calculates average         │
        │   - Updates shared state       │
        └────────────┬───────────────────┘
                     │
            ┌────────▼─────────┐
            │   HTTP Server    │
            │   GET /prices    │
            │   GET /          │
            └──────────────────┘
```

## Tech Stack

- **Language:** Go 1.25+
- **WebSockets:** gorilla/websocket
- **Concurrency:** Goroutines, channels, sync.RWMutex
- **HTTP:** Gin framework

## Installation
```bash
git clone https://github.com/aquibsayyed9/quantscope-cryptoaggregator
cd crypto-aggregator
go mod download
go run main.go
```

## Usage

**Start the server:**
```bash
go run main.go
```

**Access dashboard:**
```
http://localhost:8080
```

**API Endpoints:**
```bash
# Get current prices
curl http://localhost:8080/prices

# Response:
{
  "prices": {
    "Binance": 103478.59,
    "Coinbase": 103454.58,
    "Kraken": 103520.10
  },
  "average": 103484.42,
  "timestamp": "2024-11-12T10:30:00Z"
}
```

## Project Structure
```
.
├── main.go              # Entry point, HTTP server
├── collectors/          # Exchange WebSocket clients
│   ├── binance.go
│   ├── coinbase.go
│   └── kraken.go
├── aggregator/          # Price aggregation logic
│   └── aggregator.go
└── README.md
```

## License

MIT
