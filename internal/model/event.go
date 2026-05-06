package model

const (
	EventTypeToolSessionStarted = "tool_session_started"
	EventTypePromptSubmitted    = "prompt_submitted"
)

type Event struct {
	EventID      string `json:"event_id"`
	OccurredAt   string `json:"occurred_at"`
	UserID       string `json:"user_id"`
	ToolCode     string `json:"tool_code"`
	EventType    string `json:"event_type"`
	SessionID    string `json:"session_id"`
	PromptCount  *int   `json:"prompt_count"`
	InputTokens  *int   `json:"input_tokens"`
	OutputTokens *int   `json:"output_tokens"`
}

func IsAllowedEventType(eventType string) bool {
	switch eventType {
	case EventTypeToolSessionStarted, EventTypePromptSubmitted:
		return true
	default:
		return false
	}
}
