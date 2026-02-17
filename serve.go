package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/charmbracelet/log"
)

type dumpHandler struct {
	dir     string
	verbose bool
}

func (h *dumpHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Error("reading body", "error", err)
		http.Error(w, "failed to read body", http.StatusInternalServerError)
		return
	}

	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "http"
	}

	req := DumpedRequest{
		Method:    r.Method,
		URL:       r.URL.RequestURI(),
		Host:      r.Host,
		Scheme:    scheme,
		Headers:   r.Header,
		Body:      body,
		Timestamp: time.Now(),
	}

	filename, err := saveDump(h.dir, req)
	if err != nil {
		log.Error("saving dump", "error", err)
		http.Error(w, "failed to save request", http.StatusInternalServerError)
		return
	}

	logCapture(req, filename)

	if h.verbose {
		printRequest(req)
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "listen address")
	dir := fs.String("dir", "./dumps", "output directory for captured requests")
	verbose := fs.Bool("verbose", false, "print full request details for each capture")
	fs.Parse(args)

	err := os.MkdirAll(*dir, 0o755)
	if err != nil {
		log.Error("creating output directory", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	server := &http.Server{
		Addr:    *addr,
		Handler: &dumpHandler{dir: *dir, verbose: *verbose},
	}

	go shutdownOnCancel(ctx, server)

	log.Info("snago listening", "addr", *addr, "dir", *dir)

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("server error", "error", err)
		os.Exit(1)
	}
}

func logCapture(req DumpedRequest, filename string) {
	log.Info("request captured",
		"method", methodStyle.Render(req.Method),
		"path", urlStyle.Render(req.URL),
		"headers", len(req.Headers),
		"body", valueStyle.Render(strconv.Itoa(len(req.Body))+"b"),
		"file", fileStyle.Render(filename),
	)
}

func shutdownOnCancel(ctx context.Context, server *http.Server) {
	<-ctx.Done()
	log.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := server.Shutdown(shutdownCtx)
	if err != nil {
		log.Error("shutdown error", "error", err)
	}
}
