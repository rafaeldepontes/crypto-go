package hub

import (
	"encoding/json"
	"log/slog"
	"sync"

	mt "github.com/rafaeldepontes/crypto-go/internal/trade/model"
)

type Hub struct {
	mu      sync.RWMutex
	log     *slog.Logger
	clients map[chan string]struct{}
}

func NewHub(log *slog.Logger) *Hub {
	return &Hub{
		log:     log,
		clients: make(map[chan string]struct{}),
	}
}

func (h *Hub) Subscribe() chan string {
	ch := make(chan string, 100)

	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()

	return ch
}

func (h *Hub) Unsubscribe(ch chan string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, ch)
	close(ch)
}

func (h *Hub) Broadcast(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var bte mt.BinanceTradeEvent
	err := json.Unmarshal(msg, &bte)
	if err != nil {
		h.log.Error("error while parsing the trade event", "reason", err)
		return
	}

	trade, err := bte.ToTradeEvent()
	if err != nil {
		h.log.Error("error while parsing the trade event", "reason", err)
		return
	}

	for ch := range h.clients {
		select {
		case ch <- trade:
		default:
			h.log.Warn("client buffer full, dropping message")
		}
	}
}
