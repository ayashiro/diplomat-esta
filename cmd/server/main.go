// Command server runs the overseas Japanese census web app.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"overseas-japanese-census/internal/census"
	"overseas-japanese-census/internal/server"
)

func main() {
	defaultAddr, err := server.DefaultAddr(os.Getenv("PORT"))
	if err != nil {
		slog.Error("read configuration", "error", err)
		os.Exit(1)
	}
	addr := flag.String("addr", defaultAddr, "address to listen on")
	dataPath := flag.String("data", "downloads/japanese-foreign-country.xlsx", "survey workbook")
	webDir := flag.String("web", "web/dist", "directory of the built UI")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *addr, *dataPath, *webDir); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, addr, dataPath, webDir string) error {
	if _, err := os.Stat(webDir); err != nil {
		return fmt.Errorf("find built UI (run npm run build in web): %w", err)
	}
	data, err := census.Load(dataPath)
	if err != nil {
		return fmt.Errorf("load census: %w", err)
	}
	handler, err := server.NewHandler(data, webDir)
	if err != nil {
		return fmt.Errorf("create handler: %w", err)
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	slog.Info("listening", "url", "http://"+listener.Addr().String())
	return server.Serve(ctx, listener, handler)
}
