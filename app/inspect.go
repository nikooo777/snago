package app

import (
	"fmt"
	"sort"
	"time"

	"github.com/nikooo777/snago/dump"

	"github.com/charmbracelet/log"
)

func runInspect(path string) error {
	dumped, err := dump.Load(path)
	if err != nil {
		return fmt.Errorf("loading dump %s: %w", path, err)
	}

	printRequest(dumped)
	return nil
}

func printRequest(req dump.Request) {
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

	if len(req.Body) > 0 {
		log.Print("")
		log.Print(bodyStyle.Render(string(req.Body)))
	}

	log.Print("")
}
