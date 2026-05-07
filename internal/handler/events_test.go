package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ShikiIchitose/go-ingestion-api/internal/model"
	"github.com/ShikiIchitose/go-ingestion-api/internal/reference"
)

type fakeEventWriter struct {
	events []model.Event
	err    error
}

func (w *fakeEventWriter) WriteEvent(event model.Event) error {
	if w.err != nil {
		return w.err
	}

	w.events = append(w.events, event)
	return nil
}

type testAcceptedResponse struct {
	Status  string `json:"status"`
	EventID string `json:"event_id"`
}

type testRejectedResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

func TestEventsHandlerAcceptsValidEvent(t *testing.T) {
	writer := &fakeEventWriter{}
	handler := newTestEventsHandler(writer)

	recorder := performEventsRequest(t, handler, http.MethodPost, "application/json", validEventPayload())

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, recorder.Code)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	if len(writer.events) != 1 {
		t.Fatalf("expected 1 written event, got %d", len(writer.events))
	}

	if writer.events[0].EventID != "evt_000001" {
		t.Fatalf("expected written event_id evt_000001, got %q", writer.events[0].EventID)
	}

	var response testAcceptedResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("expected accepted response JSON to decode, got error: %v", err)
	}

	if response.Status != "accepted" {
		t.Fatalf("expected status accepted, got %q", response.Status)
	}

	if response.EventID != "evt_000001" {
		t.Fatalf("expected event_id evt_000001, got %q", response.EventID)
	}
}

func TestEventsHandlerAcceptsJSONContentTypeWithCharset(t *testing.T) {
	writer := &fakeEventWriter{}
	handler := newTestEventsHandler(writer)

	recorder := performEventsRequest(
		t,
		handler,
		http.MethodPost,
		"application/json; charset=utf-8",
		validEventPayload(),
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, recorder.Code)
	}

	if len(writer.events) != 1 {
		t.Fatalf("expected 1 written event, got %d", len(writer.events))
	}
}

func TestEventsHandlerRejectsInvalidPayload(t *testing.T) {
	writer := &fakeEventWriter{}
	handler := newTestEventsHandler(writer)

	body := strings.Replace(validEventPayload(), `"event_id": "evt_000001"`, `"event_id": ""`, 1)

	recorder := performEventsRequest(t, handler, http.MethodPost, "application/json", body)

	assertRejectedResponse(t, recorder, http.StatusBadRequest, "missing event_id")

	if len(writer.events) != 0 {
		t.Fatalf("expected no written events, got %d", len(writer.events))
	}
}

func TestEventsHandlerRejectsMalformedJSON(t *testing.T) {
	writer := &fakeEventWriter{}
	handler := newTestEventsHandler(writer)

	recorder := performEventsRequest(t, handler, http.MethodPost, "application/json", `{"event_id":`)

	assertRejectedResponse(t, recorder, http.StatusBadRequest, errorInvalidJSON)

	if len(writer.events) != 0 {
		t.Fatalf("expected no written events, got %d", len(writer.events))
	}
}

func TestEventsHandlerRejectsUnknownJSONField(t *testing.T) {
	writer := &fakeEventWriter{}
	handler := newTestEventsHandler(writer)

	body := strings.Replace(validEventPayload(), `"output_tokens": 319`, `"output_tokens": 319, "unexpected": true`, 1)

	recorder := performEventsRequest(t, handler, http.MethodPost, "application/json", body)

	assertRejectedResponse(t, recorder, http.StatusBadRequest, errorUnknownField)

	if len(writer.events) != 0 {
		t.Fatalf("expected no written events, got %d", len(writer.events))
	}
}

func TestEventsHandlerRejectsMissingContentType(t *testing.T) {
	writer := &fakeEventWriter{}
	handler := newTestEventsHandler(writer)

	recorder := performEventsRequest(t, handler, http.MethodPost, "", validEventPayload())

	assertRejectedResponse(t, recorder, http.StatusUnsupportedMediaType, errorUnsupportedContentType)

	if len(writer.events) != 0 {
		t.Fatalf("expected no written events, got %d", len(writer.events))
	}
}

func TestEventsHandlerRejectsUnsupportedContentType(t *testing.T) {
	writer := &fakeEventWriter{}
	handler := newTestEventsHandler(writer)

	recorder := performEventsRequest(t, handler, http.MethodPost, "text/plain", validEventPayload())

	assertRejectedResponse(t, recorder, http.StatusUnsupportedMediaType, errorUnsupportedContentType)

	if len(writer.events) != 0 {
		t.Fatalf("expected no written events, got %d", len(writer.events))
	}
}

func TestEventsHandlerRejectsRequestBodyTooLarge(t *testing.T) {
	writer := &fakeEventWriter{}
	handler := newTestEventsHandler(writer)

	body := strings.Repeat(" ", int(MaxEventRequestBodyBytes)+1)

	recorder := performEventsRequest(t, handler, http.MethodPost, "application/json", body)

	assertRejectedResponse(t, recorder, http.StatusRequestEntityTooLarge, errorRequestBodyTooLarge)

	if len(writer.events) != 0 {
		t.Fatalf("expected no written events, got %d", len(writer.events))
	}
}

func TestEventsHandlerRejectsUnsupportedMethod(t *testing.T) {
	writer := &fakeEventWriter{}
	handler := newTestEventsHandler(writer)

	recorder := performEventsRequest(t, handler, http.MethodGet, "application/json", "")

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, recorder.Code)
	}

	if got := recorder.Header().Get("Allow"); got != http.MethodPost {
		t.Fatalf("expected Allow header %q, got %q", http.MethodPost, got)
	}

	if len(writer.events) != 0 {
		t.Fatalf("expected no written events, got %d", len(writer.events))
	}
}

func TestEventsHandlerReturnsStorageError(t *testing.T) {
	writer := &fakeEventWriter{err: errors.New("write failed")}
	handler := newTestEventsHandler(writer)

	recorder := performEventsRequest(t, handler, http.MethodPost, "application/json", validEventPayload())

	assertRejectedResponse(t, recorder, http.StatusInternalServerError, errorStorage)
}

func newTestEventsHandler(writer *fakeEventWriter) *EventsHandler {
	refs := reference.NewStore(
		[]reference.User{
			{
				UserID:   "usr_0001",
				TeamName: "Engineering",
			},
		},
		[]reference.Tool{
			{
				ToolCode: "chatgpt_enterprise",
				ToolName: "ChatGPT Enterprise",
			},
		},
	)

	return NewEventsHandler(refs, writer)
}

func performEventsRequest(
	t *testing.T,
	handler http.Handler,
	method string,
	contentType string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequest(method, "/events", strings.NewReader(body))
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	return recorder
}

func assertRejectedResponse(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
	expectedStatus int,
	expectedError string,
) {
	t.Helper()

	if recorder.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d", expectedStatus, recorder.Code)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	var response testRejectedResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("expected rejected response JSON to decode, got error: %v", err)
	}

	if response.Status != "rejected" {
		t.Fatalf("expected status rejected, got %q", response.Status)
	}

	if response.Error != expectedError {
		t.Fatalf("expected error %q, got %q", expectedError, response.Error)
	}
}

func validEventPayload() string {
	return `{
		"event_id": "evt_000001",
		"occurred_at": "2025-12-01T09:15:20Z",
		"user_id": "usr_0001",
		"tool_code": "chatgpt_enterprise",
		"event_type": "prompt_submitted",
		"session_id": "ses_000001",
		"prompt_count": 1,
		"input_tokens": 842,
		"output_tokens": 319
	}`
}
