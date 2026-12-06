package integration

import (
	"math/rand/v2"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type gen struct {
	r *rand.Rand
}

func newGen(seed uint64) *gen {
	return &gen{r: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))}
}

type genField struct {
	name  string
	ops   []string
	value func(g *gen, op string) string
}

var (
	comparison = []string{"", "eq", "ne", "in", "nin", "gt", "gte", "lt", "lte"}
	equality   = []string{"", "eq", "ne", "in", "nin"}
	matching   = []string{"", "eq", "ne", "in", "nin", "contains", "icontains", "prefix", "suffix"}
)

var genFields = []genField{
	{"id", comparison, func(g *gen, _ string) string { return strconv.Itoa(1 + g.r.IntN(14)) }},
	{"title", append(matching, "like", "nlike", "ilike", "nilike"), func(g *gen, op string) string {
		return g.text(op, pick(g, posts).title)
	}},
	{"status", equality, func(g *gen, _ string) string { return pick(g, []string{"draft", "published", "archived"}) }},
	{"score", comparison, func(g *gen, _ string) string {
		if g.r.IntN(2) == 0 {
			return strconv.FormatFloat(pick(g, posts).score, 'f', -1, 64)
		}
		return strconv.FormatFloat(float64(g.r.IntN(21))/4, 'f', -1, 64)
	}},
	{"views", comparison, func(g *gen, _ string) string {
		if g.r.IntN(2) == 0 {
			return strconv.FormatInt(pick(g, posts).views, 10)
		}
		return strconv.Itoa(g.r.IntN(5000))
	}},
	{"published", []string{"", "eq", "ne"}, func(g *gen, _ string) string {
		return pick(g, []string{"true", "false", "1", "0", "t", "F"})
	}},
	{"created", comparison, func(g *gen, _ string) string { return g.time(pick(g, posts).created) }},
	{"deleted", append(comparison, "null", "notnull"), func(g *gen, _ string) string {
		return g.time(pick(g, posts).created)
	}},
	{"author.name", matching, func(g *gen, op string) string { return g.text(op, pick(g, authors).name) }},
	{"author.email", append(equality, "null", "notnull"), func(g *gen, _ string) string {
		return pick(g, []string{"alice@example.com", "carol@example.com", "nobody@example.com"})
	}},
	{"author.country", equality, func(g *gen, _ string) string { return pick(g, []string{"no", "se", "dk"}) }},
	{"city", append(matching, "null", "notnull"), func(g *gen, op string) string {
		return g.text(op, pick(g, []string{"oslo", "bergen", "stockholm", "copenhagen", "paris"}))
	}},
	{"title_length", comparison, func(g *gen, _ string) string { return strconv.Itoa(8 + g.r.IntN(30)) }},
	{"comments.likes", comparison, func(g *gen, _ string) string {
		return strconv.FormatInt(pick(g, comments).likes, 10)
	}},
	{"comments.body", matching, func(g *gen, op string) string { return g.text(op, pick(g, comments).body) }},
}

var sortable = []string{"id", "score", "views", "created", "author.name", "city", "title_length"}

func pick[T any](g *gen, xs []T) T { return xs[g.r.IntN(len(xs))] }

func (g *gen) query() string {
	var parts []string
	for range 1 + g.r.IntN(4) {
		parts = append(parts, g.term(0))
	}
	if g.r.IntN(2) == 0 {
		var keys []string
		for range 1 + g.r.IntN(2) {
			k := pick(g, sortable)
			if g.r.IntN(2) == 0 {
				k = "-" + k
			}
			keys = append(keys, k)
		}
		parts = append(parts, "sort="+strings.Join(keys, ","))
	}
	if g.r.IntN(3) == 0 {
		parts = append(parts, "limit="+strconv.Itoa(1+g.r.IntN(12)))
		if g.r.IntN(2) == 0 {
			parts = append(parts, "offset="+strconv.Itoa(g.r.IntN(12)))
		}
	}
	g.r.Shuffle(len(parts), func(i, j int) { parts[i], parts[j] = parts[j], parts[i] })
	return strings.Join(parts, "&")
}

func (g *gen) term(depth int) string {
	items := make([]string, 1+g.r.IntN(3))
	for i := range items {
		if depth < 4 && g.r.IntN(4) == 0 {
			items[i] = g.group(depth + 1)
		} else {
			items[i] = g.cond()
		}
	}
	return strings.Join(items, "|")
}

func (g *gen) group(depth int) string {
	terms := make([]string, 1+g.r.IntN(3))
	for i := range terms {
		terms[i] = g.term(depth)
	}
	return "(" + strings.Join(terms, "&") + ")"
}

func (g *gen) cond() string {
	f := pick(g, genFields)
	op := pick(g, f.ops)
	key := f.name
	if op != "" {
		key += "[" + op + "]"
	}
	if op == "null" || op == "notnull" {
		return key
	}

	n := 1
	switch {
	case op == "in" || op == "nin":
		n = 1 + g.r.IntN(3)
	case g.r.IntN(6) == 0:
		equality := op == "" || op == "eq" || op == "ne"
		if !equality || slices.Contains(f.ops, "in") {
			n = 2
		}
	}
	vals := make([]string, n)
	for i := range vals {
		vals[i] = url.QueryEscape(f.value(g, op))
	}
	s := key + "=" + strings.Join(vals, ",")
	if g.r.IntN(8) == 0 {
		s += "|" + url.QueryEscape(f.value(g, op))
	}
	return s
}

func (g *gen) text(op, s string) string {
	r := []rune(s)
	sub := func() []rune {
		i := g.r.IntN(len(r))
		return r[i : i+1+g.r.IntN(min(6, len(r)-i))]
	}
	switch op {
	case "contains":
		return string(sub())
	case "prefix":
		return string(r[:1+g.r.IntN(len(r))])
	case "suffix":
		return string(r[g.r.IntN(len(r)):])
	case "icontains", "ilike", "nilike":
		part := sub()
		for _, c := range part {
			if c > unicode.MaxASCII {
				part = []rune("o")
				break
			}
		}
		part = g.flipCase(part)
		if op == "icontains" {
			return string(part)
		}
		return g.pattern(part)
	case "like", "nlike":
		return g.pattern(sub())
	}
	return s
}

func (g *gen) pattern(r []rune) string {
	out := make([]rune, 0, len(r)+2)
	if g.r.IntN(2) == 0 {
		out = append(out, '%')
	}
	for _, c := range r {
		if g.r.IntN(5) == 0 {
			c = '_'
		}
		out = append(out, c)
	}
	if g.r.IntN(2) == 0 || out[len(out)-1] == '!' {
		out = append(out, '%')
	}
	return string(out)
}

func (g *gen) flipCase(r []rune) []rune {
	out := make([]rune, len(r))
	for i, c := range r {
		if g.r.IntN(2) == 0 {
			c = unicode.ToUpper(c)
		}
		out[i] = c
	}
	return out
}

func (g *gen) time(t time.Time) string {
	switch g.r.IntN(3) {
	case 0:
		return t.Format(time.DateOnly)
	case 1:
		return t.Add(time.Duration(g.r.IntN(3)-1) * time.Second).Format(time.RFC3339)
	}
	return t.Format(time.RFC3339)
}
