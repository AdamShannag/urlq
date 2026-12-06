package urlq

import (
	"fmt"
	"reflect"
)

// Node is a filter tree: either a *Cond or a *Group.
type Node interface {
	node()
}

// Cond is a single comparison.
//
// Values holds the parsed values with the field's Go type. In and NotIn hold
// one or more, IsNull and NotNull hold none, and every other operator holds
// exactly one: the parser expands "name[contains]=a,b" into a group.
//
// Exists is set for fields declared with [Field.Exists]. Adapters render the
// comparison alone, and [Build] wraps it in the subquery.
type Cond struct {
	Ref
	Op     Op
	Values []any
	Exists *Subquery
}

// Subquery is the relation a [Field.Exists] condition is checked through.
type Subquery struct {
	From  string
	Where string
}

// Group joins its nodes with AND, or with OR when Or is set.
type Group struct {
	Or    bool
	Nodes []Node
}

func (*Cond) node()  {}
func (*Group) node() {}

// Where builds a condition the server adds itself, such as scoping a query
// to a tenant. It has no Field, so [Schema.Encode] leaves it out of links.
//
//	q.And(urlq.Where("p.tenant_id", urlq.Eq, tenantID))
func Where(column string, op Op, values ...any) *Cond {
	return &Cond{Column: column, Op: op, Values: values}
}

// And joins nodes with AND. Nil nodes are dropped, and a single remaining
// node is returned as is.
func And(nodes ...Node) Node { return join(false, nodes) }

// Or joins nodes with OR. Nil nodes are dropped, and a single remaining
// node is returned as is.
func Or(nodes ...Node) Node { return join(true, nodes) }

func join(or bool, nodes []Node) Node {
	kept := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if !isNil(n) {
			kept = append(kept, n)
		}
	}
	return collapse(or, kept)
}

func collapse(or bool, nodes []Node) Node {
	switch len(nodes) {
	case 0:
		return nil
	case 1:
		return nodes[0]
	}
	return &Group{Or: or, Nodes: nodes}
}

func isNil(n Node) bool {
	switch n := n.(type) {
	case nil:
		return true
	case *Cond:
		return n == nil
	case *Group:
		return n == nil
	}
	return false
}

// Value returns the value of a single-value comparison. It fails when the
// condition holds some other number of values, which only a hand-built Cond
// can do.
func (c *Cond) Value() (any, error) {
	if len(c.Values) != 1 {
		return nil, fmt.Errorf("urlq: %s on %s needs one value, has %d", c.Op, c.Name(), len(c.Values))
	}
	return c.Values[0], nil
}

// List returns the values of an In or NotIn comparison. It fails when there
// are none, which only a hand-built Cond can do: IN () is not valid SQL.
func (c *Cond) List() ([]any, error) {
	if len(c.Values) == 0 {
		return nil, fmt.Errorf("urlq: %s on %s needs at least one value", c.Op, c.Name())
	}
	return c.Values, nil
}

// Pattern returns the LIKE pattern to bind for a matching condition. See the
// package-level [Pattern].
func (c *Cond) Pattern() (string, error) {
	v, err := c.Value()
	if err != nil {
		return "", err
	}
	s, ok := v.(string)
	if !ok {
		rv := reflect.ValueOf(v)
		if rv.Kind() != reflect.String {
			return "", fmt.Errorf("urlq: %s on %s needs a string, got %T", c.Op, c.Name(), v)
		}
		s = rv.String()
	}
	return Pattern(c.Op, s), nil
}
