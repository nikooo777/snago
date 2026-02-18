package app

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/nikooo777/snago/dump"
)

func TestBuildReplayURL_NoTarget(t *testing.T) {
	tests := []struct {
		name   string
		dumped dump.Request
		want   string
	}{
		{
			name: "with scheme",
			dumped: dump.Request{
				Scheme: "https",
				Host:   "example.com",
				URL:    "/api/test",
			},
			want: "https://example.com/api/test",
		},
		{
			name: "empty scheme defaults to http",
			dumped: dump.Request{
				Scheme: "",
				Host:   "localhost:8080",
				URL:    "/path",
			},
			want: "http://localhost:8080/path",
		},
		{
			name: "with query string",
			dumped: dump.Request{
				Scheme: "http",
				Host:   "example.com",
				URL:    "/search?q=hello&page=2",
			},
			want: "http://example.com/search?q=hello&page=2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildReplayURL(tt.dumped, "")
			if err != nil {
				t.Fatalf("buildReplayURL: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildReplayURL_WithTarget(t *testing.T) {
	tests := []struct {
		name   string
		dumped dump.Request
		target string
		want   string
	}{
		{
			name: "target with scheme",
			dumped: dump.Request{
				URL: "/api/test",
			},
			target: "http://localhost:9090",
			want:   "http://localhost:9090/api/test",
		},
		{
			name: "target without scheme",
			dumped: dump.Request{
				URL: "/api/test",
			},
			target: "localhost:9090",
			want:   "http://localhost:9090/api/test",
		},
		{
			name: "query string preserved with target",
			dumped: dump.Request{
				URL: "/search?q=hello&page=2",
			},
			target: "http://newhost:3000",
			want:   "http://newhost:3000/search?q=hello&page=2",
		},
		{
			name: "target with trailing slash",
			dumped: dump.Request{
				URL: "/api/test",
			},
			target: "http://localhost:9090/",
			want:   "http://localhost:9090/api/test",
		},
		{
			name: "root path with query",
			dumped: dump.Request{
				URL: "/?token=abc",
			},
			target: "https://other.com",
			want:   "https://other.com/?token=abc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildReplayURL(tt.dumped, tt.target)
			if err != nil {
				t.Fatalf("buildReplayURL: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReplayHostNoTarget(t *testing.T) {
	var receivedHost string
	server := httptest.NewServer(http.HandlerFunc(captureHost(&receivedHost)))
	defer server.Close()

	dir := t.TempDir()
	dumped := dump.Request{
		Method:    "GET",
		URL:       "/test",
		Host:      "original.example.com",
		Scheme:    "http",
		Headers:   http.Header{},
		Timestamp: time.Now(),
	}

	filename, err := dump.Save(dir, dumped)
	if err != nil {
		t.Fatalf("saveDump: %v", err)
	}

	dumped, err = dump.Load(filepath.Join(dir, filename))
	if err != nil {
		t.Fatalf("loadDump: %v", err)
	}

	req, err := http.NewRequest(dumped.Method, server.URL+dumped.URL, bytes.NewReader(dumped.Body))
	if err != nil {
		t.Fatalf("creating request: %v", err)
	}
	req.Host = dumped.Host

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("sending request: %v", err)
	}
	defer resp.Body.Close()

	if receivedHost != "original.example.com" {
		t.Errorf("host: got %q, want %q", receivedHost, "original.example.com")
	}
}

func TestReplayHostWithTarget(t *testing.T) {
	var receivedHost string
	server := httptest.NewServer(http.HandlerFunc(captureHost(&receivedHost)))
	defer server.Close()

	dir := t.TempDir()
	dumped := dump.Request{
		Method:    "POST",
		URL:       "/webhook",
		Host:      "original.example.com",
		Scheme:    "http",
		Headers:   http.Header{"X-Custom": {"val"}},
		Body:      []byte(`{"data":true}`),
		Timestamp: time.Now(),
	}

	filename, err := dump.Save(dir, dumped)
	if err != nil {
		t.Fatalf("saveDump: %v", err)
	}

	runReplayWith(t, filepath.Join(dir, filename), server.URL)

	if receivedHost == "original.example.com" {
		t.Error("host should not be the original when -target is set")
	}
}

func TestReplayPreservesMethodAndBody(t *testing.T) {
	var receivedMethod string
	var receivedBody []byte
	server := httptest.NewServer(http.HandlerFunc(captureMethodAndBody(&receivedMethod, &receivedBody)))
	defer server.Close()

	dir := t.TempDir()
	dumped := dump.Request{
		Method:    "PUT",
		URL:       "/items/42",
		Host:      "localhost",
		Scheme:    "http",
		Headers:   http.Header{"Content-Type": {"application/json"}},
		Body:      []byte(`{"updated":true}`),
		Timestamp: time.Now(),
	}

	filename, err := dump.Save(dir, dumped)
	if err != nil {
		t.Fatalf("saveDump: %v", err)
	}

	runReplayWith(t, filepath.Join(dir, filename), server.URL)

	if receivedMethod != "PUT" {
		t.Errorf("method: got %q, want %q", receivedMethod, "PUT")
	}
	if !bytes.Equal(receivedBody, dumped.Body) {
		t.Errorf("body: got %q, want %q", receivedBody, dumped.Body)
	}
}

func TestReplayStripsHopByHopHeaders(t *testing.T) {
	var receivedHeaders http.Header
	server := httptest.NewServer(http.HandlerFunc(captureHeaders(&receivedHeaders)))
	defer server.Close()

	dir := t.TempDir()
	dumped := dump.Request{
		Method: "GET",
		URL:    "/test",
		Host:   "localhost",
		Scheme: "http",
		Headers: http.Header{
			"Content-Length":    {"100"},
			"Transfer-Encoding": {"chunked"},
			"Connection":        {"keep-alive"},
			"X-Custom":          {"preserved"},
		},
		Timestamp: time.Now(),
	}

	filename, err := dump.Save(dir, dumped)
	if err != nil {
		t.Fatalf("saveDump: %v", err)
	}

	runReplayWith(t, filepath.Join(dir, filename), server.URL)

	if receivedHeaders.Get("X-Custom") != "preserved" {
		t.Errorf("X-Custom should be preserved, got %q", receivedHeaders.Get("X-Custom"))
	}
	if receivedHeaders.Get("Connection") != "" {
		t.Errorf("Connection should be stripped, got %q", receivedHeaders.Get("Connection"))
	}
}

func TestReplayClientHasTimeout(t *testing.T) {
	if replayTimeout <= 0 {
		t.Error("replayTimeout should be positive")
	}
	if replayTimeout != 30*time.Second {
		t.Errorf("replayTimeout: got %v, want %v", replayTimeout, 30*time.Second)
	}
}

func captureHost(dst *string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		*dst = r.Host
		w.WriteHeader(http.StatusOK)
	}
}

func captureMethodAndBody(method *string, body *[]byte) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		*method = r.Method
		b, _ := io.ReadAll(r.Body)
		*body = b
		w.WriteHeader(http.StatusOK)
	}
}

func captureHeaders(dst *http.Header) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		*dst = r.Header
		w.WriteHeader(http.StatusOK)
	}
}

func runReplayWith(t *testing.T, gobPath string, target string) {
	t.Helper()

	dumped, err := dump.Load(gobPath)
	if err != nil {
		t.Fatalf("loadDump: %v", err)
	}

	destURL, err := buildReplayURL(dumped, target)
	if err != nil {
		t.Fatalf("buildReplayURL: %v", err)
	}

	req, err := http.NewRequest(dumped.Method, destURL, bytes.NewReader(dumped.Body))
	if err != nil {
		t.Fatalf("creating request: %v", err)
	}

	for key, values := range dumped.Headers {
		for _, v := range values {
			req.Header.Add(key, v)
		}
	}

	if target == "" {
		req.Host = dumped.Host
	}

	for _, h := range hopByHopHeaders {
		req.Header.Del(h)
	}

	client := &http.Client{Timeout: replayTimeout}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("sending request: %v", err)
	}
	defer resp.Body.Close()
}
