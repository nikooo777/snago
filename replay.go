package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/log"
)

const replayTimeout = 30 * time.Second

var hopByHopHeaders = []string{
	"Content-Length",
	"Transfer-Encoding",
	"Connection",
}

func runReplay(args []string) {
	fs := flag.NewFlagSet("replay", flag.ExitOnError)
	target := fs.String("target", "", "override destination URL (scheme://host)")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: snago replay [flags] <file.gob>")
		os.Exit(1)
	}

	path := fs.Arg(0)
	dumped, err := loadDump(path)
	if err != nil {
		log.Error("loading dump", "error", err, "file", path)
		os.Exit(1)
	}

	destURL := buildReplayURL(dumped, *target)

	req, err := http.NewRequest(dumped.Method, destURL, bytes.NewReader(dumped.Body))
	if err != nil {
		log.Error("creating request", "error", err)
		os.Exit(1)
	}

	for key, values := range dumped.Headers {
		for _, v := range values {
			req.Header.Add(key, v)
		}
	}

	if *target == "" {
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
		log.Error("sending request", "error", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	log.Info("response received",
		"status", resp.StatusCode,
		"body_bytes", len(body),
	)
}

func buildReplayURL(dumped DumpedRequest, target string) string {
	if target != "" {
		if !strings.Contains(target, "://") {
			target = "http://" + target
		}

		parsed, err := url.Parse(target)
		if err != nil {
			log.Error("parsing target URL", "error", err)
			os.Exit(1)
		}

		reqURI, err := url.ParseRequestURI(dumped.URL)
		if err != nil {
			log.Error("parsing captured URL", "error", err)
			os.Exit(1)
		}

		parsed.Path = reqURI.Path
		parsed.RawQuery = reqURI.RawQuery
		return parsed.String()
	}

	scheme := dumped.Scheme
	if scheme == "" {
		scheme = "http"
	}

	return fmt.Sprintf("%s://%s%s", scheme, dumped.Host, dumped.URL)
}
