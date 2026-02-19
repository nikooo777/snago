package app

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nikooo777/snago/dump"
)

func TestBodyExtractionAutoFilename(t *testing.T) {
	dir := t.TempDir()
	req := dump.Request{
		Timestamp: time.Now(),
		Headers:   http.Header{"Content-Type": {"application/json"}},
		Body:      []byte(`{"event":"push"}`),
		Method:    "POST",
		URL:       "/webhook",
		Host:      "example.com",
		Scheme:    "https",
	}

	filename, err := dump.Save(dir, req)
	if err != nil {
		t.Fatal(err)
	}

	err = runInspect(filepath.Join(dir, filename), "auto", false)
	if err != nil {
		t.Fatal(err)
	}

	base := filename[:len(filename)-len(".gob")]
	bodyFile := filepath.Join(dir, base+"_body.json")
	content, err := os.ReadFile(bodyFile)
	if err != nil {
		t.Fatalf("expected body file at %s: %v", bodyFile, err)
	}

	if string(content) != `{"event":"push"}` {
		t.Fatalf("body content = %q, want %q", content, `{"event":"push"}`)
	}
}

func TestBodyExtractionExplicitPath(t *testing.T) {
	dir := t.TempDir()
	req := dump.Request{
		Timestamp: time.Now(),
		Headers:   http.Header{},
		Body:      []byte("hello"),
		Method:    "POST",
		URL:       "/test",
		Host:      "example.com",
		Scheme:    "http",
	}

	filename, err := dump.Save(dir, req)
	if err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(dir, "output.txt")
	err = runInspect(filepath.Join(dir, filename), outPath, false)
	if err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("expected body file at %s: %v", outPath, err)
	}

	if string(content) != "hello" {
		t.Fatalf("body content = %q, want %q", content, "hello")
	}
}

func TestBodyExtractionBinaryDetection(t *testing.T) {
	dir := t.TempDir()
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00}
	req := dump.Request{
		Timestamp: time.Now(),
		Headers:   http.Header{},
		Body:      pngHeader,
		Method:    "POST",
		URL:       "/upload",
		Host:      "example.com",
		Scheme:    "http",
	}

	filename, err := dump.Save(dir, req)
	if err != nil {
		t.Fatal(err)
	}

	err = runInspect(filepath.Join(dir, filename), "auto", false)
	if err != nil {
		t.Fatal(err)
	}

	base := filename[:len(filename)-len(".gob")]
	bodyFile := filepath.Join(dir, base+"_body.png")
	content, err := os.ReadFile(bodyFile)
	if err != nil {
		t.Fatalf("expected body file at %s: %v", bodyFile, err)
	}

	if len(content) != len(pngHeader) {
		t.Fatalf("body length = %d, want %d", len(content), len(pngHeader))
	}
}

func TestBodyExtractionUnknownType(t *testing.T) {
	dir := t.TempDir()
	req := dump.Request{
		Timestamp: time.Now(),
		Headers:   http.Header{},
		Body:      []byte{0x00, 0x01, 0x02, 0x03},
		Method:    "POST",
		URL:       "/data",
		Host:      "example.com",
		Scheme:    "http",
	}

	filename, err := dump.Save(dir, req)
	if err != nil {
		t.Fatal(err)
	}

	err = runInspect(filepath.Join(dir, filename), "auto", false)
	if err != nil {
		t.Fatal(err)
	}

	base := filename[:len(filename)-len(".gob")]
	bodyFile := filepath.Join(dir, base+"_body.bin")
	_, err = os.ReadFile(bodyFile)
	if err != nil {
		t.Fatalf("expected body file at %s: %v", bodyFile, err)
	}
}

func TestBodyExtractionEmptyBody(t *testing.T) {
	dir := t.TempDir()
	req := dump.Request{
		Timestamp: time.Now(),
		Headers:   http.Header{},
		Method:    "GET",
		URL:       "/health",
		Host:      "example.com",
		Scheme:    "http",
	}

	filename, err := dump.Save(dir, req)
	if err != nil {
		t.Fatal(err)
	}

	err = runInspect(filepath.Join(dir, filename), "auto", false)
	if err != nil {
		t.Fatal(err)
	}
}
