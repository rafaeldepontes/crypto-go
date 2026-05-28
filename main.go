package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/rafaeldepontes/crypto-go/internal/cryptos"
	hs "github.com/rafaeldepontes/crypto-go/internal/hub"
	"github.com/rafaeldepontes/crypto-go/internal/logger"
)

var hub *hs.Hub

func init() {
	_ = godotenv.Load(".env")
}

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

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", os.Getenv("FRONTEND_URL"))
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Cache-Control, Connection")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		mux.ServeHTTP(w, r)
	})

	log.Info("Application running on", "port", port)
	log.Error("HTTP Server stopped", "reason", http.ListenAndServe(":"+port, handler))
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
			fmt.Fprintf(w, "data: { \"data\": %s }\n\n", msg)
			flusher.Flush()
		case <-ctx.Done():
			return
		}
	}
}
