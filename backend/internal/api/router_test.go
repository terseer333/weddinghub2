package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"weddinghub/backend/internal/store"
)

func TestWeddingHubFlow(t *testing.T) {
	handler := New(store.NewSeeded(), slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))

	token := postJSON(t, handler, "/api/auth/login", map[string]string{
		"email":    "sarahandjames@forever.com",
		"password": "weddinghub-demo",
	}, http.StatusOK)["token"].(string)

	req := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("dashboard status = %d, want %d", res.Code, http.StatusOK)
	}

	guest := postJSONAuth(t, handler, "/api/guests", token, map[string]any{
		"name":        "Amara Vale",
		"email":       "amara@example.com",
		"group":       "Friends",
		"status":      "pending",
		"party_size":  1,
		"meal_choice": "",
	}, http.StatusCreated)
	if guest["id"] == "" {
		t.Fatal("created guest did not include id")
	}

	rsvp := postJSON(t, handler, "/api/rsvps", map[string]any{
		"name":        "Amara Vale",
		"email":       "amara@example.com",
		"status":      "attending",
		"party_size":  2,
		"meal_choice": "Wild Mushroom Risotto",
	}, http.StatusCreated)
	if rsvp["guest_id"] == "" {
		t.Fatal("submitted RSVP did not include guest_id")
	}
}

func postJSON(t *testing.T, handler http.Handler, path string, body any, wantStatus int) map[string]any {
	t.Helper()
	return postJSONAuth(t, handler, path, "", body, wantStatus)
}

func postJSONAuth(t *testing.T, handler http.Handler, path, token string, body any, wantStatus int) map[string]any {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("%s status = %d, want %d; body: %s", path, res.Code, wantStatus, res.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}
