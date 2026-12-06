package urlq

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"time"
)

type spec struct {
	name      string
	column    string
	expr      string
	exists    *Subquery
	typ       reflect.Type
	ops       OpSet
	defaultOp Op
	sortable  bool
	hidden    bool
	text      bool
	values    []string
	parse     func(string) (any, error)
}

// Field describes a filterable column whose values parse into T.
//
// By default a field can be filtered with [Equality] operators, plus
// [Matching] for string kinds or [Comparison] for everything else. It can be
// selected through the fields key, and it cannot be sorted on.
type Field[T any] struct {
	spec
	parseT func(string) (T, error)
	checks []func(T) error
}

func (f *Field[T]) apply(s *Schema) {
	sp := f.spec
	if sp.exists != nil {
		sub := *sp.exists
		sp.exists = &sub
	}
	sp.values = slices.Clone(sp.values)
	sp.parse = bind(f.parseT, slices.Clone(f.checks))
	s.specs = append(s.specs, &sp)
}

func bind[T any](parse func(string) (T, error), checks []func(T) error) func(string) (any, error) {
	return func(s string) (any, error) {
		v, err := parse(s)
		if err != nil {
			return nil, err
		}
		for _, check := range checks {
			if err := check(v); err != nil {
				return nil, err
			}
		}
		return v, nil
	}
}

// NewField declares a field with a custom value parser.
func NewField[T any](name string, parse func(string) (T, error)) *Field[T] {
	typ := reflect.TypeFor[T]()
	f := &Field[T]{
		name:      name,
		column:    name,
		typ:       typ,
		text:      typ.Kind() == reflect.String,
		ops:       Comparison,
		defaultOp: Eq,
		parseT:    parse,
	}
	if f.text {
		f.ops = Equality | Matching
	}
	return f
}

// String declares a text field.
func String(name string) *Field[string] {
	return NewField(name, func(s string) (string, error) { return s, nil })
}

// Int declares an integer field.
func Int(name string) *Field[int64] {
	return NewField(name, func(s string) (int64, error) {
		return strconv.ParseInt(s, 10, 64)
	})
}

// Float declares a floating-point field.
func Float(name string) *Field[float64] {
	return NewField(name, func(s string) (float64, error) {
		return strconv.ParseFloat(s, 64)
	})
}

// Bool declares a boolean field. It accepts the forms [strconv.ParseBool]
// does.
func Bool(name string) *Field[bool] {
	return NewField(name, strconv.ParseBool).Ops(Ops(Eq, Ne))
}

// Time declares a timestamp field. Values are RFC 3339, with or without
// fractional seconds, or a plain date such as 2026-01-31, which means
// midnight UTC.
func Time(name string) *Field[time.Time] {
	return NewField(name, parseTime)
}

func parseTime(s string) (time.Time, error) {
	if len(s) == len(time.DateOnly) {
		return time.Parse(time.DateOnly, s)
	}
	return time.Parse(time.RFC3339Nano, s)
}

// Enum declares a text field that only accepts the given values.
func Enum[T ~string](name string, values ...T) *Field[T] {
	f := NewField(name, func(s string) (T, error) { return T(s), nil })
	for _, v := range values {
		f.values = append(f.values, string(v))
	}
	return f.Ops(Equality).Check(OneOf(values...))
}

// Column sets the column the field maps to, such as "u.created_at". It
// defaults to the field name. Columns come from your code, never from the
// request, so adapters quote them without further checks.
func (f *Field[T]) Column(column string) *Field[T] {
	f.column = column
	return f
}

// Expr maps the field to an SQL expression instead of a column, such as
// "data->>'city'" or "COALESCE(nickname, name)". The expression is written
// into the query as is, so it must come from your code, never from the
// request. It must not contain '?', which every adapter reserves for
// arguments; use a function such as jsonb_exists instead of the ? operator.
func (f *Field[T]) Expr(sql string) *Field[T] {
	f.expr = sql
	return f
}

// Exists filters through a one-to-many relation. Each condition on the field
// becomes its own subquery,
//
//	EXISTS (SELECT 1 FROM <from> WHERE <where> AND <condition>)
//
// so orders.total[gt]=100 can mean "has an order over 100" without joining
// and duplicating rows:
//
//	urlq.Int("orders.total").Column("o.total").Exists("orders o", "o.user_id = u.id")
//
// Two conditions on such fields are two subqueries: they may match
// different orders. An Exists field can be neither sorted nor selected. Like
// [Field.Expr], from and where are written into the query as is.
func (f *Field[T]) Exists(from, where string) *Field[T] {
	f.exists = &Subquery{From: from, Where: where}
	return f
}

// Ops replaces the set of operators the field accepts.
func (f *Field[T]) Ops(ops OpSet) *Field[T] {
	f.ops = ops
	return f
}

// Nullable also allows the null and notnull operators.
func (f *Field[T]) Nullable() *Field[T] {
	f.ops |= Nullable
	return f
}

// DefaultOp sets the operator used when the key has no brackets, so that
// name=jo can mean name[icontains]=jo. Several comma-separated values with
// the Eq default still become In.
func (f *Field[T]) DefaultOp(op Op) *Field[T] {
	f.defaultOp = op
	return f
}

// Sortable allows the field in the sort key.
func (f *Field[T]) Sortable() *Field[T] {
	f.sortable = true
	return f
}

// Hidden keeps the field out of the fields key while it can still be
// filtered on.
func (f *Field[T]) Hidden() *Field[T] {
	f.hidden = true
	return f
}

// Check adds a validation that every parsed value must pass.
func (f *Field[T]) Check(fn func(T) error) *Field[T] {
	f.checks = append(f.checks, fn)
	return f
}

// Between returns a check that accepts values in [lo, hi].
func Between[T cmp.Ordered](lo, hi T) func(T) error {
	return func(v T) error {
		if v < lo || v > hi {
			return fmt.Errorf("must be between %v and %v", lo, hi)
		}
		return nil
	}
}

// OneOf returns a check that accepts only the given values.
func OneOf[T comparable](values ...T) func(T) error {
	values = slices.Clone(values)
	return func(v T) error {
		if !slices.Contains(values, v) {
			return fmt.Errorf("must be one of %v", values)
		}
		return nil
	}
}
