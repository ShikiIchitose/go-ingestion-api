package validation

import (
	"testing"

	"github.com/ShikiIchitose/go-ingestion-api/internal/model"
	"github.com/ShikiIchitose/go-ingestion-api/internal/reference"
)

func TestValidateEventAcceptsValidPromptSubmittedEvent(t *testing.T) {
	event := validEvent()

	if err := ValidateEvent(event); err != nil {
		t.Fatalf("expected valid event, got error: %v", err)
	}
}

func TestValidateEventAcceptsValidToolSessionStartedEvent(t *testing.T) {
	zero := 0

	event := validEvent()
	event.EventID = "evt_000002"
	event.EventType = model.EventTypeToolSessionStarted
	event.PromptCount = &zero
	event.InputTokens = &zero
	event.OutputTokens = &zero

	if err := ValidateEvent(event); err != nil {
		t.Fatalf("expected valid tool_session_started event, got error: %v", err)
	}
}

func TestValidateEventRejectsInvalidEvents(t *testing.T) {
	tests := []struct {
		name        string
		modify      func(*model.Event)
		expectedErr string
	}{
		{
			name: "missing event_id",
			modify: func(event *model.Event) {
				event.EventID = ""
			},
			expectedErr: "missing event_id",
		},
		{
			name: "missing occurred_at",
			modify: func(event *model.Event) {
				event.OccurredAt = ""
			},
			expectedErr: "missing occurred_at",
		},
		{
			name: "invalid occurred_at",
			modify: func(event *model.Event) {
				event.OccurredAt = "2025-12-01 09:15:20"
			},
			expectedErr: "invalid occurred_at",
		},
		{
			name: "missing user_id",
			modify: func(event *model.Event) {
				event.UserID = ""
			},
			expectedErr: "missing user_id",
		},
		{
			name: "missing tool_code",
			modify: func(event *model.Event) {
				event.ToolCode = ""
			},
			expectedErr: "missing tool_code",
		},
		{
			name: "missing event_type",
			modify: func(event *model.Event) {
				event.EventType = ""
			},
			expectedErr: "missing event_type",
		},
		{
			name: "invalid event_type",
			modify: func(event *model.Event) {
				event.EventType = "session_ended"
			},
			expectedErr: "invalid event_type",
		},
		{
			name: "missing session_id",
			modify: func(event *model.Event) {
				event.SessionID = ""
			},
			expectedErr: "missing session_id",
		},
		{
			name: "missing prompt_count",
			modify: func(event *model.Event) {
				event.PromptCount = nil
			},
			expectedErr: "missing prompt_count",
		},
		{
			name: "negative prompt_count",
			modify: func(event *model.Event) {
				value := -1
				event.PromptCount = &value
			},
			expectedErr: "negative prompt_count",
		},
		{
			name: "missing input_tokens",
			modify: func(event *model.Event) {
				event.InputTokens = nil
			},
			expectedErr: "missing input_tokens",
		},
		{
			name: "negative input_tokens",
			modify: func(event *model.Event) {
				value := -1
				event.InputTokens = &value
			},
			expectedErr: "negative input_tokens",
		},
		{
			name: "missing output_tokens",
			modify: func(event *model.Event) {
				event.OutputTokens = nil
			},
			expectedErr: "missing output_tokens",
		},
		{
			name: "negative output_tokens",
			modify: func(event *model.Event) {
				value := -1
				event.OutputTokens = &value
			},
			expectedErr: "negative output_tokens",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := validEvent()
			tt.modify(&event)

			err := ValidateEvent(event)
			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.expectedErr)
			}

			if err.Error() != tt.expectedErr {
				t.Fatalf("expected error %q, got %q", tt.expectedErr, err.Error())
			}
		})
	}
}

func TestValidateEventWithReferencesAcceptsKnownReferences(t *testing.T) {
	event := validEvent()
	refs := validReferences()

	if err := ValidateEventWithReferences(event, refs); err != nil {
		t.Fatalf("expected known references to pass, got error: %v", err)
	}
}

func TestValidateEventWithReferencesRejectsUnknownReferences(t *testing.T) {
	tests := []struct {
		name        string
		modify      func(*model.Event)
		expectedErr string
	}{
		{
			name: "unknown user_id",
			modify: func(event *model.Event) {
				event.UserID = "usr_unknown"
			},
			expectedErr: "unknown user_id",
		},
		{
			name: "unknown tool_code",
			modify: func(event *model.Event) {
				event.ToolCode = "unknown_tool"
			},
			expectedErr: "unknown tool_code",
		},
		{
			name: "structural validation still runs first",
			modify: func(event *model.Event) {
				event.UserID = ""
			},
			expectedErr: "missing user_id",
		},
	}

	refs := validReferences()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := validEvent()
			tt.modify(&event)

			err := ValidateEventWithReferences(event, refs)
			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.expectedErr)
			}

			if err.Error() != tt.expectedErr {
				t.Fatalf("expected error %q, got %q", tt.expectedErr, err.Error())
			}
		})
	}
}

func validEvent() model.Event {
	promptCount := 1
	inputTokens := 842
	outputTokens := 319

	return model.Event{
		EventID:      "evt_000001",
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

func validReferences() *reference.Store {
	return reference.NewStore(
		[]reference.User{
			{UserID: "usr_0001", TeamName: "Engineering"},
			{UserID: "usr_0002", TeamName: "Engineering"},
		},
		[]reference.Tool{
			{ToolCode: "chatgpt_enterprise", ToolName: "ChatGPT Enterprise"},
			{ToolCode: "github_copilot_enterprise", ToolName: "GitHub Copilot Enterprise"},
		},
	)
}
