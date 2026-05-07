package handler

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/ShikiIchitose/go-ingestion-api/internal/model"
	"github.com/ShikiIchitose/go-ingestion-api/internal/reference"
	"github.com/ShikiIchitose/go-ingestion-api/internal/validation"
)

const (
	MaxEventRequestBodyBytes int64 = 1 << 20

	errorInvalidJSON            = "invalid JSON"
	errorUnknownField           = "unknown field"
	errorRequestBodyTooLarge    = "request body too large"
	errorUnsupportedContentType = "unsupported content type"
	errorStorage                = "storage error"
)

type EventWriter interface {
	WriteEvent(event model.Event) error
}

type EventsHandler struct {
	refs   *reference.Store
	writer EventWriter
}

type acceptedResponse struct {
	Status  string `json:"status"`
	EventID string `json:"event_id"`
}

type rejectedResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

func NewEventsHandler(refs *reference.Store, writer EventWriter) *EventsHandler {
	return &EventsHandler{
		refs:   refs,
		writer: writer,
	}
}

func (h *EventsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !isJSONContentType(r.Header.Get("Content-Type")) {
		writeRejected(w, http.StatusUnsupportedMediaType, errorUnsupportedContentType)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxEventRequestBodyBytes)
	defer r.Body.Close()

	event, err := decodeEvent(r.Body)
	if err != nil {
		var maxBytesError *http.MaxBytesError

		switch {
		case errors.As(err, &maxBytesError):
			writeRejected(w, http.StatusRequestEntityTooLarge, errorRequestBodyTooLarge)
		case isUnknownFieldError(err):
			writeRejected(w, http.StatusBadRequest, errorUnknownField)
		default:
			writeRejected(w, http.StatusBadRequest, errorInvalidJSON)
		}

		return
	}

	if err := validation.ValidateEventWithReferences(event, h.refs); err != nil {
		writeRejected(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.writer.WriteEvent(event); err != nil {
		writeRejected(w, http.StatusInternalServerError, errorStorage)
		return
	}

	writeJSON(w, http.StatusCreated, acceptedResponse{
		Status:  "accepted",
		EventID: event.EventID,
	})
}

func decodeEvent(body io.Reader) (model.Event, error) {
	var event model.Event

	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&event); err != nil {
		return model.Event{}, err
	}

	var extra struct{}
	if err := decoder.Decode(&extra); err != nil {
		if errors.Is(err, io.EOF) {
			return event, nil
		}

		return model.Event{}, err
	}

	return model.Event{}, errors.New("multiple JSON values")
}

func isJSONContentType(contentType string) bool {
	if strings.TrimSpace(contentType) == "" {
		return false
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}

	return mediaType == "application/json"
}

func isUnknownFieldError(err error) bool {
	return strings.HasPrefix(err.Error(), "json: unknown field ")
}

func writeRejected(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, rejectedResponse{
		Status: "rejected",
		Error:  message,
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		return
	}
}
