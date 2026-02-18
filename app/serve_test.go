package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nikooo777/snago/dump"
)

func TestDumpHandler(t *testing.T) {
	dir := t.TempDir()
	handler := &dumpHandler{dir: dir}

	body := `{"test":"data"}`
	req := httptest.NewRequest(http.MethodPost, "/api/webhook?sig=abc", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Custom", "value")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want %d", rec.Code, http.StatusOK)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading dump dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 dump file, got %d", len(entries))
	}

	loaded, err := dump.Load(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatalf("loadDump: %v", err)
	}

	if loaded.Method != http.MethodPost {
		t.Errorf("method: got %q, want %q", loaded.Method, http.MethodPost)
	}
	if loaded.URL != "/api/webhook?sig=abc" {
		t.Errorf("url: got %q, want %q", loaded.URL, "/api/webhook?sig=abc")
	}
	if string(loaded.Body) != body {
		t.Errorf("body: got %q, want %q", loaded.Body, body)
	}
	if loaded.Headers.Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type: got %q", loaded.Headers.Get("Content-Type"))
	}
	if loaded.Headers.Get("X-Custom") != "value" {
		t.Errorf("X-Custom: got %q", loaded.Headers.Get("X-Custom"))
	}
}

func TestDumpHandlerSchemeFromProxy(t *testing.T) {
	dir := t.TempDir()
	handler := &dumpHandler{dir: dir}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-Proto", "https")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading dump dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 dump file, got %d", len(entries))
	}

	loaded, err := dump.Load(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatalf("loadDump: %v", err)
	}

	if loaded.Scheme != "https" {
		t.Errorf("scheme: got %q, want %q", loaded.Scheme, "https")
	}
}

func TestDumpHandlerDefaultScheme(t *testing.T) {
	dir := t.TempDir()
	handler := &dumpHandler{dir: dir}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading dump dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 dump file, got %d", len(entries))
	}

	loaded, err := dump.Load(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatalf("loadDump: %v", err)
	}

	if loaded.Scheme != "http" {
		t.Errorf("scheme: got %q, want %q", loaded.Scheme, "http")
	}
}

func TestDumpHandlerEmptyBody(t *testing.T) {
	dir := t.TempDir()
	handler := &dumpHandler{dir: dir}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want %d", rec.Code, http.StatusOK)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading dump dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 dump file, got %d", len(entries))
	}

	loaded, err := dump.Load(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatalf("loadDump: %v", err)
	}

	if len(loaded.Body) != 0 {
		t.Errorf("expected empty body, got %d bytes", len(loaded.Body))
	}
}
