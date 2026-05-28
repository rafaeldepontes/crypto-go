package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/rafaeldepontes/crypto-go/internal/cryptos"
	hs "github.com/rafaeldepontes/crypto-go/internal/hub"
	"github.com/rafaeldepontes/crypto-go/internal/logger"
)

var hub *hs.Hub

func main() {
	log := logger.New()
	hub = hs.NewHub(log.With("service", "hub"))
	
	go cryptos.StartWS(hub, log.With("service", "crypto-websocket"))

	port := os.Getenv("BACKEND_PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /cryptos", stockMiddleware)

	log.Info("Application running on", "port", port)
	log.Error("HTTP Server stopped", "reason", http.ListenAndServe(":"+port, mux))
}

func stockMiddleware(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	client := hub.Subscribe()
	defer hub.Unsubscribe(client)

	ctx := r.Context()
	for {
		select {
		case msg := <-client:
			fmt.Fprintf(w, "{ \"data\": %s }\n", msg)
			flusher.Flush()
			time.Sleep(1 * time.Second)
		case <-ctx.Done():
			return
		}
	}
}
