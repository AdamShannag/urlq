// Package urlqjet renders urlq queries with jet.
//
// Jet expressions are typed, so the adapter needs your generated columns to
// know how to compare each one, and the dialect to build literals:
//
//	cols := urlqjet.Postgres.Columns(table.Users.AllColumns...)
//	stmt, err := cols.Apply(SELECT(table.Users.AllColumns).FROM(table.Users), q)
//
// Build cols once and reuse it; it is safe for concurrent use.
package urlqjet

import (
	"fmt"
	"math"
	"reflect"
	"time"

	"github.com/go-jet/jet/v2/mysql"
	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/sqlite"

	"github.com/AdamShannag/urlq"
)

type (
	// Expression is any jet expression, from any dialect package.
	Expression = postgres.Expression
	// BoolExpression is a jet condition.
	BoolExpression = postgres.BoolExpression
	// Column is a generated jet column.
	Column = postgres.Column
	// OrderByClause is one ORDER BY term.
	OrderByClause = postgres.OrderByClause
	// Projection is one SELECT term.
	Projection = postgres.Projection
)

// Dialect holds the literal constructors of one jet dialect. MySQL and
// SQLite have no timestamptz columns, so their Timestampz is nil.
//
// SQLite has no time type either. Its times are bound as plain parameters,
// not wrapped in DATETIME(), so they compare the way the driver stored them;
// DATETIME() would drop the zone suffix Go's SQLite drivers write.
type Dialect struct {
	String     func(string) postgres.StringExpression
	Int        func(int64) postgres.IntegerExpression
	Float      func(float64) postgres.FloatExpression
	Bool       func(bool) postgres.BoolExpression
	Date       func(time.Time) postgres.DateExpression
	Timestamp  func(time.Time) postgres.TimestampExpression
	Timestampz func(time.Time) postgres.TimestampzExpression
}

var (
	// Postgres builds PostgreSQL literals.
	Postgres = Dialect{
		String: postgres.String, Int: postgres.Int, Float: postgres.Float, Bool: postgres.Bool,
		Date: postgres.DateT, Timestamp: postgres.TimestampT, Timestampz: postgres.TimestampzT,
	}
	// MySQL builds MySQL literals.
	MySQL = Dialect{
		String: mysql.String, Int: mysql.Int, Float: mysql.Float, Bool: mysql.Bool,
		Date: mysql.DateT, Timestamp: mysql.TimestampT,
	}
	// SQLite builds SQLite literals.
	SQLite = Dialect{
		String: sqlite.String, Int: sqlite.Int, Float: sqlite.Float, Bool: sqlite.Bool,
		Date: func(t time.Time) postgres.DateExpression { return sqlite.RawDate("#t", sqlite.RawArgs{"#t": t}) },
		Timestamp: func(t time.Time) postgres.TimestampExpression {
			return sqlite.RawTimestamp("#t", sqlite.RawArgs{"#t": t})
		},
	}
)

// Columns maps urlq column names to jet columns.
type Columns struct {
	d    Dialect
	cols map[string]Column
}

// Columns indexes cols by name and by "table.name", matching what a field's
// Column is set to.
func (d Dialect) Columns(cols ...Column) *Columns {
	m := make(map[string]Column, 2*len(cols))
	for _, c := range cols {
		m[c.Name()] = c
		m[c.TableName()+"."+c.Name()] = c
	}
	return &Columns{d: d, cols: m}
}

type statement[S any] interface {
	WHERE(BoolExpression) S
	ORDER_BY(...OrderByClause) S
	LIMIT(int64) S
	OFFSET(int64) S
}

// Apply adds the filter, order and paging to stmt. Selected columns cannot
// be added to a statement that already exists; build its projection with
// [Columns.Select].
func (c *Columns) Apply[S statement[S]](stmt S, q *urlq.Query) (S, error) {
	where, err := c.Where(q)
	if err != nil {
		return stmt, err
	}
	if where != nil {
		stmt = stmt.WHERE(where)
	}
	order, err := c.OrderBy(q)
	if err != nil {
		return stmt, err
	}
	if len(order) > 0 {
		stmt = stmt.ORDER_BY(order...)
	}
	limit, offset := q.Paging()
	if limit > 0 {
		stmt = stmt.LIMIT(limit)
	}
	if offset > 0 {
		stmt = stmt.OFFSET(offset)
	}
	return stmt, nil
}

// Where renders the filter. It returns nil when there is nothing to filter.
func (c *Columns) Where(q *urlq.Query) (BoolExpression, error) {
	return urlq.Build(q.Filter, builder{c})
}

// OrderBy renders the sort terms.
func (c *Columns) OrderBy(q *urlq.Query) ([]OrderByClause, error) {
	out := make([]OrderByClause, 0, len(q.Sort))
	for _, s := range q.Sort {
		col, err := c.sortKey(s.Ref)
		if err != nil {
			return nil, err
		}
		if s.Desc {
			out = append(out, col.DESC())
		} else {
			out = append(out, col.ASC())
		}
	}
	return out, nil
}

// Select returns the requested columns, or nil when the request names none
// and the caller's default projection should be used.
func (c *Columns) Select(q *urlq.Query) ([]Projection, error) {
	if len(q.Select) == 0 {
		return nil, nil
	}
	out := make([]Projection, len(q.Select))
	for i, r := range q.Select {
		if r.Expr != "" {
			out[i] = postgres.Raw(r.Expr).AS(r.Field)
			continue
		}
		col, err := c.lookup(r.Column)
		if err != nil {
			return nil, err
		}
		out[i] = col
	}
	return out, nil
}

func (c *Columns) operand(r urlq.Ref, v any) (Expression, error) {
	if r.Expr == "" {
		return c.lookup(r.Column)
	}
	if _, ok := v.(time.Time); ok {
		return postgres.RawTimestamp(r.Expr), nil
	}
	switch reflect.ValueOf(v).Kind() {
	case reflect.String:
		return postgres.RawString(r.Expr), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return postgres.RawInt(r.Expr), nil
	case reflect.Float32, reflect.Float64:
		return postgres.RawFloat(r.Expr), nil
	case reflect.Bool:
		return postgres.RawBool(r.Expr), nil
	default:
		return postgres.Raw(r.Expr), nil
	}
}

func (c *Columns) sortKey(r urlq.Ref) (Expression, error) {
	if r.Expr != "" {
		return postgres.Raw("(" + r.Expr + ")"), nil
	}
	return c.lookup(r.Column)
}

func (c *Columns) lookup(name string) (Column, error) {
	col, ok := c.cols[name]
	if !ok {
		return nil, fmt.Errorf("urlqjet: no jet column for %q", name)
	}
	return col, nil
}

type builder struct{ c *Columns }

func (builder) Group(or bool, items []BoolExpression) BoolExpression {
	switch {
	case len(items) > 0 && or:
		return postgres.OR(items...)
	case len(items) > 0:
		return postgres.AND(items...)
	case or:
		return postgres.RawBool("1 = 0")
	}
	return postgres.RawBool("1 = 1")
}

func (builder) Exists(sub *urlq.Subquery, cond BoolExpression) BoolExpression {
	return postgres.BoolExp(postgres.CustomExpression(
		postgres.Token("EXISTS (SELECT 1 FROM "+sub.From+" WHERE "+sub.Where+" AND"),
		cond,
		postgres.Token(")"),
	))
}

func (b builder) Cond(c *urlq.Cond) (BoolExpression, error) {
	var first any
	if len(c.Values) > 0 {
		first = c.Values[0]
	}
	col, err := b.c.operand(c.Ref, first)
	if err != nil {
		return nil, err
	}
	switch c.Op {
	case urlq.IsNull:
		return col.IS_NULL(), nil
	case urlq.NotNull:
		return col.IS_NOT_NULL(), nil
	default:
	}

	d := b.c.d
	if c.Op.IsMatch() {
		s, ok := col.(postgres.StringExpression)
		if !ok {
			return nil, fmt.Errorf("urlqjet: %s needs a string column, %s is not", c.Op, c.Name())
		}
		pattern, err := c.Pattern()
		if err != nil {
			return nil, err
		}
		return like(c.Op, s, d.String(pattern)), nil
	}

	switch col := col.(type) {
	case postgres.StringExpression:
		return compare(col, c, d.String, asString)
	case postgres.IntegerExpression:
		return compare(col, c, d.Int, asInt)
	case postgres.FloatExpression:
		return compare(col, c, d.Float, asFloat)
	case postgres.BoolExpression:
		return compare(col, c, d.Bool, as[bool])
	case postgres.DateExpression:
		return compare(col, c, d.Date, as[time.Time])
	case postgres.TimestampExpression:
		return compare(col, c, d.Timestamp, as[time.Time])
	case postgres.TimestampzExpression:
		return compare(col, c, d.Timestampz, as[time.Time])
	}
	return nil, fmt.Errorf("urlqjet: %s has unsupported type %T", c.Name(), col)
}

type equal[E any] interface {
	Expression
	EQ(E) BoolExpression
	NOT_EQ(E) BoolExpression
}

type ordered[E any] interface {
	equal[E]
	LT(E) BoolExpression
	LT_EQ(E) BoolExpression
	GT(E) BoolExpression
	GT_EQ(E) BoolExpression
}

func compare[E equal[E], V any](col E, c *urlq.Cond, literal func(V) E, conv func(any) (V, bool)) (BoolExpression, error) {
	if literal == nil {
		return nil, fmt.Errorf("urlqjet: the dialect has no literal for %s", c.Name())
	}
	lit := func(v any) (E, error) {
		t, ok := conv(v)
		if !ok {
			var zero E
			return zero, fmt.Errorf("urlqjet: %T value does not fit %s", v, c.Name())
		}
		return literal(t), nil
	}

	if c.Op == urlq.In || c.Op == urlq.NotIn {
		vals, err := c.List()
		if err != nil {
			return nil, err
		}
		list := make([]Expression, len(vals))
		for i, v := range vals {
			if list[i], err = lit(v); err != nil {
				return nil, err
			}
		}
		if c.Op == urlq.NotIn {
			return col.NOT_IN(list...), nil
		}
		return col.IN(list...), nil
	}

	v, err := c.Value()
	if err != nil {
		return nil, err
	}
	rhs, err := lit(v)
	if err != nil {
		return nil, err
	}
	switch c.Op {
	case urlq.Eq:
		return col.EQ(rhs), nil
	case urlq.Ne:
		return col.NOT_EQ(rhs), nil
	default:
	}
	if o, ok := any(col).(ordered[E]); ok {
		switch c.Op {
		case urlq.Gt:
			return o.GT(rhs), nil
		case urlq.Gte:
			return o.GT_EQ(rhs), nil
		case urlq.Lt:
			return o.LT(rhs), nil
		case urlq.Lte:
			return o.LT_EQ(rhs), nil
		default:
		}
	}
	return nil, fmt.Errorf("urlqjet: %s is not supported on %s", c.Op, c.Name())
}

func like(op urlq.Op, col, pattern postgres.StringExpression) BoolExpression {
	if op.Folds() {
		col, pattern = postgres.LOWER(col), postgres.LOWER(pattern)
	}
	kw := "LIKE"
	if op.Negated() {
		kw = "NOT LIKE"
	}
	return postgres.BoolExp(postgres.CustomExpression(col, postgres.Token(kw), pattern, postgres.Token("ESCAPE '!'")))
}

func as[T any](v any) (T, bool) {
	t, ok := v.(T)
	return t, ok
}

func asString(v any) (string, bool) {
	if s, ok := v.(string); ok {
		return s, true
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.String {
		return rv.String(), true
	}
	return "", false
}

func asInt(v any) (int64, bool) {
	if n, ok := v.(int64); ok {
		return n, true
	}
	rv := reflect.ValueOf(v)
	switch {
	case rv.CanInt():
		return rv.Int(), true
	case rv.CanUint() && rv.Uint() <= math.MaxInt64:
		return int64(rv.Uint()), true //nolint:gosec // bounded by the case above
	}
	return 0, false
}

func asFloat(v any) (float64, bool) {
	if f, ok := v.(float64); ok {
		return f, true
	}
	rv := reflect.ValueOf(v)
	if rv.CanFloat() {
		return rv.Float(), true
	}
	return 0, false
}
