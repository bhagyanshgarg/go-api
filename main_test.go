package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	logging(newMux()).ServeHTTP(rec, req)
	return rec
}

func TestPing(t *testing.T) {
	rec := do("GET", "/ping", "")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"message":"pong"}` {
		t.Errorf("got %d %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestEcho(t *testing.T) {
	tests := []struct {
		name   string
		method string
		body   string
		code   int
	}{
		{"valid", "POST", `{"hello":"world"}`, http.StatusOK},
		{"invalid json", "POST", `oops`, http.StatusBadRequest},
		{"empty body", "POST", ``, http.StatusBadRequest},
		{"too large", "POST", `{"a":"` + strings.Repeat("x", maxBodyBytes) + `"}`, http.StatusRequestEntityTooLarge},
		{"wrong method", "GET", ``, http.StatusMethodNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if rec := do(tc.method, "/echo", tc.body); rec.Code != tc.code {
				t.Errorf("code = %d, want %d (%s)", rec.Code, tc.code, rec.Body.String())
			}
		})
	}
	if got := do("POST", "/echo", `{"hello":"world"}`).Body.String(); strings.TrimSpace(got) != `{"hello":"world"}` {
		t.Errorf("echo body = %q", got)
	}
}
