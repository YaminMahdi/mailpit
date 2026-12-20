package apiv1

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/axllent/mailpit/config"
	"github.com/axllent/mailpit/internal/storage"
)

func TestCaptureSMS(t *testing.T) {
	initTestDB(t)
	old := config.TagsDisableXTags
	config.TagsDisableXTags = true
	t.Cleanup(func() { config.TagsDisableXTags = old })

	req := httptest.NewRequest(http.MethodPost, "/api/messages", strings.NewReader(
		`{"to":"+15550100","from":"MyApp","project":"QA","message":"Your OTP is 000456","metadata":{"type":"login"}}`))
	req.SetBasicAuth("tester", "secret")
	w := httptest.NewRecorder()
	CaptureSMS(w, req)
	var response smsResponse
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.ID == "" || response.Status != "received" {
		t.Fatalf("response %d: %s", w.Code, w.Body)
	}

	list, err := storage.List(0, 0, 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %+v, %v", list, err)
	}
	m := list[0]
	if m.ID != response.ID || !m.SMS || m.OTP != "000456" || m.Read || m.Username != "tester" ||
		m.From.Name != "MyApp" || len(m.To) != 1 || m.To[0].Name != "+15550100" || m.Subject != "SMS · QA" ||
		!slices.Contains(m.Tags, "SMS") || m.Attachments != 1 {
		t.Fatalf("unexpected summary: %+v", m)
	}

	storage.ReindexAll()
	found, _, err := storage.Search("tag:SMS", "", 0, 0, 10)
	if err != nil || len(found) != 1 || !found[0].SMS || found[0].OTP != "000456" {
		t.Fatalf("search: %+v, %v", found, err)
	}
}

func TestInvalidSMS(t *testing.T) {
	for _, body := range []string{
		`{}`, `{"to":"123","message":" "}`, `{"message":"hello"}`, `{"to":123,"message":"hello"}`,
		`{"to":"123","from":"abc\r\nX-Tags: fake","message":"hello"}`,
		`{"to":"123","message":"hello"}{}`,
	} {
		w := httptest.NewRecorder()
		CaptureSMS(w, httptest.NewRequest(http.MethodPost, "/api/messages", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d", body, w.Code)
		}
	}
	w := httptest.NewRecorder()
	CaptureSMS(w, httptest.NewRequest(http.MethodPost, "/api/messages", strings.NewReader(strings.Repeat("x", 65537))))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized request: got %d", w.Code)
	}
}
