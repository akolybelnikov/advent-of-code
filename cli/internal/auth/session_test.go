package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateSession(t *testing.T) {
	tests := []struct {
		name string
		token string
		status int
		contentType string
		invalid bool
		wantError bool
	}{
		{"valid", "test-token", 200, "text/plain; charset=utf-8", false, false},
		{"empty", " ", 200, "text/plain", true, true},
		{"bad request", "test-token", 400, "text/plain", true, true},
		{"unauthorized", "test-token", 401, "text/plain", true, true},
		{"forbidden", "test-token", 403, "text/plain", true, true},
		{"redirect", "test-token", 302, "text/html", true, true},
		{"public HTML", "test-token", 200, "text/html", false, true},
		{"not released", "test-token", 404, "text/plain", false, true},
		{"rate limit", "test-token", 429, "text/plain", false, true},
		{"server error", "test-token", 503, "text/plain", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				cookie, err := r.Cookie("session")
				if err != nil || cookie.Value != tt.token {
					t.Error("session cookie missing or incorrect")
				}
				w.Header().Set("Content-Type", tt.contentType)
				w.WriteHeader(tt.status)
			}))
			defer server.Close()
			err := validateSession(server.Client(), server.URL, tt.token)
			if (err != nil) != tt.wantError || errors.Is(err, ErrInvalidSession) != tt.invalid {
				t.Fatalf("unexpected validation result: %v", err)
			}
			if tt.token == " " && called {
				t.Fatal("empty token should not trigger a request")
			}
		})
	}
}

func TestValidateSessionNetworkFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close()
	err := validateSession(server.Client(), server.URL, "test-token")
	if err == nil || errors.Is(err, ErrInvalidSession) {
		t.Fatalf("expected network error, got %v", err)
	}
}
