package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccess(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		caller caller
		err    error
		status int
		body   string
	}{
		{"allowed user is identified", "/", caller{Login: "you@example.com", Device: "phone"}, nil, 200, "You are you@example.com on phone"},
		{"allowed user opens admin", "/admin", caller{Login: "you@example.com"}, nil, 200, "admin area"},
		{"login case does not matter", "/admin", caller{Login: "YOU@example.com"}, nil, 200, "admin area"},
		{"other user is identified", "/", caller{Login: "other@example.com", Device: "laptop"}, nil, 200, "You are other@example.com on laptop"},
		{"other user is denied", "/admin", caller{Login: "other@example.com"}, nil, 403, "not allowed"},
		{"tagged device is denied", "/admin", caller{Login: "you@example.com", Tagged: true}, nil, 403, "not allowed"},
		{"tagged device greeting", "/", caller{Device: "server", Tagged: true}, nil, 200, "tagged device"},
		{"failed greeting lookup", "/", caller{}, errors.New("unknown"), 500, "could not identify caller"},
		{"failed admin lookup", "/admin", caller{}, errors.New("unknown"), 403, "not allowed"},
		{"output is escaped", "/", caller{Login: "<script>", Device: "phone"}, nil, 200, "&lt;script&gt;"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newMux(func(*http.Request) (caller, error) { return tt.caller, tt.err }, "you@example.com")
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set("X-User", "you@example.com")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.body) {
				t.Fatalf("got %d %q, want %d containing %q", rec.Code, rec.Body.String(), tt.status, tt.body)
			}
		})
	}
}
