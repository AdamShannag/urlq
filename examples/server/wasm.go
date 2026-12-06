//go:build js && wasm

// The browser build of the API, for the static playground: the same schema
// and renderers, with the SQL run by PGlite in the page instead of PostgreSQL.
//
//	GOOS=js GOARCH=wasm go build -o urlq.wasm .
//
// It sets globalThis.urlq to an object with two functions that return JSON:
//
//	schema() is GET /api/schema.
//	prepare(adapter, rawQuery) is GET /api/{adapter}/posts without running
//	the statements: {"ok": {...response, "columns": [...]}} or
//	{"error": {...}, "status": 400}.
//	finish(adapter, rawQuery, rowsJSON) trims and orders the rows prepare's
//	statement returned and adds the cursors: {"rows", "next", "prev"}.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"syscall/js"
)

func main() {
	js.Global().Set("urlq", js.ValueOf(map[string]any{
		"schema":  js.FuncOf(jsSchema),
		"prepare": js.FuncOf(jsPrepare),
		"finish":  js.FuncOf(jsFinish),
	}))
	select {}
}

func jsSchema(js.Value, []js.Value) any {
	return marshal(schema)
}

func jsPrepare(_ js.Value, args []js.Value) any {
	if len(args) != 2 {
		return marshal(map[string]any{"status": http.StatusBadRequest, "error": errorBody{Kind: "internal", Message: "prepare(adapter, rawQuery)"}})
	}
	p, err := prepare(context.Background(), args[0].String(), args[1].String())
	if e, ok := errors.AsType[*apiError](err); ok {
		return marshal(map[string]any{"status": e.Status, "error": e.Body})
	}
	if err != nil {
		return marshal(map[string]any{"status": http.StatusInternalServerError, "error": errorBody{Kind: "internal", Message: err.Error()}})
	}
	return marshal(map[string]any{"ok": struct {
		postsResponse
		Columns []string `json:"columns"`
	}{p.resp, p.columns}})
}

func jsFinish(_ js.Value, args []js.Value) any {
	if len(args) != 3 {
		return marshal(map[string]any{})
	}
	p, err := prepare(context.Background(), args[0].String(), args[1].String())
	if err != nil || json.Unmarshal([]byte(args[2].String()), &p.resp.Rows) != nil {
		return marshal(map[string]any{})
	}
	p.finish()
	return marshal(map[string]any{"rows": p.resp.Rows, "next": p.resp.Next, "prev": p.resp.Prev})
}

func marshal(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"status":500,"error":{"kind":"internal","message":"encode response"}}`
	}
	return string(b)
}
