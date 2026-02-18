package app

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/nikooo777/snago/dump"

	"github.com/charmbracelet/log"
)

const replayTimeout = 30 * time.Second

var hopByHopHeaders = []string{
	"Content-Length",
	"Transfer-Encoding",
	"Connection",
}

func runReplay(path string, target string) error {
	dumped, err := dump.Load(path)
	if err != nil {
		return fmt.Errorf("loading dump %s: %w", path, err)
	}

	destURL, err := buildReplayURL(dumped, target)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(dumped.Method, destURL, bytes.NewReader(dumped.Body))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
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

	log.Info("replaying request",
		"method", req.Method,
		"url", destURL,
		"body_bytes", len(dumped.Body),
	)

	client := &http.Client{Timeout: replayTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("sending request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	log.Info("response received",
		"status", resp.StatusCode,
		"body_bytes", len(body),
	)

	return nil
}

func buildReplayURL(dumped dump.Request, target string) (string, error) {
	if target != "" {
		if !strings.Contains(target, "://") {
			target = "http://" + target
		}

		parsed, err := url.Parse(target)
		if err != nil {
			return "", fmt.Errorf("parsing target URL: %w", err)
		}

		reqURI, err := url.ParseRequestURI(dumped.URL)
		if err != nil {
			return "", fmt.Errorf("parsing captured URL: %w", err)
		}

		parsed.Path = reqURI.Path
		parsed.RawQuery = reqURI.RawQuery
		return parsed.String(), nil
	}

	scheme := dumped.Scheme
	if scheme == "" {
		scheme = "http"
	}

	return fmt.Sprintf("%s://%s%s", scheme, dumped.Host, dumped.URL), nil
}
