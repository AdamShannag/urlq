package urlq

import (
	"encoding/base64"
	"encoding/json"
	"hash/fnv"
	"reflect"
	"strconv"
	"strings"
	"time"
)

const maxCursor = 4096

// WithCursor enables keyset pagination through the cursor key, forward with
// [Query.Cursor] and back with [Query.CursorBefore]. It needs
// [WithTieBreak], and the sort columns must never be NULL.
func WithCursor() Option {
	return optionFunc(func(s *Schema) { s.cursor = true })
}

// Cursor returns the cursor for the page after the row with these sort
// values, one per term of q.Sort, the tie-break included.
//
//	next := q.Cursor(last.CreatedAt, last.ID)
func (q *Query) Cursor(values ...any) string {
	return encodeCursor(q.requestedSort(), false, values)
}

// CursorBefore returns the cursor for the page before the row with these
// sort values, for a back button.
//
//	prev := q.CursorBefore(first.CreatedAt, first.ID)
func (q *Query) CursorBefore(values ...any) string {
	return encodeCursor(q.requestedSort(), true, values)
}

// requestedSort is the order the client asked for, which a backward cursor
// reverses in q.Sort.
func (q *Query) requestedSort() []Sort {
	if !q.reversed {
		return q.Sort
	}
	return reverse(q.Sort)
}

func reverse(sort []Sort) []Sort {
	out := make([]Sort, len(sort))
	for i, o := range sort {
		o.Desc = !o.Desc
		out[i] = o
	}
	return out
}

const beforeMark = "<"

func encodeCursor(sort []Sort, before bool, values []any) string {
	hash := sortHash(sort)
	if before {
		hash = beforeMark + hash
	}
	parts := make([]string, 0, len(values)+1)
	parts = append(parts, hash)
	for _, v := range values {
		parts = append(parts, tagValue(v))
	}
	b, err := json.Marshal(parts)
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func sortHash(sort []Sort) string {
	h := fnv.New32a()
	for _, o := range sort {
		if o.Desc {
			_, _ = h.Write([]byte{'-'})
		}
		_, _ = h.Write([]byte(o.Name()))
		_, _ = h.Write([]byte{0})
	}
	return strconv.FormatUint(uint64(h.Sum32()), 36)
}

func tagValue(v any) string {
	switch v := v.(type) {
	case nil:
		return "n"
	case time.Time:
		return "t" + v.Format(time.RFC3339Nano)
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return "n"
		}
		return tagValue(rv.Elem().Interface())
	case reflect.Bool:
		return "b" + strconv.FormatBool(rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "i" + strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "i" + strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return "f" + strconv.FormatFloat(rv.Float(), 'g', -1, 64)
	case reflect.String:
		return "s" + rv.String()
	default:
		return "s" + formatValue(v)
	}
}

func (s *Schema) decodeCursor(raw string, sort []Sort, pos int) ([]any, bool, error) {
	bad := func(msg string) error { return errorf(ErrValue, pos, s.keys.Cursor, "%s", msg) }
	if len(raw) > maxCursor {
		return nil, false, errorf(ErrLimit, pos, s.keys.Cursor, "longer than %d bytes", maxCursor)
	}
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, false, bad("malformed")
	}
	var parts []string
	if err := json.Unmarshal(b, &parts); err != nil || len(parts) == 0 {
		return nil, false, bad("malformed")
	}
	hash, before := strings.CutPrefix(parts[0], beforeMark)
	if hash != sortHash(sort) || len(parts)-1 != len(sort) {
		return nil, false, bad("was made for a different sort")
	}
	values := make([]any, len(sort))
	for i, o := range sort {
		v, err := s.cursorValue(o.Ref, parts[i+1])
		if err != nil {
			return nil, false, bad(o.Name() + ": " + err.Error())
		}
		values[i] = v
	}
	return values, before, nil
}

func (s *Schema) cursorValue(r Ref, part string) (any, error) {
	if part == "" || part[0] == 'n' {
		return nil, errNullCursor
	}
	text := part[1:]
	if f := s.fields[r.Field]; f != nil {
		v, err := f.parse(text)
		if err != nil {
			return nil, errBadCursorValue
		}
		return v, nil
	}
	var (
		v   any
		err error
	)
	switch part[0] {
	case 'i':
		v, err = strconv.ParseInt(text, 10, 64)
	case 'f':
		v, err = strconv.ParseFloat(text, 64)
	case 'b':
		v, err = strconv.ParseBool(text)
	case 't':
		v, err = time.Parse(time.RFC3339Nano, text)
	case 's':
		v = text
	default:
		err = errBadCursorValue
	}
	if err != nil {
		return nil, errBadCursorValue
	}
	return v, nil
}

type cursorError string

func (e cursorError) Error() string { return string(e) }

const (
	errNullCursor     = cursorError("NULL values cannot be paged past")
	errBadCursorValue = cursorError("bad value")
)

// keyset returns the rows after values, led by a redundant a >= $a so an
// index on a can be scanned from there:
//
//	a >= $a AND (a > $a OR (a = $a AND id > $id))
func keyset(sort []Sort, values []any) Node {
	ref := func(i int) Ref { return Ref{Column: sort[i].Column, Expr: sort[i].Expr} }
	past := func(i int, orEqual bool) *Cond {
		op := Gt
		if sort[i].Desc {
			op = Lt
		}
		if orEqual {
			op++
		}
		return &Cond{Ref: ref(i), Op: op, Values: []any{values[i]}}
	}

	last := len(sort) - 1
	var n Node = past(last, false)
	for i := last - 1; i >= 0; i-- {
		eq := &Cond{Ref: ref(i), Op: Eq, Values: []any{values[i]}}
		n = Or(past(i, false), And(eq, n))
	}
	if last == 0 {
		return n
	}
	return And(past(0, true), n)
}
