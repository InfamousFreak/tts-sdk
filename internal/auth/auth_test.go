package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"voicevideo/internal/config"
)

func echoHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func newTestConfig(key, secret string) *config.Config {
	return &config.Config{
		VoiceVideoAPIKey:    key,
		VoiceVideoAPISecret: secret,
	}
}

func TestAuthCorrectCredentials(t *testing.T) {
	cfg := newTestConfig("mykey", "mysecret")
	mw := Middleware(cfg)
	handler := mw(http.HandlerFunc(echoHandler))

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("x-api-key", "mykey")
	req.Header.Set("x-api-secret", "mysecret")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAuthWrongKey(t *testing.T) {
	cfg := newTestConfig("mykey", "mysecret")
	mw := Middleware(cfg)
	handler := mw(http.HandlerFunc(echoHandler))

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("x-api-key", "wrongkey")
	req.Header.Set("x-api-secret", "mysecret")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestAuthWrongSecret(t *testing.T) {
	cfg := newTestConfig("mykey", "mysecret")
	mw := Middleware(cfg)
	handler := mw(http.HandlerFunc(echoHandler))

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("x-api-key", "mykey")
	req.Header.Set("x-api-secret", "wrongsecret")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestAuthMissingHeaders(t *testing.T) {
	cfg := newTestConfig("mykey", "mysecret")
	mw := Middleware(cfg)
	handler := mw(http.HandlerFunc(echoHandler))

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}
