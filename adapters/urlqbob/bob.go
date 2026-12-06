// Package urlqbob renders urlq queries with bob. The expressions it builds
// work with every bob dialect.
package urlqbob

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/clause"
	"github.com/stephenafamo/bob/mods"

	"github.com/AdamShannag/urlq"
)

// Where renders the filter. It returns nil when there is nothing to filter.
func Where(q *urlq.Query) (bob.Expression, error) {
	return urlq.Build(q.Filter, builder{})
}

// SelectQuery is met by the *dialect.SelectQuery of every bob dialect.
type SelectQuery interface {
	SetSelect(columns ...any)
	AppendWhere(e ...any)
	AppendOrder(order bob.Expression)
	SetLimit(limit any)
	SetOffset(offset any)
}

// Mod returns a single mod that applies the filter, order, selected columns
// and paging. Name the dialect's query type, since Go cannot infer it from
// the result:
//
//	mod, err := urlqbob.Mod[*dialect.SelectQuery](q)
//	query := psql.Select(sm.Columns("id", "title"), sm.From("users"), mod)
//
// When the request names fields, they replace the columns selected so far,
// so put the mod after sm.Columns. Use [urlq.WithAlwaysSelect] for columns
// every response needs.
func Mod[Q SelectQuery](q *urlq.Query) (bob.Mod[Q], error) {
	var ms mods.QueryMods[Q]

	where, err := Where(q)
	if err != nil {
		return nil, err
	}
	if where != nil {
		ms = append(ms, mods.Where[Q]{E: where})
	}
	if len(q.Select) > 0 {
		cols := make(selectList[Q], len(q.Select))
		for i, r := range q.Select {
			cols[i] = ref{r: r, as: true}
		}
		ms = append(ms, cols)
	}
	for _, s := range q.Sort {
		ms = append(ms, order[Q](clause.OrderDef{Expression: ref{r: s.Ref}, Direction: direction(s.Desc)}))
	}
	limit, offset := q.Paging()
	if limit > 0 {
		ms = append(ms, mods.Limit[Q]{Count: limit})
	}
	if offset > 0 {
		ms = append(ms, mods.Offset[Q]{Count: offset})
	}
	return ms, nil
}

type selectList[Q SelectQuery] []any

func (s selectList[Q]) Apply(q Q) { q.SetSelect(s...) }

type order[Q SelectQuery] clause.OrderDef

func (o order[Q]) Apply(q Q) { q.AppendOrder(clause.OrderDef(o)) }

func direction(desc bool) string {
	if desc {
		return "DESC"
	}
	return "ASC"
}

type builder struct{}

func (builder) Exists(sub *urlq.Subquery, c bob.Expression) bob.Expression {
	return exists{sub: sub, cond: c}
}

func (builder) Group(or bool, items []bob.Expression) bob.Expression {
	return group{or: or, items: items}
}

func (builder) Cond(c *urlq.Cond) (bob.Expression, error) {
	args, err := bindArgs(c)
	if err != nil {
		return nil, err
	}
	return cond{c: c, args: args}, nil
}

func bindArgs(c *urlq.Cond) ([]any, error) {
	switch {
	case c.Op == urlq.IsNull || c.Op == urlq.NotNull:
		return nil, nil
	case c.Op == urlq.In || c.Op == urlq.NotIn:
		return c.List()
	case c.Op.IsMatch():
		pattern, err := c.Pattern()
		if err != nil {
			return nil, err
		}
		return []any{pattern}, nil
	case compareSQL(c.Op) == "":
		return nil, fmt.Errorf("urlqbob: unsupported operator %s", c.Op)
	}
	v, err := c.Value()
	if err != nil {
		return nil, err
	}
	return []any{v}, nil
}

func compareSQL(op urlq.Op) string {
	switch op {
	case urlq.Eq:
		return " = "
	case urlq.Ne:
		return " <> "
	case urlq.Gt:
		return " > "
	case urlq.Gte:
		return " >= "
	case urlq.Lt:
		return " < "
	case urlq.Lte:
		return " <= "
	default:
		return ""
	}
}

type cond struct {
	c    *urlq.Cond
	args []any
}

func (x cond) WriteSQL(_ context.Context, w io.StringWriter, d bob.Dialect, start int) ([]any, error) {
	c, s := x.c, &sqlWriter{w: w, d: d}
	switch {
	case c.Op == urlq.IsNull:
		s.ref(c.Ref)
		s.str(" IS NULL")
	case c.Op == urlq.NotNull:
		s.ref(c.Ref)
		s.str(" IS NOT NULL")
	case c.Op == urlq.In || c.Op == urlq.NotIn:
		s.ref(c.Ref)
		if c.Op == urlq.NotIn {
			s.str(" NOT")
		}
		s.str(" IN (")
		for i := range x.args {
			if i > 0 {
				s.str(", ")
			}
			s.arg(start + i)
		}
		s.str(")")
	case c.Op.IsMatch():
		lower := func(write func()) {
			if !c.Op.Folds() {
				write()
				return
			}
			s.str("LOWER(")
			write()
			s.str(")")
		}
		lower(func() { s.ref(c.Ref) })
		if c.Op.Negated() {
			s.str(" NOT")
		}
		s.str(" LIKE ")
		lower(func() { s.arg(start) })
		s.str(" ESCAPE '!'")
	default:
		s.ref(c.Ref)
		s.str(compareSQL(c.Op))
		s.arg(start)
	}
	return x.args, s.err
}

type ref struct {
	r  urlq.Ref
	as bool
}

func (x ref) WriteSQL(_ context.Context, w io.StringWriter, d bob.Dialect, _ int) ([]any, error) {
	s := &sqlWriter{w: w, d: d}
	s.ref(x.r)
	if x.as && x.r.Expr != "" {
		s.str(" AS ")
		s.quoted(x.r.Field)
	}
	return nil, s.err
}

type exists struct {
	sub  *urlq.Subquery
	cond bob.Expression
}

func (x exists) WriteSQL(ctx context.Context, w io.StringWriter, d bob.Dialect, start int) ([]any, error) {
	s := &sqlWriter{w: w, d: d}
	s.str("EXISTS (SELECT 1 FROM ", x.sub.From, " WHERE ", x.sub.Where, " AND ")
	if s.err != nil {
		return nil, s.err
	}
	args, err := x.cond.WriteSQL(ctx, w, d, start)
	s.str(")")
	return args, cmp.Or(err, s.err)
}

type group struct {
	or    bool
	items []bob.Expression
}

func (g group) WriteSQL(ctx context.Context, w io.StringWriter, d bob.Dialect, start int) ([]any, error) {
	if len(g.items) == 0 {
		s := &sqlWriter{w: w, d: d}
		if g.or {
			s.str("1 = 0")
		} else {
			s.str("1 = 1")
		}
		return nil, s.err
	}
	sep := " AND "
	if g.or {
		sep = " OR "
	}
	return bob.ExpressSlice(ctx, w, d, start, g.items, "(", sep, ")")
}

type sqlWriter struct {
	w   io.StringWriter
	d   bob.Dialect
	err error
}

func (s *sqlWriter) str(parts ...string) {
	for _, p := range parts {
		if s.err != nil {
			return
		}
		_, s.err = s.w.WriteString(p)
	}
}

func (s *sqlWriter) quoted(name string) {
	if s.err == nil {
		s.d.WriteQuoted(s.w, name)
	}
}

func (s *sqlWriter) arg(position int) {
	if s.err == nil {
		s.d.WriteArg(s.w, position)
	}
}

func (s *sqlWriter) ref(r urlq.Ref) {
	if r.Expr != "" {
		s.str("(", r.Expr, ")")
		return
	}
	for i, part := range strings.Split(r.Column, ".") {
		if i > 0 {
			s.str(".")
		}
		s.quoted(part)
	}
}
