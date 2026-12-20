package apiv1

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/axllent/mailpit/config"
	"github.com/axllent/mailpit/internal/storage"
	"github.com/jhillyerd/enmime/v2"
)

// SMSRequest is the SMSpit message submission format.
//
// openapi:model SMSRequest
type SMSRequest struct {
	// Destination phone number
	// required: true
	// example: "+15550100"
	To string `json:"to"`
	// Sender name or phone number
	// example: MyApp
	From string `json:"from,omitempty"`
	// SMS text
	// required: true
	// example: Your verification code is 001234
	Message string `json:"message"`
	// Project name shown in the subject
	// example: default
	Project string `json:"project,omitempty"`
	// Optional application metadata
	Metadata map[string]any `json:"metadata,omitempty"`
}

// smsResponse acknowledges a captured SMS.
//
// openapi:model SMSResponse
type smsResponse struct {
	// Mailpit message ID
	ID string `json:"id"`
	// Capture status
	// example: received
	Status string `json:"status"`
	// Time of capture
	CreatedAt time.Time `json:"created_at"`
	// Submitted SMS
	Message SMSRequest `json:"message"`
}

// CaptureSMS accepts JSON on the same port and with the same authentication as the send API.
func CaptureSMS(w http.ResponseWriter, r *http.Request) {
	if config.DemoMode {
		httpJSONError(w, "this functionality has been disabled for demonstration purposes")
		return
	}

	const limit = 64 << 10
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		httpJSONErrorStatus(w, http.StatusRequestEntityTooLarge, "SMS request exceeds 64 KiB")
		return
	}
	var sms SMSRequest
	if err != nil || json.Unmarshal(body, &sms) != nil {
		httpJSONError(w, "invalid SMS request")
		return
	}
	if strings.TrimSpace(sms.To) == "" || strings.TrimSpace(sms.Message) == "" {
		httpJSONError(w, "to and message are required")
		return
	}
	for _, value := range []string{sms.To, sms.From, sms.Project} {
		if len(value) > 128 || strings.IndexFunc(value, unicode.IsControl) >= 0 {
			httpJSONError(w, "to, from and project must be at most 128 bytes without control characters")
			return
		}
	}
	if sms.Project == "" {
		sms.Project = "default"
	}

	var username *string
	if user, _, ok := r.BasicAuth(); ok {
		username = &user
	}
	now := time.Now()
	id, err := sms.store(username)
	if err != nil {
		httpJSONErrorStatus(w, http.StatusInternalServerError, "unable to capture SMS")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(smsResponse{ID: id, Status: "received", CreatedAt: now, Message: sms})
}

// Store a plain text message directly, bypassing SMTP forwarding. Phone numbers
// are display names, never routable addresses. This reuses search, pruning,
// unread state and live updates without a second database or listener.
func (sms SMSRequest) store(username *string) (string, error) {
	from := sms.From
	if from == "" {
		from = "SMS"
	}
	msg := enmime.Builder().
		From(from, "sender@sms.invalid").
		To(sms.To, "recipient@sms.invalid").
		Subject("SMS · " + sms.Project).
		Text([]byte(sms.Message))
	if sms.Metadata != nil {
		data, err := json.Marshal(sms.Metadata)
		if err != nil {
			return "", err
		}
		msg = msg.AddAttachment(data, "application/json", "metadata.json")
	}

	part, err := msg.Build()
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := part.Encode(&buf); err != nil {
		return "", err
	}
	raw := buf.Bytes()
	return storage.StoreSMS(&raw, username)
}
