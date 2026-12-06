package urlq

import (
	"encoding/json"
	"reflect"
	"time"
)

// MarshalJSON describes the schema for clients, such as the urlq npm
// packages, which build filter forms and typed queries from it:
//
//	{
//	  "keys": {"sort": "sort", "limit": "limit", "offset": "offset", "fields": "fields"},
//	  "limit": 20, "maxLimit": 100, "maxOffset": 1000,
//	  "fields": [
//	    {"name": "age", "type": "int", "ops": ["eq", "gt"], "defaultOp": "eq",
//	     "sortable": true, "selectable": true}
//	  ]
//	}
//
// A field's type is string, int, float, bool or time. An Enum field also
// lists its values.
func (s *Schema) MarshalJSON() ([]byte, error) {
	type field struct {
		Name       string   `json:"name"`
		Type       string   `json:"type"`
		Ops        []string `json:"ops"`
		DefaultOp  string   `json:"defaultOp"`
		Sortable   bool     `json:"sortable"`
		Selectable bool     `json:"selectable"`
		Values     []string `json:"values,omitempty"`
	}
	type keys struct {
		Sort   string `json:"sort"`
		Limit  string `json:"limit"`
		Offset string `json:"offset"`
		Fields string `json:"fields"`
		Cursor string `json:"cursor,omitempty"`
	}
	out := struct {
		Keys      keys    `json:"keys"`
		Limit     int     `json:"limit,omitempty"`
		MaxLimit  int     `json:"maxLimit,omitempty"`
		MaxOffset int     `json:"maxOffset,omitempty"`
		Fields    []field `json:"fields"`
	}{
		Keys:      keys(s.keys),
		Limit:     s.defaultLimit,
		MaxLimit:  s.maxLimit,
		MaxOffset: s.maxOffset,
		Fields:    make([]field, 0, len(s.specs)),
	}
	for f := range s.Fields() {
		ops := make([]string, 0, f.Ops.Len())
		for op := range f.Ops.All() {
			ops = append(ops, op.String())
		}
		out.Fields = append(out.Fields, field{
			Name:       f.Name,
			Type:       typeName(f.Type),
			Ops:        ops,
			DefaultOp:  f.DefaultOp.String(),
			Sortable:   f.Sortable,
			Selectable: f.Selectable,
			Values:     f.Values,
		})
	}
	return json.Marshal(out)
}

func typeName(t reflect.Type) string {
	if t == reflect.TypeFor[time.Time]() {
		return "time"
	}
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "int"
	case reflect.Float32, reflect.Float64:
		return "float"
	case reflect.Bool:
		return "bool"
	default:
		return "string"
	}
}
