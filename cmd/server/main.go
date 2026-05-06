package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/ShikiIchitose/go-ingestion-api/internal/config"
)

func main() {
	cfg := config.Load()

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: newMux(),
	}

	log.Printf("starting server on :%s", cfg.Port)

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthzHandler)

	return mux
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
