package main

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()

	original := DumpedRequest{
		Method: "POST",
		URL:    "/api/test?foo=bar",
		Host:   "example.com",
		Scheme: "https",
		Headers: http.Header{
			"Content-Type":  {"application/json"},
			"Authorization": {"Bearer token123"},
		},
		Body:      []byte(`{"key":"value"}`),
		Timestamp: time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
	}

	filename, err := saveDump(dir, original)
	if err != nil {
		t.Fatalf("saveDump: %v", err)
	}

	if filepath.Ext(filename) != ".gob" {
		t.Errorf("expected .gob extension, got %s", filename)
	}

	loaded, err := loadDump(filepath.Join(dir, filename))
	if err != nil {
		t.Fatalf("loadDump: %v", err)
	}

	if loaded.Method != original.Method {
		t.Errorf("method: got %q, want %q", loaded.Method, original.Method)
	}
	if loaded.URL != original.URL {
		t.Errorf("url: got %q, want %q", loaded.URL, original.URL)
	}
	if loaded.Host != original.Host {
		t.Errorf("host: got %q, want %q", loaded.Host, original.Host)
	}
	if loaded.Scheme != original.Scheme {
		t.Errorf("scheme: got %q, want %q", loaded.Scheme, original.Scheme)
	}
	if loaded.Headers.Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type header: got %q", loaded.Headers.Get("Content-Type"))
	}
	if loaded.Headers.Get("Authorization") != "Bearer token123" {
		t.Errorf("Authorization header: got %q", loaded.Headers.Get("Authorization"))
	}
	if string(loaded.Body) != string(original.Body) {
		t.Errorf("body: got %q, want %q", loaded.Body, original.Body)
	}
	if !loaded.Timestamp.Equal(original.Timestamp) {
		t.Errorf("timestamp: got %v, want %v", loaded.Timestamp, original.Timestamp)
	}
}

func TestSaveLoadEmptyBody(t *testing.T) {
	dir := t.TempDir()

	original := DumpedRequest{
		Method:    "GET",
		URL:       "/health",
		Host:      "localhost:8080",
		Scheme:    "http",
		Headers:   http.Header{"Accept": {"*/*"}},
		Body:      nil,
		Timestamp: time.Now(),
	}

	filename, err := saveDump(dir, original)
	if err != nil {
		t.Fatalf("saveDump: %v", err)
	}

	loaded, err := loadDump(filepath.Join(dir, filename))
	if err != nil {
		t.Fatalf("loadDump: %v", err)
	}

	if len(loaded.Body) != 0 {
		t.Errorf("expected empty body, got %d bytes", len(loaded.Body))
	}
}

func TestSaveUniqueness(t *testing.T) {
	dir := t.TempDir()

	req := DumpedRequest{
		Method:    "GET",
		URL:       "/test",
		Host:      "localhost",
		Scheme:    "http",
		Headers:   http.Header{},
		Timestamp: time.Now(),
	}

	f1, err := saveDump(dir, req)
	if err != nil {
		t.Fatalf("first save: %v", err)
	}

	req.Body = []byte("different")
	f2, err := saveDump(dir, req)
	if err != nil {
		t.Fatalf("second save: %v", err)
	}

	if f1 == f2 {
		t.Error("expected different filenames for different requests")
	}
}

func TestLoadDumpNotFound(t *testing.T) {
	_, err := loadDump(filepath.Join(t.TempDir(), "missing.gob"))
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestLoadDumpCorrupt(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "corrupt.gob")
	err := os.WriteFile(path, []byte("not a gob"), 0o644)
	if err != nil {
		t.Fatalf("writing corrupt file: %v", err)
	}

	_, err = loadDump(path)
	if err == nil {
		t.Error("expected error for corrupt file")
	}
}
