package urlq

import "fmt"

// Builder renders a filter for one SQL builder, where E is that builder's
// expression type. Adapters implement Cond and Group; [Build] walks the tree.
//
// Group may receive an empty slice for a hand-built empty group. An empty
// AND matches every row and an empty OR matches none.
type Builder[E any] interface {
	Cond(c *Cond) (E, error)
	Group(or bool, items []E) E
}

// ExistsBuilder is implemented by builders that can render fields declared
// with [Field.Exists]. Exists wraps the rendered condition as
//
//	EXISTS (SELECT 1 FROM <sub.From> WHERE <sub.Where> AND <cond>)
type ExistsBuilder[E any] interface {
	Exists(sub *Subquery, cond E) E
}

// Build renders n with b. A nil node yields the zero E.
func Build[E any](n Node, b Builder[E]) (E, error) {
	switch n := n.(type) {
	case *Cond:
		if n != nil {
			return buildCond(n, b)
		}
	case *Group:
		if n != nil {
			return buildGroup(n, b)
		}
	}
	var zero E
	return zero, nil
}

func buildCond[E any](c *Cond, b Builder[E]) (E, error) {
	e, err := b.Cond(c)
	if err != nil || c.Exists == nil {
		return e, err
	}
	eb, ok := b.(ExistsBuilder[E])
	if !ok {
		var zero E
		return zero, fmt.Errorf("urlq: %s is an Exists field, which %T cannot render", c.Name(), b)
	}
	return eb.Exists(c.Exists, e), nil
}

func buildGroup[E any](g *Group, b Builder[E]) (E, error) {
	items := make([]E, 0, len(g.Nodes))
	for _, child := range g.Nodes {
		if isNil(child) {
			continue
		}
		e, err := Build(child, b)
		if err != nil {
			var zero E
			return zero, err
		}
		items = append(items, e)
	}
	return b.Group(g.Or, items), nil
}
