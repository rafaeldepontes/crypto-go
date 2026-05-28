package cryptos

import (
	"log/slog"

	"github.com/gorilla/websocket"
	"github.com/rafaeldepontes/crypto-go/internal/hub"
)

func StartWS(h *hub.Hub, log *slog.Logger) {
	conn, _, err := websocket.DefaultDialer.Dial(
		"wss://stream.binance.com:9443/ws/btcusdt@trade",
		nil,
	)
	if err != nil {
		log.Error("dial connection error", "reason", err)
		return
	}
	defer conn.Close()

	log.Info("connection established with ws")
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Error("reading message error", "reason", err)
			return
		}

		h.Broadcast(msg)
	}
}
