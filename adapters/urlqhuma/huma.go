// Package urlqhuma parses urlq queries in Huma handlers and documents them in
// the OpenAPI spec.
//
// Embed a [Filter] in the input struct, naming the schema through a type:
//
//	type userSchema struct{}
//
//	func (userSchema) Schema() *urlq.Schema { return users }
//
//	type ListUsersInput struct {
//		urlqhuma.Filter[userSchema]
//	}
//
//	huma.Register(api, huma.Operation{
//		Method:     http.MethodGet,
//		Path:       "/users",
//		Parameters: urlqhuma.Params(users),
//	}, func(ctx context.Context, in *ListUsersInput) (*UsersOutput, error) {
//		// in.Query is parsed and validated
//	})
//
// Huma rejects a bad query with a 422 before the handler runs, and the error
// says where the problem is.
package urlqhuma

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/AdamShannag/urlq"
)

// Source names the schema a [Filter] parses with. Implement it on an empty
// struct type, so the schema is part of the input struct's type.
type Source interface {
	Schema() *urlq.Schema
}

// Filter parses the request's query string before the handler runs.
//
// Huma also reads query parameters declared with `query` tags on the same
// input struct. The schema rejects keys it doesn't know, so declare those
// keys as fields or build the schema with [urlq.IgnoreUnknown].
type Filter[S Source] struct {
	Query *urlq.Query
}

// Resolve implements huma.Resolver.
func (f *Filter[S]) Resolve(ctx huma.Context) []error {
	var src S
	q, errs := Parse(ctx, src.Schema())
	f.Query = q
	return errs
}

// Parse parses the request's query string with s, for input structs that
// implement huma.Resolver themselves.
func Parse(ctx huma.Context, s *urlq.Schema) (*urlq.Query, []error) {
	u := ctx.URL()
	q, err := s.Parse(u.RawQuery)
	if err != nil {
		return nil, []error{Detail(err)}
	}
	return q, nil
}

// Detail turns an error from [urlq.Schema.Parse] into a Huma error detail
// located at the offending field.
func Detail(err error) *huma.ErrorDetail {
	e, ok := errors.AsType[*urlq.Error](err)
	if !ok {
		return &huma.ErrorDetail{Location: "query", Message: err.Error()}
	}
	d := &huma.ErrorDetail{Location: "query", Message: e.Kind.Error()}
	if e.Field != "" {
		d.Location += "." + e.Field
	}
	if e.Msg != "" {
		d.Message += ": " + e.Msg
	}
	d.Message += fmt.Sprintf(" (at offset %d)", e.Pos)
	return d
}

// Params describes the schema's fields and reserved keys as OpenAPI query
// parameters. OpenAPI has no way to express operators in brackets or groups,
// so each field is one parameter whose description lists its operators.
// The parameters are documentation only: Huma does not validate them, the
// [Filter] does.
func Params(s *urlq.Schema) []*huma.Param {
	var (
		params             []*huma.Param
		sortable, selected []string
	)
	for f := range s.Fields() {
		params = append(params, &huma.Param{
			Name:        f.Name,
			In:          "query",
			Description: describe(f),
			Schema:      schemaFor(f.Type),
		})
		if f.Sortable {
			sortable = append(sortable, f.Name)
		}
		if f.Selectable {
			selected = append(selected, f.Name)
		}
	}

	keys := s.Keys()
	if len(sortable) > 0 {
		params = append(params, &huma.Param{
			Name: keys.Sort,
			In:   "query",
			Description: "Comma-separated fields to sort by, prefixed with - for descending order: " +
				"-" + sortable[0] + ". Sortable: " + strings.Join(sortable, ", ") + ".",
			Schema: &huma.Schema{Type: huma.TypeString},
		})
	}
	if len(selected) > 0 {
		params = append(params, &huma.Param{
			Name:        keys.Fields,
			In:          "query",
			Description: "Comma-separated fields to return. Selectable: " + strings.Join(selected, ", ") + ".",
			Schema:      &huma.Schema{Type: huma.TypeString},
		})
	}

	def, maxLimit, maxOffset := s.Limits()
	limit := &huma.Schema{Type: huma.TypeInteger, Minimum: new(1.0)}
	if maxLimit > 0 {
		limit.Maximum = new(float64(maxLimit))
	}
	if def > 0 {
		limit.Default = def
	}
	offset := &huma.Schema{Type: huma.TypeInteger, Minimum: new(0.0)}
	if maxOffset > 0 {
		offset.Maximum = new(float64(maxOffset))
	}
	params = append(params,
		&huma.Param{Name: keys.Limit, In: "query", Description: "Page size.", Schema: limit},
		&huma.Param{Name: keys.Offset, In: "query", Description: "Rows to skip.", Schema: offset},
	)
	if keys.Cursor != "" {
		params = append(params, &huma.Param{
			Name:        keys.Cursor,
			In:          "query",
			Description: "Opaque cursor from the previous page; the page starts after it.",
			Schema:      &huma.Schema{Type: huma.TypeString},
		})
	}
	return params
}

func describe(f urlq.FieldInfo) string {
	ops := make([]string, 0, f.Ops.Len())
	for op := range f.Ops.All() {
		ops = append(ops, op.String())
	}
	return fmt.Sprintf("Filter on %[1]s. Operators go in brackets, as in %[1]s[op]=value: %[2]s. "+
		"Without brackets the operator is %[3]s. Separate values with , for a list or | for alternatives.",
		f.Name, strings.Join(ops, ", "), f.DefaultOp)
}

func schemaFor(t reflect.Type) *huma.Schema {
	if t == reflect.TypeFor[time.Time]() {
		return &huma.Schema{Type: huma.TypeString, Format: "date-time"}
	}
	switch t.Kind() {
	case reflect.Bool:
		return &huma.Schema{Type: huma.TypeBoolean}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return &huma.Schema{Type: huma.TypeInteger}
	case reflect.Float32, reflect.Float64:
		return &huma.Schema{Type: huma.TypeNumber}
	default:
		return &huma.Schema{Type: huma.TypeString}
	}
}
