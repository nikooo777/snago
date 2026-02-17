package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type DumpedRequest struct {
	Method    string
	URL       string
	Host      string
	Scheme    string
	Headers   http.Header
	Body      []byte
	Timestamp time.Time
}

func saveDump(dir string, req DumpedRequest) (string, error) {
	var buf bytes.Buffer

	err := gob.NewEncoder(&buf).Encode(req)
	if err != nil {
		return "", fmt.Errorf("encoding request: %w", err)
	}

	hash := sha256.Sum256(buf.Bytes())
	filename := fmt.Sprintf("%d_%x.gob", req.Timestamp.UnixNano(), hash[:4])
	path := filepath.Join(dir, filename)

	err = os.WriteFile(path, buf.Bytes(), 0o644)
	if err != nil {
		return "", fmt.Errorf("writing file: %w", err)
	}

	return filename, nil
}

func loadDump(path string) (DumpedRequest, error) {
	f, err := os.Open(path)
	if err != nil {
		return DumpedRequest{}, fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	var req DumpedRequest
	err = gob.NewDecoder(f).Decode(&req)
	if err != nil {
		return DumpedRequest{}, fmt.Errorf("decoding request: %w", err)
	}

	return req, nil
}