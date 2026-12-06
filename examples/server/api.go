//go:build !(js && wasm)

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

type api struct {
	db *sql.DB
}

func (a *api) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /api/schema", a.schema)
	mux.HandleFunc("GET /api/{adapter}/posts", a.posts)
}

func (a *api) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.db.PingContext(ctx); err != nil {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (a *api) schema(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, schema)
}

func (a *api) posts(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	p, err := prepare(ctx, r.PathValue("adapter"), r.URL.RawQuery)
	if e, ok := errors.AsType[*apiError](err); ok {
		writeJSON(w, e.Status, map[string]errorBody{"error": e.Body})
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}

	resp := p.resp
	start := time.Now()
	var (
		wg       sync.WaitGroup
		countErr error
	)
	wg.Go(func() { countErr = a.db.QueryRowContext(ctx, resp.Count.SQL, resp.Count.Args...).Scan(&resp.Total) })
	resp.Rows, err = a.rows(ctx, resp.Page, p.columns)
	wg.Wait()
	if err = errors.Join(err, countErr); err != nil {
		a.fail(w, err)
		return
	}
	resp.Millis = float64(time.Since(start).Microseconds()) / 1000
	p.resp = resp
	p.finish()
	writeJSON(w, http.StatusOK, p.resp)
}

func (a *api) rows(ctx context.Context, s statement, names []string) ([]map[string]any, error) {
	rows, err := a.db.QueryContext(ctx, s.SQL, s.Args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]map[string]any, 0)
	vals := make([]any, len(names))
	ptrs := make([]any, len(names))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(names))
		for i, n := range names {
			row[n] = vals[i]
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (a *api) fail(w http.ResponseWriter, err error) {
	slog.Error("posts", "err", err)
	writeJSON(w, http.StatusInternalServerError, map[string]errorBody{"error": {Kind: "internal", Message: err.Error()}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "err", err)
	}
}
