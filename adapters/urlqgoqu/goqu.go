// Package urlqgoqu renders urlq queries with goqu.
package urlqgoqu

import (
	"fmt"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"

	"github.com/AdamShannag/urlq"
)

// Where renders the filter. It returns nil when there is nothing to filter.
func Where(q *urlq.Query) (exp.Expression, error) {
	return urlq.Build(q.Filter, builder{})
}

// Select applies the filter, order, selected columns and paging to ds, and
// turns on prepared statements so values are always bound. Errors are kept
// on the dataset and returned by ToSQL, as goqu does with its own.
func Select(ds *goqu.SelectDataset, q *urlq.Query) *goqu.SelectDataset {
	where, err := Where(q)
	if err != nil {
		return ds.SetError(err)
	}
	if where != nil {
		ds = ds.Where(where)
	}
	if len(q.Select) > 0 {
		cols := make([]any, len(q.Select))
		for i, r := range q.Select {
			cols[i] = selected(r)
		}
		ds = ds.Select(cols...)
	}
	if len(q.Sort) > 0 {
		order := make([]exp.OrderedExpression, len(q.Sort))
		for i, s := range q.Sort {
			if s.Desc {
				order[i] = operand(s.Ref).Desc()
			} else {
				order[i] = operand(s.Ref).Asc()
			}
		}
		ds = ds.Order(order...)
	}
	limit, offset := q.Paging()
	if limit > 0 {
		ds = ds.Limit(uint(limit))
	}
	if offset > 0 {
		ds = ds.Offset(uint(offset))
	}
	return ds.Prepared(true)
}

type expression interface {
	exp.Expression
	exp.Comparable
	exp.Inable
	exp.Isable
	exp.Orderable
}

func operand(r urlq.Ref) expression {
	if r.Expr != "" {
		return literal(r.Expr)
	}
	return goqu.I(r.Column)
}

func selected(r urlq.Ref) any {
	if r.Expr != "" {
		return literal(r.Expr).As(goqu.C(r.Field))
	}
	return goqu.I(r.Column)
}

func literal(sql string) exp.LiteralExpression {
	return goqu.L("(" + sql + ")")
}

type builder struct{}

func (builder) Exists(sub *urlq.Subquery, cond exp.Expression) exp.Expression {
	return goqu.L("EXISTS (SELECT 1 FROM "+sub.From+" WHERE "+sub.Where+" AND ?)", cond)
}

func (builder) Group(or bool, items []exp.Expression) exp.Expression {
	switch {
	case len(items) > 0 && or:
		return goqu.Or(items...)
	case len(items) > 0:
		return goqu.And(items...)
	case or:
		return goqu.L("1 = 0")
	}
	return goqu.L("1 = 1")
}

func (builder) Cond(c *urlq.Cond) (exp.Expression, error) {
	col := operand(c.Ref)
	switch c.Op {
	case urlq.In, urlq.NotIn:
		vals, err := c.List()
		if err != nil {
			return nil, err
		}
		if c.Op == urlq.NotIn {
			return col.NotIn(vals), nil
		}
		return col.In(vals), nil
	case urlq.IsNull:
		return col.IsNull(), nil
	case urlq.NotNull:
		return col.IsNotNull(), nil
	default:
	}

	if c.Op.IsMatch() {
		pattern, err := c.Pattern()
		if err != nil {
			return nil, err
		}
		return goqu.L(likeSQL(c.Op), col, pattern), nil
	}

	v, err := c.Value()
	if err != nil {
		return nil, err
	}
	switch c.Op {
	case urlq.Eq:
		return col.Eq(v), nil
	case urlq.Ne:
		return col.Neq(v), nil
	case urlq.Gt:
		return col.Gt(v), nil
	case urlq.Gte:
		return col.Gte(v), nil
	case urlq.Lt:
		return col.Lt(v), nil
	case urlq.Lte:
		return col.Lte(v), nil
	default:
		return nil, fmt.Errorf("urlqgoqu: unsupported operator %s", c.Op)
	}
}

func likeSQL(op urlq.Op) string {
	switch {
	case op.Folds() && op.Negated():
		return "LOWER(?) NOT LIKE LOWER(?) ESCAPE '!'"
	case op.Folds():
		return "LOWER(?) LIKE LOWER(?) ESCAPE '!'"
	case op.Negated():
		return "? NOT LIKE ? ESCAPE '!'"
	}
	return "? LIKE ? ESCAPE '!'"
}
