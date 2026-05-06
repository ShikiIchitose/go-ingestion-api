package validation

import (
	"errors"
	"time"

	"github.com/ShikiIchitose/go-ingestion-api/internal/model"
	"github.com/ShikiIchitose/go-ingestion-api/internal/reference"
)

func ValidateEvent(event model.Event) error {
	if event.EventID == "" {
		return errors.New("missing event_id")
	}

	if event.OccurredAt == "" {
		return errors.New("missing occurred_at")
	}

	if _, err := time.Parse(time.RFC3339, event.OccurredAt); err != nil {
		return errors.New("invalid occurred_at")
	}

	if event.UserID == "" {
		return errors.New("missing user_id")
	}

	if event.ToolCode == "" {
		return errors.New("missing tool_code")
	}

	if event.EventType == "" {
		return errors.New("missing event_type")
	}

	if !model.IsAllowedEventType(event.EventType) {
		return errors.New("invalid event_type")
	}

	if event.SessionID == "" {
		return errors.New("missing session_id")
	}

	if event.PromptCount == nil {
		return errors.New("missing prompt_count")
	}

	if *event.PromptCount < 0 {
		return errors.New("negative prompt_count")
	}

	if event.InputTokens == nil {
		return errors.New("missing input_tokens")
	}

	if *event.InputTokens < 0 {
		return errors.New("negative input_tokens")
	}

	if event.OutputTokens == nil {
		return errors.New("missing output_tokens")
	}

	if *event.OutputTokens < 0 {
		return errors.New("negative output_tokens")
	}

	return nil
}

func ValidateEventWithReferences(event model.Event, refs *reference.Store) error {
	if err := ValidateEvent(event); err != nil {
		return err
	}

	if !refs.HasUserID(event.UserID) {
		return errors.New("unknown user_id")
	}

	if !refs.HasToolCode(event.ToolCode) {
		return errors.New("unknown tool_code")
	}

	return nil
}
