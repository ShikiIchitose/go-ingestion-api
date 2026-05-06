package storage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ShikiIchitose/go-ingestion-api/internal/model"
)

func TestNewJSONLWriterCreatesParentDirectory(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "nested", "raw", "events.jsonl")

	writer, err := NewJSONLWriter(outputPath)
	if err != nil {
		t.Fatalf("expected writer to be created, got error: %v", err)
	}
	defer closeWriter(t, writer)

	if _, err := os.Stat(filepath.Dir(outputPath)); err != nil {
		t.Fatalf("expected parent directory to exist, got error: %v", err)
	}
}

func TestJSONLWriterWritesOneEventAsOneLine(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "events.jsonl")

	writer, err := NewJSONLWriter(outputPath)
	if err != nil {
		t.Fatalf("expected writer to be created, got error: %v", err)
	}
	defer closeWriter(t, writer)

	event := validStorageEvent("evt_000001")
	if err := writer.WriteEvent(event); err != nil {
		t.Fatalf("expected event to be written, got error: %v", err)
	}

	closeWriter(t, writer)

	lines := readLines(t, outputPath)
	if len(lines) != 1 {
		t.Fatalf("expected 1 JSONL line, got %d", len(lines))
	}

	var decoded model.Event
	if err := json.Unmarshal([]byte(lines[0]), &decoded); err != nil {
		t.Fatalf("expected line to be valid JSON, got error: %v", err)
	}

	if decoded.EventID != event.EventID {
		t.Fatalf("expected event_id %q, got %q", event.EventID, decoded.EventID)
	}

	if decoded.PromptCount == nil || *decoded.PromptCount != 1 {
		t.Fatalf("expected prompt_count 1, got %#v", decoded.PromptCount)
	}
}

func TestJSONLWriterAppendsMultipleEvents(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "events.jsonl")

	writer, err := NewJSONLWriter(outputPath)
	if err != nil {
		t.Fatalf("expected writer to be created, got error: %v", err)
	}
	defer closeWriter(t, writer)

	if err := writer.WriteEvent(validStorageEvent("evt_000001")); err != nil {
		t.Fatalf("expected first event to be written, got error: %v", err)
	}

	if err := writer.WriteEvent(validStorageEvent("evt_000002")); err != nil {
		t.Fatalf("expected second event to be written, got error: %v", err)
	}

	closeWriter(t, writer)

	lines := readLines(t, outputPath)
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSONL lines, got %d", len(lines))
	}

	firstEvent := decodeEventLine(t, lines[0])
	secondEvent := decodeEventLine(t, lines[1])

	if firstEvent.EventID != "evt_000001" {
		t.Fatalf("expected first event_id evt_000001, got %q", firstEvent.EventID)
	}

	if secondEvent.EventID != "evt_000002" {
		t.Fatalf("expected second event_id evt_000002, got %q", secondEvent.EventID)
	}
}

func TestJSONLWriterDoesNotOverwriteExistingLines(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "events.jsonl")

	existingLine := `{"event_id":"evt_existing"}`
	if err := os.WriteFile(outputPath, []byte(existingLine+"\n"), defaultFileMode); err != nil {
		t.Fatalf("failed to write existing JSONL file: %v", err)
	}

	writer, err := NewJSONLWriter(outputPath)
	if err != nil {
		t.Fatalf("expected writer to be created, got error: %v", err)
	}
	defer closeWriter(t, writer)

	if err := writer.WriteEvent(validStorageEvent("evt_000001")); err != nil {
		t.Fatalf("expected event to be written, got error: %v", err)
	}

	closeWriter(t, writer)

	lines := readLines(t, outputPath)
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSONL lines, got %d", len(lines))
	}

	if lines[0] != existingLine {
		t.Fatalf("expected existing line to be preserved, got %q", lines[0])
	}

	newEvent := decodeEventLine(t, lines[1])
	if newEvent.EventID != "evt_000001" {
		t.Fatalf("expected appended event_id evt_000001, got %q", newEvent.EventID)
	}
}

func TestJSONLWriterWritesValidJSONPerLine(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "events.jsonl")

	writer, err := NewJSONLWriter(outputPath)
	if err != nil {
		t.Fatalf("expected writer to be created, got error: %v", err)
	}
	defer closeWriter(t, writer)

	if err := writer.WriteEvent(validStorageEvent("evt_000001")); err != nil {
		t.Fatalf("expected first event to be written, got error: %v", err)
	}

	if err := writer.WriteEvent(validStorageEvent("evt_000002")); err != nil {
		t.Fatalf("expected second event to be written, got error: %v", err)
	}

	closeWriter(t, writer)

	lines := readLines(t, outputPath)
	for _, line := range lines {
		if !json.Valid([]byte(line)) {
			t.Fatalf("expected valid JSON line, got %q", line)
		}
	}
}

func TestNewJSONLWriterReturnsErrorWhenOutputPathIsDirectory(t *testing.T) {
	outputPath := t.TempDir()

	if _, err := NewJSONLWriter(outputPath); err == nil {
		t.Fatal("expected directory output path to return error")
	}
}

func TestJSONLWriterReturnsErrorAfterClose(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "events.jsonl")

	writer, err := NewJSONLWriter(outputPath)
	if err != nil {
		t.Fatalf("expected writer to be created, got error: %v", err)
	}

	closeWriter(t, writer)

	if err := writer.WriteEvent(validStorageEvent("evt_000001")); err == nil {
		t.Fatal("expected write after close to return error")
	}
}

func validStorageEvent(eventID string) model.Event {
	promptCount := 1
	inputTokens := 842
	outputTokens := 319

	return model.Event{
		EventID:      eventID,
		OccurredAt:   "2025-12-01T09:15:20Z",
		UserID:       "usr_0001",
		ToolCode:     "chatgpt_enterprise",
		EventType:    model.EventTypePromptSubmitted,
		SessionID:    "ses_000001",
		PromptCount:  &promptCount,
		InputTokens:  &inputTokens,
		OutputTokens: &outputTokens,
	}
}

func readLines(t *testing.T, path string) []string {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open JSONL file: %v", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Fatalf("failed to close JSONL file: %v", err)
		}
	}()

	scanner := bufio.NewScanner(file)

	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		t.Fatalf("failed to scan JSONL file: %v", err)
	}

	return lines
}

func decodeEventLine(t *testing.T, line string) model.Event {
	t.Helper()

	var event model.Event
	if err := json.Unmarshal([]byte(line), &event); err != nil {
		t.Fatalf("failed to decode JSONL line: %v", err)
	}

	return event
}

func closeWriter(t *testing.T, writer *JSONLWriter) {
	t.Helper()

	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close writer: %v", err)
	}
}
