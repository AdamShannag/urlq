package integration

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AdamShannag/urlq"
)

func expect(q *urlq.Query, nullsFirst bool) []int64 {
	var rows []post
	for _, p := range posts {
		if match(q.Filter, p) {
			rows = append(rows, p)
		}
	}

	slices.SortStableFunc(rows, func(a, b post) int {
		for _, k := range q.Sort {
			field := cmp.Or(k.Field, "id")
			c := compareNull(postValue(field, a), postValue(field, b), nullsFirst)
			if k.Desc {
				c = -c
			}
			if c != 0 {
				return c
			}
		}
		return 0
	})

	rows = rows[min(q.Offset, len(rows)):]
	if q.Limit > 0 {
		rows = rows[:min(q.Limit, len(rows))]
	}
	var ids []int64
	for _, p := range rows {
		ids = append(ids, p.id)
	}
	return ids
}

func match(n urlq.Node, p post) bool {
	switch n := n.(type) {
	case nil:
		return true
	case *urlq.Group:
		for _, child := range n.Nodes {
			if match(child, p) == n.Or {
				return n.Or
			}
		}
		return !n.Or
	case *urlq.Cond:
		if n.Exists == nil {
			return holds(n, postValue(n.Field, p))
		}
		for _, c := range comments {
			if c.postID == p.id && holds(n, commentValue(n.Field, c)) {
				return true
			}
		}
		return false
	}
	panic(fmt.Sprintf("unknown node %T", n))
}

func postValue(field string, p post) any {
	a := authorByID[p.authorID]
	switch field {
	case "id":
		return p.id
	case "title":
		return p.title
	case "status":
		return p.status
	case "score":
		return p.score
	case "views":
		return p.views
	case "published":
		return p.published
	case "created":
		return p.created
	case "deleted":
		return deref(p.deleted)
	case "author.name":
		return a.name
	case "author.email":
		return deref(a.email)
	case "author.country":
		return a.country
	case "city":
		return deref(p.city)
	case "title_length":
		return int64(utf8.RuneCountInString(p.title))
	}
	panic("no post value for " + field)
}

func commentValue(field string, c comment) any {
	switch field {
	case "comments.likes":
		return c.likes
	case "comments.body":
		return c.body
	}
	panic("no comment value for " + field)
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func holds(c *urlq.Cond, v any) bool {
	switch c.Op {
	case urlq.IsNull:
		return v == nil
	case urlq.NotNull:
		return v != nil
	default:
	}
	if v == nil {
		return false
	}

	eq := func() bool {
		return slices.ContainsFunc(c.Values, func(w any) bool { return compare(v, w) == 0 })
	}
	switch c.Op {
	case urlq.Eq, urlq.In:
		return eq()
	case urlq.Ne, urlq.NotIn:
		return !eq()
	case urlq.Gt:
		return compare(v, c.Values[0]) > 0
	case urlq.Gte:
		return compare(v, c.Values[0]) >= 0
	case urlq.Lt:
		return compare(v, c.Values[0]) < 0
	case urlq.Lte:
		return compare(v, c.Values[0]) <= 0
	default:
	}

	s, arg := v.(string), c.Values[0].(string)
	switch c.Op {
	case urlq.Contains:
		return strings.Contains(s, arg)
	case urlq.IContains:
		return strings.Contains(lowerASCII(s), lowerASCII(arg))
	case urlq.Prefix:
		return strings.HasPrefix(s, arg)
	case urlq.Suffix:
		return strings.HasSuffix(s, arg)
	case urlq.Like:
		return like(s, arg)
	case urlq.NotLike:
		return !like(s, arg)
	case urlq.ILike:
		return like(lowerASCII(s), lowerASCII(arg))
	case urlq.NotILike:
		return !like(lowerASCII(s), lowerASCII(arg))
	default:
	}
	panic("unknown operator " + c.Op.String())
}

func compare(a, b any) int {
	switch a := a.(type) {
	case string:
		return strings.Compare(a, b.(string))
	case int64:
		return cmp.Compare(a, b.(int64))
	case float64:
		return cmp.Compare(a, b.(float64))
	case bool:
		switch {
		case a == b.(bool):
			return 0
		case a:
			return 1
		}
		return -1
	case time.Time:
		return a.Compare(b.(time.Time))
	}
	panic(fmt.Sprintf("cannot compare %T", a))
}

func compareNull(a, b any, nullsFirst bool) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil && nullsFirst, b == nil && !nullsFirst:
		return -1
	case a == nil, b == nil:
		return 1
	}
	return compare(a, b)
}

func lowerASCII(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

func like(s, pattern string) bool {
	str, pat := []rune(s), []rune(pattern)
	var at func(i, j int) bool
	at = func(i, j int) bool {
		for j < len(pat) {
			switch pat[j] {
			case '%':
				for k := i; k <= len(str); k++ {
					if at(k, j+1) {
						return true
					}
				}
				return false
			case '_':
				if i == len(str) {
					return false
				}
				i, j = i+1, j+1
				continue
			case '!':
				if j+1 < len(pat) {
					j++
				}
			}
			if i == len(str) || str[i] != pat[j] {
				return false
			}
			i, j = i+1, j+1
		}
		return i == len(str)
	}
	return at(0, 0)
}
