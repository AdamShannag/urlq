package urlq

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Encode writes q back as a query string that s parses to the same query.
// It is handy for pagination links:
//
//	next := *q
//	next.Offset += next.Limit
//	link := "/users?" + schema.Encode(&next)
//
// Anything the server added, such as a [Where] condition or a tie-break, is
// left out, since the next request gets it again.
func (s *Schema) Encode(q *Query) string {
	var b strings.Builder
	sep := func() {
		if b.Len() > 0 {
			b.WriteByte('&')
		}
	}
	list := func(key string) func() {
		first := true
		return func() {
			if first {
				sep()
				b.WriteString(key)
				b.WriteByte('=')
				first = false
			} else {
				b.WriteByte(',')
			}
		}
	}

	if n := clientOnly(q.Filter); n != nil {
		s.encodeNode(&b, n, true)
	}
	item := list(s.keys.Sort)
	for _, o := range q.requestedSort() {
		if o.Field == "" {
			continue
		}
		item()
		if o.Desc {
			b.WriteByte('-')
		}
		b.WriteString(escape(o.Field))
	}
	item = list(s.keys.Fields)
	for _, r := range q.Select {
		if r.Field == "" {
			continue
		}
		item()
		b.WriteString(escape(r.Field))
	}
	if q.Limit > 0 {
		sep()
		b.WriteString(s.keys.Limit)
		b.WriteByte('=')
		b.WriteString(strconv.Itoa(q.Limit))
	}
	if q.Offset > 0 {
		sep()
		b.WriteString(s.keys.Offset)
		b.WriteByte('=')
		b.WriteString(strconv.Itoa(q.Offset))
	}
	if len(q.After) > 0 && s.keys.Cursor != "" {
		sep()
		b.WriteString(s.keys.Cursor)
		b.WriteByte('=')
		b.WriteString(encodeCursor(q.requestedSort(), q.Before, q.After))
	}
	return b.String()
}

func clientOnly(n Node) Node {
	switch n := n.(type) {
	case *Cond:
		if n == nil || n.Field == "" {
			return nil
		}
		return n
	case *Group:
		if n == nil {
			return nil
		}
		kept := make([]Node, 0, len(n.Nodes))
		changed := false
		for _, child := range n.Nodes {
			c := clientOnly(child)
			changed = changed || c != child
			if c != nil {
				kept = append(kept, c)
			}
		}
		if !changed {
			return n
		}
		return collapse(n.Or, kept)
	}
	return nil
}

func (s *Schema) encodeNode(b *strings.Builder, n Node, top bool) {
	switch n := n.(type) {
	case *Cond:
		s.encodeCond(b, n)
	case *Group:
		parens := !n.Or && !top
		if parens {
			b.WriteByte('(')
		}
		sep := byte('&')
		if n.Or {
			sep = '|'
		}
		for i, child := range n.Nodes {
			if i > 0 {
				b.WriteByte(sep)
			}
			s.encodeNode(b, child, top && !n.Or)
		}
		if parens {
			b.WriteByte(')')
		}
	}
}

func (s *Schema) encodeCond(b *strings.Builder, c *Cond) {
	b.WriteString(escape(c.Field))
	if f := s.fields[c.Field]; c.Op != Eq || f == nil || f.defaultOp != Eq {
		b.WriteByte('[')
		b.WriteString(c.Op.String())
		b.WriteByte(']')
	}
	if !c.Op.takesValue() {
		return
	}
	b.WriteByte('=')
	for i, v := range c.Values {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(escape(formatValue(v)))
	}
}

func formatValue(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case time.Time:
		return v.Format(time.RFC3339Nano)
	case fmt.Stringer:
		return v.String()
	}
	return fmt.Sprint(v)
}

func escape(s string) string {
	n := 0
	for i := range len(s) {
		if !safe(s[i]) {
			n++
		}
	}
	if n == 0 {
		return s
	}
	const hex = "0123456789ABCDEF"
	b := make([]byte, 0, len(s)+2*n)
	for i := range len(s) {
		switch c := s[i]; {
		case safe(c):
			b = append(b, c)
		case c == ' ':
			b = append(b, '+')
		default:
			b = append(b, '%', hex[c>>4], hex[c&15])
		}
	}
	return string(b)
}

func safe(c byte) bool {
	switch {
	case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9':
		return true
	}
	return strings.IndexByte("-._~:@/!$'*;", c) >= 0
}
