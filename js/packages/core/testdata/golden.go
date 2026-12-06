// Golden writes golden.json: query strings with the canonical form the Go
// parser and encoder give them, which the JS tests must reproduce.
//
//	go run ./js/packages/core/testdata/golden.go > js/packages/core/testdata/golden.json
package main

import (
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/AdamShannag/urlq"
)

type result struct {
	Raw       string `json:"raw"`
	Canonical string `json:"canonical,omitempty"`
	Syntax    bool   `json:"syntax,omitempty"`
}

func main() {
	schema := urlq.NewSchema(
		urlq.String("name").Sortable(),
		urlq.String("title").DefaultOp(urlq.IContains).Ops(urlq.Equality|urlq.Matching|urlq.Patterns),
		urlq.Int("age").Sortable().Nullable(),
		urlq.Float("score").Sortable(),
		urlq.Bool("active"),
		urlq.Time("created").Sortable().Nullable(),
		urlq.Enum("role", "admin", "member", "guest"),
		urlq.String("author.name").Column("a.name"),
		urlq.WithMaxDepth(4),
		urlq.WithTieBreak("id"),
		urlq.WithCursor(),
	)
	sorted, err := schema.Parse("sort=-created,name")
	if err != nil {
		panic(err)
	}
	cursor := sorted.Cursor(time.Date(2026, 3, 1, 10, 20, 30, 0, time.UTC), "jo", 42)
	raws := []string{
		"",
		"name=jo",
		"name[eq]=jo",
		"name[ne]=jo",
		"name=a,b,c",
		"name[ne]=a,b",
		"name[in]=x",
		"name[contains]=a,b",
		"name[nlike]=a%25,b_",
		"title=go",
		"title[eq]=go",
		"title=go,rust",
		"title[ilike]=%25go!_%25",
		"age[gte]=18&age[lt]=65",
		"age[null]",
		"age[notnull]&name=x",
		"age=1,2,3",
		"score[gt]=2.5",
		"score[lte]=-0.25",
		"active=true",
		"active=0",
		"active[ne]=T",
		"created[gte]=2026-01-31",
		"created[lt]=2026-03-01T10:20:30Z",
		"created[gt]=2026-03-01T10:20:30.5Z",
		"role=admin,member",
		"author.name[prefix]=An",
		"name=a|b",
		"name=a|name=b",
		"name=a|age=3",
		"name=a|b&age=3",
		"(name=a&age=1)|(name=b&age=2)",
		"(name=a|name=b)&(age=1|age=2)",
		"((name=a&age=1)|role=guest)&active=true",
		"(name=a&(age=1|age=2|score[gt]=1))|title=x",
		"name=a%26b%2Cc%7Cd%28e%29",
		"name=hello+world",
		"name=%C3%A6%C3%B8%C3%A5",
		"name=it's",
		"name=a:b@c/d;e*f$g!h~i",
		"sort=-age,name",
		"sort=+name",
		"limit=10&offset=30",
		"fields=name,age",
		"name=x&sort=-created&fields=name&limit=5&offset=5",
		"&&name=x&&",
		"name=(",
		"(name=a",
		"name[eq=a",
		"name=a)",
		"=a",
		"name",
		"age[null]=1",
		"sort=name&sort=age",
		"name=%zz",
		"(name=a&sort=age)",
		"sort=-created,name&limit=5&cursor=" + cursor,
		"name=x&cursor=" + cursor + "&sort=-created,name",
		"cursor=" + cursor,
		"cursor=" + cursor + "&offset=5&sort=-created,name",
	}
	out := struct {
		Schema *urlq.Schema `json:"schema"`
		Cases  []result     `json:"cases"`
	}{Schema: schema}
	for _, raw := range raws {
		r := result{Raw: raw}
		q, err := schema.Parse(raw)
		switch {
		case errors.Is(err, urlq.ErrSyntax):
			r.Syntax = true
		case err != nil:
			r.Syntax = false
			r.Canonical = "!" + err.Error()
		default:
			r.Canonical = schema.Encode(q)
		}
		out.Cases = append(out.Cases, r)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		panic(err)
	}
}
