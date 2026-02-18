package dump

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

type Request struct {
	Timestamp time.Time
	Headers   http.Header
	Method    string
	URL       string
	Host      string
	Scheme    string
	Body      []byte
}

func Save(dir string, req Request) (string, error) {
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

func Load(path string) (Request, error) {
	f, err := os.Open(path)
	if err != nil {
		return Request{}, fmt.Errorf("opening file: %w", err)
	}
	defer func() { _ = f.Close() }()

	var req Request
	err = gob.NewDecoder(f).Decode(&req)
	if err != nil {
		return Request{}, fmt.Errorf("decoding request: %w", err)
	}

	return req, nil
}
