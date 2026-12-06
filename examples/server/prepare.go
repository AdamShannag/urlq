package main

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/AdamShannag/urlq"
)

type postsResponse struct {
	Adapter   string           `json:"adapter"`
	Rows      []map[string]any `json:"rows"`
	Total     int64            `json:"total"`
	Page      statement        `json:"page"`
	Count     statement        `json:"count"`
	Filter    any              `json:"filter"`
	Canonical string           `json:"canonical"`
	Millis    float64          `json:"ms"`
}

type errorBody struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
	Pos     int    `json:"pos"`
	Field   string `json:"field,omitempty"`
}

// apiError is a rejected request: the HTTP status and the body the UIs read.
type apiError struct {
	Status int
	Body   errorBody
}

func (e *apiError) Error() string { return e.Body.Message }

// prepared is everything about a posts request except running it: the
// response without rows and total, and the name of each selected column.
type prepared struct {
	resp    postsResponse
	columns []string
}

// prepare parses a query string and renders its page and count statements.
// The HTTP server runs them on PostgreSQL; the browser build runs them on
// PGlite.
func prepare(ctx context.Context, adapter, rawQuery string) (*prepared, error) {
	render, ok := renderers[adapter]
	if !ok {
		return nil, &apiError{http.StatusNotFound, errorBody{Kind: "adapter", Message: "use goqu, bob or jet"}}
	}

	q, err := schema.Parse(rawQuery)
	if e, ok := errors.AsType[*urlq.Error](err); ok {
		return nil, &apiError{http.StatusBadRequest, errorBody{Kind: e.Kind.Error(), Message: e.Msg, Pos: e.Pos, Field: e.Field}}
	}
	p := &prepared{resp: postsResponse{
		Adapter:   adapter,
		Rows:      []map[string]any{},
		Filter:    nodeJSON(q.Filter),
		Canonical: schema.Encode(q),
	}}
	if len(q.Select) == 0 {
		q.Select = defaultSelect
	}
	if p.resp.Page, p.resp.Count, err = render(ctx, q); err != nil {
		return nil, err
	}
	for _, s := range []*statement{&p.resp.Page, &p.resp.Count} {
		if s.Args == nil {
			s.Args = []any{}
		}
	}

	p.columns = make([]string, len(q.Select))
	for i, c := range q.Select {
		p.columns[i] = c.Field
		if p.columns[i] == "" {
			p.columns[i] = strings.TrimPrefix(c.Column, "p.")
		}
	}
	return p, nil
}

func nodeJSON(n urlq.Node) any {
	switch n := n.(type) {
	case *urlq.Cond:
		return map[string]any{"field": n.Name(), "op": n.Op.String(), "values": n.Values}
	case *urlq.Group:
		nodes := make([]any, len(n.Nodes))
		for i, c := range n.Nodes {
			nodes[i] = nodeJSON(c)
		}
		return map[string]any{"or": n.Or, "nodes": nodes}
	}
	return nil
}
