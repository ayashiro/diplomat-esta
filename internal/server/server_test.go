package server

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"overseas-japanese-census/internal/census"
)

func TestDefaultAddr(t *testing.T) {
	tests := []struct {
		port, want string
		wantErr    bool
	}{
		{port: "", want: "127.0.0.1:8080"},
		{port: "1", want: ":1"},
		{port: "65535", want: ":65535"},
		{port: "0", wantErr: true},
		{port: "65536", wantErr: true},
		{port: "http", wantErr: true},
	}
	for _, tt := range tests {
		t.Run("port="+tt.port, func(t *testing.T) {
			got, err := DefaultAddr(tt.port)
			if (err != nil) != tt.wantErr {
				t.Fatalf("DefaultAddr() error = %v, wantErr %t", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("DefaultAddr() = %q, want %q", got, tt.want)
			}
		})
	}
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<p>ui</p>"), 0o600); err != nil {
		t.Fatal(err)
	}
	handler, err := NewHandler(&census.Census{World: census.Area{Name: "World", Total: 7}}, dir)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func TestHandler(t *testing.T) {
	tests := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/api/census", http.StatusOK},
		{http.MethodGet, "/", http.StatusOK},
		{http.MethodGet, "/missing", http.StatusNotFound},
		{http.MethodPost, "/api/census", http.StatusMethodNotAllowed},
	}
	handler := newTestHandler(t)
	for _, tt := range tests {
		t.Run(tt.method+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
			if rec.Header().Get("Content-Security-Policy") == "" {
				t.Error("missing security headers")
			}
		})
	}
}

func TestCensusBody(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestHandler(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/census", nil))
	var got census.Census
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.World.Total != 7 {
		t.Errorf("total = %d, want 7", got.World.Total)
	}
}

type brokenWriter struct{ *httptest.ResponseRecorder }

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("connection lost") }

func TestCensusWriteFailureDoesNotPanic(t *testing.T) {
	newTestHandler(t).ServeHTTP(brokenWriter{httptest.NewRecorder()}, httptest.NewRequest(http.MethodGet, "/api/census", nil))
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return listener
}

func TestServeStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	listener := listen(t)
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, listener, newTestHandler(t)) }()

	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get("http://" + listener.Addr().String() + "/api/census")
	if err != nil {
		t.Fatal(err)
	}
	if err := res.Body.Close(); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := <-done; err != nil {
		t.Errorf("Serve() = %v, want nil", err)
	}
}

func TestServeReportsListenerFailure(t *testing.T) {
	listener := listen(t)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Serve(t.Context(), listener, http.NotFoundHandler()); !errors.Is(err, net.ErrClosed) {
		t.Errorf("Serve() = %v, want net.ErrClosed", err)
	}
}
