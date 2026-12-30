package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/thehackerwire/exposed-doors/internal/settings"
)

func newTestWebHandler(t *testing.T) (http.Handler, *Core, string) {
	t.Helper()
	core := NewCore("1.0.1-test", nil)
	dist := fstest.MapFS{
		"index.html": {Data: []byte("<!doctype html><title>Exposed Doors</title>")},
		"assets/a.js": {Data: []byte("console.log('ok')")},
	}
	token := "0123456789abcdef0123456789abcdef0123456789abcdef"
	h := newWebServer(core, dist, token, newSSEHub(), []string{"127.0.0.1:8080", "localhost:8080"})
	return h, core, token
}

func TestWebUIAuthAndStatic(t *testing.T) {
	h, _, token := newTestWebHandler(t)

	// Unauthenticated API -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/info", nil)
	req.Host = "127.0.0.1:8080"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/info unauth: got %d, want 401", rec.Code)
	}

	// Unauthenticated page -> 403
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "127.0.0.1:8080"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("GET / unauth: got %d, want 403", rec.Code)
	}

	// Token exchange -> 302 with HttpOnly SameSite=Strict cookie
	req = httptest.NewRequest(http.MethodGet, "/?token="+token, nil)
	req.Host = "127.0.0.1:8080"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("GET /?token=: got %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Fatalf("redirect Location: got %q, want /", loc)
	}
	var sessionCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookieName {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		t.Fatalf("expected %s cookie to be set", sessionCookieName)
	}
	if !sessionCookie.HttpOnly || sessionCookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie flags wrong: HttpOnly=%v SameSite=%v", sessionCookie.HttpOnly, sessionCookie.SameSite)
	}

	// Authenticated GET / serves index.html
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "127.0.0.1:8080"
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Exposed Doors") {
		t.Fatalf("GET / auth: code=%d body=%q", rec.Code, rec.Body.String())
	}

	// Authenticated GET /api/info
	req = httptest.NewRequest(http.MethodGet, "/api/info", nil)
	req.Host = "127.0.0.1:8080"
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/info auth: got %d, want 200", rec.Code)
	}
	var info map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatalf("decode info: %v", err)
	}
	if info["mode"] != "web" || info["version"] != "1.0.1-test" {
		t.Fatalf("unexpected info: %#v", info)
	}
}

func TestWebUISettingsLogsReportAndSecurityHeaders(t *testing.T) {
	h, _, token := newTestWebHandler(t)
	cookie := &http.Cookie{Name: sessionCookieName, Value: token}

	// Host header rejected
	req := httptest.NewRequest(http.MethodGet, "/api/info", nil)
	req.Host = "evil.com"
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("bad host: got %d, want 403", rec.Code)
	}

	// Cross-origin rejected
	req = httptest.NewRequest(http.MethodGet, "/api/info", nil)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Origin", "https://evil.com")
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("bad origin: got %d, want 403", rec.Code)
	}

	// PUT /api/settings then GET /api/settings
	s := settings.Default()
	s.Theme = "light"
	body, _ := json.Marshal(s)
	req = httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewReader(body))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Origin", "http://127.0.0.1:8080")
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("PUT /api/settings: got %d, want 204", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	req.Host = "127.0.0.1:8080"
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/settings: got %d, want 200", rec.Code)
	}
	var got settings.Settings
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode settings: %v", err)
	}
	if got.Theme != "light" {
		t.Fatalf("got theme %q, want light", got.Theme)
	}

	// GET /api/logs
	req = httptest.NewRequest(http.MethodGet, "/api/logs", nil)
	req.Host = "127.0.0.1:8080"
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/logs: got %d, want 200", rec.Code)
	}

	// GET /api/report (initially null)
	req = httptest.NewRequest(http.MethodGet, "/api/report", nil)
	req.Host = "127.0.0.1:8080"
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "null" {
		t.Fatalf("GET /api/report: code=%d body=%q", rec.Code, rec.Body.String())
	}
}
