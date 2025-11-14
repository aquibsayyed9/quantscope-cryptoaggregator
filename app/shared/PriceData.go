package shared

import (
	"sync"
	"time"
)

type PriceUpdate struct {
	Exchange string    `json:"exchange"`
	Price    float64   `json:"price"`
	Updated  time.Time `json:"updated"`
}

type PriceData struct {
	Mu      sync.RWMutex
	Latest  map[string]float64 `json:"latest"`
	Average float64            `json:"average"`
	Updated time.Time          `json:"updated"`
}
