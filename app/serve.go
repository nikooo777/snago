package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/nikooo777/snago/dump"

	"github.com/charmbracelet/log"
)

type dumpHandler struct {
	dir     string
	verbose bool
	noBody  bool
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

	req := dump.Request{
		Method:    r.Method,
		URL:       r.URL.RequestURI(),
		Host:      r.Host,
		Scheme:    scheme,
		Headers:   r.Header,
		Body:      body,
		Timestamp: time.Now(),
	}

	filename, err := dump.Save(h.dir, req)
	if err != nil {
		log.Error("saving dump", "error", err)
		http.Error(w, "failed to save request", http.StatusInternalServerError)
		return
	}

	logCapture(req, filename)

	if h.verbose {
		printRequest(req, h.noBody)
	}

	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintln(w, "ok")
}

func runServe(addr string, dir string, verbose bool, noBody bool) error {
	err := os.MkdirAll(dir, 0o755)
	if err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	server := &http.Server{
		Addr:    addr,
		Handler: &dumpHandler{dir: dir, verbose: verbose, noBody: noBody},
	}

	go shutdownOnCancel(ctx, server)

	log.Info("snago listening", "addr", addr, "dir", dir)

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

func logCapture(req dump.Request, filename string) {
	log.Print(
		methodStyle.Render(req.Method) + " " +
			urlStyle.Render(req.URL) + " " +
			headerKeyStyle.Render(strconv.Itoa(len(req.Headers))+" headers") + " " +
			bodyStyle.Render(strconv.Itoa(len(req.Body))+"b") + " → " +
			fileStyle.Render(filename),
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
