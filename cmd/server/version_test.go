package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lukasschwab/tiir/pkg/config"
	"github.com/sethvargo/go-envconfig"
)

func TestVersionRoute(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg, err := config.Load(envconfig.MapLookuper(map[string]string{
		"TIR_STORE_TYPE": "memory",
		"TIR_API_SECRET": "configured-secret",
	}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cfg.App.Close(); err != nil {
			t.Error(err)
		}
	})
	handler := newHandler(cfg)

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/version", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /version: status %d, want 200; body: %s", w.Code, w.Body)
	}
	for key, want := range map[string]string{
		"Cache-Control": "no-store",
		"Content-Type":  "application/json",
	} {
		if got := w.Header().Get(key); got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
	var body struct {
		Go       string            `json:"go"`
		Path     *string           `json:"path"`
		Settings map[string]string `json:"settings"`
	}
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Go == "" || body.Path == nil || body.Settings == nil {
		t.Errorf("incomplete version body: %+v", body)
	}

	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodHead, "/version", nil))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("HEAD without API key: status %d, want 401", w.Code)
	}

	for _, method := range []string{http.MethodHead, http.MethodPost} {
		w = httptest.NewRecorder()
		req := httptest.NewRequest(method, "/version", nil)
		req.Header.Set("Authorization", "Bearer configured-secret")
		handler.ServeHTTP(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /version: status %d, want 405", method, w.Code)
		}
	}
}
