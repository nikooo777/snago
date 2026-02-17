package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/charmbracelet/log"
)

func runInspect(args []string) {
	fs := flag.NewFlagSet("inspect", flag.ExitOnError)
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: snago inspect <file.gob>")
		os.Exit(1)
	}

	path := fs.Arg(0)
	dumped, err := loadDump(path)
	if err != nil {
		log.Error("loading dump", "error", err, "file", path)
		os.Exit(1)
	}

	printRequest(dumped)
}

func printRequest(req DumpedRequest) {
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
