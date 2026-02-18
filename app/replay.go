package app

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nikooo777/snago/dump"

	"github.com/charmbracelet/log"
)

const replayTimeout = 30 * time.Second

var hopByHopHeaders = []string{
	"Content-Length",
	"Transfer-Encoding",
	"Connection",
}

func runReplay(path string, target string, verbose bool) error {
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

	if verbose {
		printResponse(resp, body)
	}

	return nil
}

func printResponse(resp *http.Response, body []byte) {
	log.Print("")
	log.Print(methodStyle.Render(fmt.Sprintf("%d %s", resp.StatusCode, resp.Status[4:])))
	log.Print("")

	keys := make([]string, 0, len(resp.Header))
	for k := range resp.Header {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		for _, v := range resp.Header[k] {
			log.Print(headerKeyStyle.Render(k+":") + " " + v)
		}
	}

	if len(body) > 0 {
		log.Print("")
		if utf8.Valid(body) {
			log.Print(bodyStyle.Render(string(body)))
		} else {
			log.Print(bodyStyle.Render(fmt.Sprintf("[binary data, %d bytes]", len(body))))
		}
	}

	log.Print("")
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
