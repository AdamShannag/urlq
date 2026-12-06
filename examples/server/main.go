//go:build !(js && wasm)

// Command server is the urlq demo API: posts in PostgreSQL, filtered by
// query strings through goqu, bob or jet.
//
//	DATABASE_URL=postgres://urlq:urlq@localhost:55432/urlq go run .
//	curl 'localhost:8080/api/goqu/posts?title[icontains]=go&sort=-views&limit=5'
//
// "server healthcheck" asks a running server for /healthz and exits non-zero
// if it isn't healthy, for container health checks in images with no shell.
package main

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		if err := healthcheck(); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sql.Open("pgx", cmp.Or(os.Getenv("DATABASE_URL"), "postgres://urlq:urlq@localhost:55432/urlq"))
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if err := db.PingContext(ctx); err != nil {
		return err
	}

	mux := http.NewServeMux()
	(&api{db: db}).routes(mux)
	if dir := os.Getenv("STATIC_DIR"); dir != "" {
		mux.Handle("GET /", http.FileServer(http.Dir(dir)))
	}

	srv := &http.Server{
		Addr:              cmp.Or(os.Getenv("ADDR"), ":8080"),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()

	slog.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func healthcheck() error {
	_, p, err := net.SplitHostPort(cmp.Or(os.Getenv("ADDR"), ":8080"))
	if err != nil {
		return err
	}
	port, err := strconv.ParseUint(p, 10, 16)
	if err != nil {
		return fmt.Errorf("ADDR port %q: %w", p, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	url := fmt.Sprintf("http://127.0.0.1:%d/healthz", port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody) //nolint:gosec // loopback, numeric port
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req) //nolint:gosec // loopback, numeric port
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz: %s", res.Status)
	}
	return nil
}
