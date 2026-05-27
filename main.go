package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/rafaeldepontes/crypto-go/internal/logger"
)

func main() {
	port := os.Getenv("BACKEND_PORT")
	if port == "" {
		port = "8080"
	}
	log := logger.New()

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

	for {
		// TODO: use a real api as soon as I find one...
		fmt.Fprintf(w, "data: %s\n\n", time.Now().String())

		flusher.Flush()

		time.Sleep(1 * time.Second)
	}
}
