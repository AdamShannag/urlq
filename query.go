package urlq

import (
	"iter"
	"math"
)

// Query is a parsed and validated query string.
type Query struct {
	Filter Node // nil when there is nothing to filter on
	Sort   []Sort
	Select []Ref // empty means the caller's default columns
	Limit  int   // 0 means no limit
	Offset int

	After  []any // sort values from the cursor; see [WithCursor]
	Before bool  // the page ends before After, and Sort is reversed

	reversed bool
}

// Ref names a field and the column behind it. A field declared with
// [Field.Expr] has an empty Column and its SQL in Expr.
//
// A Ref with no Field was added by the server, through [Where],
// [WithTieBreak] or [WithAlwaysSelect], and [Schema.Encode] leaves it out.
type Ref struct {
	Field  string
	Column string
	Expr   string
}

// Name returns the field, or the column or expression of a Ref the server
// added, for use in messages.
func (r Ref) Name() string {
	switch {
	case r.Field != "":
		return r.Field
	case r.Column != "":
		return r.Column
	}
	return r.Expr
}

// Sort is one ORDER BY term.
type Sort struct {
	Ref
	Desc bool
}

// Paging returns the LIMIT and OFFSET to render, where 0 means leaving the
// clause out. MySQL has no OFFSET without LIMIT, so an offset alone comes
// with the largest limit every database accepts.
func (q *Query) Paging() (limit, offset int64) {
	limit, offset = int64(q.Limit), int64(q.Offset)
	if limit == 0 && offset > 0 {
		limit = math.MaxInt64
	}
	return limit, offset
}

// And narrows the filter with n, typically a server-side rule such as
// urlq.Where("tenant_id", urlq.Eq, tenantID).
func (q *Query) And(n Node) {
	q.Filter = And(q.Filter, n)
}

// Conds yields every condition in the filter, depth first.
func (q *Query) Conds() iter.Seq[*Cond] {
	return func(yield func(*Cond) bool) {
		walk(q.Filter, yield)
	}
}

func walk(n Node, yield func(*Cond) bool) bool {
	switch n := n.(type) {
	case *Cond:
		return yield(n)
	case *Group:
		for _, child := range n.Nodes {
			if !walk(child, yield) {
				return false
			}
		}
	}
	return true
}

// Has reports whether the filter mentions field.
func (q *Query) Has(field string) bool {
	for c := range q.Conds() {
		if c.Field == field {
			return true
		}
	}
	return false
}

// Value returns the first value field is compared to with eq or in.
// The bool is false when there is none or it is not a T.
//
//	id, ok := q.Value[int64]("account_id")
func (q *Query) Value[T any](field string) (T, bool) {
	for v := range q.values(field) {
		t, ok := v.(T)
		return t, ok
	}
	var zero T
	return zero, false
}

// Values returns every value field is compared to with eq or in, skipping
// any that are not a T.
func (q *Query) Values[T any](field string) []T {
	var out []T
	for v := range q.values(field) {
		if t, ok := v.(T); ok {
			out = append(out, t)
		}
	}
	return out
}

func (q *Query) values(field string) iter.Seq[any] {
	return func(yield func(any) bool) {
		for c := range q.Conds() {
			if c.Field != field || (c.Op != Eq && c.Op != In) {
				continue
			}
			for _, v := range c.Values {
				if !yield(v) {
					return
				}
			}
		}
	}
}
