package main

import (
	"context"
	"errors"
	"math"
	"net/http"
	"slices"
	"strconv"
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
	Next      string           `json:"next,omitempty"`
	Prev      string           `json:"prev,omitempty"`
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
	q       *urlq.Query
	columns []string
	sortBy  []string
	limit   int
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
	p.q = q
	p.sortBy = selectSortColumns(q)
	p.limit = q.Limit
	if q.Limit > 0 {
		q.Limit++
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
		p.columns[i] = columnName(c)
	}
	return p, nil
}

// selectSortColumns adds the sort columns the request didn't select, as
// hidden _sort columns, and returns the row key of each sort term.
func selectSortColumns(q *urlq.Query) []string {
	keys := make([]string, len(q.Sort))
	for i, s := range q.Sort {
		j := slices.IndexFunc(q.Select, func(r urlq.Ref) bool { return r.Column == s.Column && r.Expr == s.Expr })
		if j < 0 {
			q.Select = append(slices.Clip(q.Select), urlq.Ref{Field: hiddenPrefix + strconv.Itoa(i), Column: s.Column, Expr: s.Expr})
			j = len(q.Select) - 1
		}
		keys[i] = columnName(q.Select[j])
	}
	return keys
}

const hiddenPrefix = "_sort"

func columnName(r urlq.Ref) string {
	if r.Field != "" {
		return r.Field
	}
	return strings.TrimPrefix(r.Column, "p.")
}

// finish trims the extra row fetched to learn whether there is another
// page, puts a backward page back in order, sets the cursors and drops the
// hidden sort columns.
func (p *prepared) finish() {
	rows := p.resp.Rows
	more := p.limit > 0 && len(rows) > p.limit
	if more {
		rows = rows[:p.limit]
	}
	if p.q.Before {
		slices.Reverse(rows)
	}
	if len(rows) > 0 {
		first, last := rows[0], rows[len(rows)-1]
		hasNext, hasPrev := more, p.q.After != nil || p.q.Offset > 0
		if p.q.Before {
			hasNext, hasPrev = true, more
		}
		if hasNext {
			p.resp.Next = p.cursor(last, false)
		}
		if hasPrev {
			p.resp.Prev = p.cursor(first, true)
		}
	}
	for _, row := range rows {
		for k := range row {
			if strings.HasPrefix(k, hiddenPrefix) {
				delete(row, k)
			}
		}
	}
	p.resp.Rows = rows
}

func (p *prepared) cursor(row map[string]any, before bool) string {
	values := make([]any, len(p.sortBy))
	for i, k := range p.sortBy {
		v := row[k]
		if f, ok := v.(float64); ok && f == math.Trunc(f) {
			v = int64(f)
		}
		if v == nil {
			return ""
		}
		values[i] = v
	}
	if before {
		return p.q.CursorBefore(values...)
	}
	return p.q.Cursor(values...)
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
