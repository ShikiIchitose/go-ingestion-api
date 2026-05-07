package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/ShikiIchitose/go-ingestion-api/internal/config"
	"github.com/ShikiIchitose/go-ingestion-api/internal/handler"
	"github.com/ShikiIchitose/go-ingestion-api/internal/reference"
	"github.com/ShikiIchitose/go-ingestion-api/internal/storage"
)

func main() {
	cfg := config.Load()

	refs, err := reference.Load(cfg.UsersPath, cfg.ToolsPath)
	if err != nil {
		log.Fatalf("load reference data: %v", err)
	}

	writer, err := storage.NewJSONLWriter(cfg.RawEventsPath)
	if err != nil {
		log.Fatalf("open raw events writer: %v", err)
	}
	defer func() {
		if err := writer.Close(); err != nil {
			log.Printf("close raw events writer: %v", err)
		}
	}()

	eventsHandler := handler.NewEventsHandler(refs, writer)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: newMux(eventsHandler),
	}

	log.Printf("starting server on :%s", cfg.Port)

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func newMux(eventHandlers ...http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthzHandler)

	if len(eventHandlers) > 0 && eventHandlers[0] != nil {
		mux.Handle("/events", eventHandlers[0])
	}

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
