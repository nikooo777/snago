package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nikooo777/snago/dump"

	"github.com/charmbracelet/log"
	"github.com/gabriel-vasile/mimetype"
)

func runInspect(path string, bodyPath string, hideBody bool) error {
	dumped, err := dump.Load(path)
	if err != nil {
		return fmt.Errorf("loading dump %s: %w", path, err)
	}

	printRequest(dumped, hideBody)

	if bodyPath != "" {
		if len(dumped.Body) == 0 {
			log.Warn("request has no body, nothing to save")
			return nil
		}
		if bodyPath == "auto" {
			bodyPath = inferBodyFilename(path, dumped)
		}
		err = os.WriteFile(bodyPath, dumped.Body, 0o644)
		if err != nil {
			return fmt.Errorf("writing body to %s: %w", bodyPath, err)
		}
		log.Info("body saved", "path", bodyPath, "bytes", len(dumped.Body))
	}

	return nil
}

func inferBodyFilename(gobPath string, req dump.Request) string {
	dir := filepath.Dir(gobPath)
	base := strings.TrimSuffix(filepath.Base(gobPath), ".gob")
	ext := guessExtension(req)
	return filepath.Join(dir, base+"_body"+ext)
}

func guessExtension(req dump.Request) string {
	ext := mimetype.Detect(req.Body).Extension()
	if ext == "" {
		return ".bin"
	}
	return ext
}

func printRequest(req dump.Request, hideBody bool) {
	scheme := req.Scheme
	if scheme == "" {
		scheme = "http"
	}

	fullURL := fmt.Sprintf("%s://%s%s", scheme, req.Host, req.URL)
	log.Print(methodStyle.Render(req.Method) + " " + urlStyle.Render(fullURL))
	log.Print(timestampStyle.Render("Captured: " + req.Timestamp.Format(time.DateTime)))
	log.Print("")

	keys := make([]string, 0, len(req.Headers))
	for k := range req.Headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		for _, v := range req.Headers[k] {
			log.Print(headerKeyStyle.Render(k+":") + " " + v)
		}
	}

	if !hideBody && len(req.Body) > 0 {
		log.Print("")
		if utf8.Valid(req.Body) {
			log.Print(bodyStyle.Render(string(req.Body)))
		} else {
			log.Print(bodyStyle.Render(fmt.Sprintf("[binary data, %d bytes]", len(req.Body))))
		}
	}

	log.Print("")
}
