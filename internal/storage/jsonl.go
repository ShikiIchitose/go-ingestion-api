package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/ShikiIchitose/go-ingestion-api/internal/model"
)

const (
	defaultDirectoryMode = 0o755
	defaultFileMode      = 0o644
)

type JSONLWriter struct {
	mu   sync.Mutex
	file *os.File
}

func NewJSONLWriter(path string) (*JSONLWriter, error) {
	parentDir := filepath.Dir(path)

	if err := os.MkdirAll(parentDir, defaultDirectoryMode); err != nil {
		return nil, fmt.Errorf("create raw events directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, defaultFileMode)
	if err != nil {
		return nil, fmt.Errorf("open raw events file: %w", err)
	}

	return &JSONLWriter{
		file: file,
	}, nil
}

func (w *JSONLWriter) WriteEvent(event model.Event) error {
	if w == nil || w.file == nil {
		return errors.New("jsonl writer is not initialized")
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if err := json.NewEncoder(w.file).Encode(event); err != nil {
		return fmt.Errorf("write raw event: %w", err)
	}

	return nil
}

func (w *JSONLWriter) Close() error {
	if w == nil || w.file == nil {
		return nil
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	file := w.file
	w.file = nil

	if err := file.Close(); err != nil {
		return fmt.Errorf("close raw events file: %w", err)
	}

	return nil
}
