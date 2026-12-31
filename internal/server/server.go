// Package server serves the census API and the web UI.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"overseas-japanese-census/internal/census"
)

const (
	readHeaderTimeout = 5 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 2 * time.Minute
	shutdownTimeout   = 5 * time.Second
)

const localAddr = "127.0.0.1:8080"

// DefaultAddr returns the address to listen on for the value of the PORT environment variable.
// Cloud Run sets PORT and needs the server on all interfaces. Without it, only this machine can connect.
func DefaultAddr(port string) (string, error) {
	if port == "" {
		return localAddr, nil
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return "", fmt.Errorf("parse PORT: %w", err)
	}
	if number == 0 {
		return "", errors.New("parse PORT: must be between 1 and 65535")
	}
	return net.JoinHostPort("", port), nil
}

// NewHandler returns the handler for the API and the built UI in webDir.
func NewHandler(data *census.Census, webDir string) (http.Handler, error) {
	body, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("encode census: %w", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/census", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if _, err := w.Write(body); err != nil {
			slog.WarnContext(r.Context(), "write census response", "error", err)
		}
	})
	mux.Handle("GET /", http.FileServer(http.Dir(webDir)))
	return withSecurityHeaders(mux), nil
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

// Serve handles requests on listener until ctx is cancelled.
func Serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(listener) }()

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	shutdownErr := srv.Shutdown(shutdownCtx)
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return errors.Join(shutdownErr, fmt.Errorf("serve: %w", err))
	}
	return shutdownErr
}
