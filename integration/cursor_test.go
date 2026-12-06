package integration

import (
	"cmp"
	"slices"
	"testing"

	"github.com/AdamShannag/urlq"
)

func TestCursorPages(t *testing.T) {
	sorts := []string{"", "sort=views", "sort=-views", "sort=score,-created", "sort=-created", "sort=author.name,-views", "sort=title_length"}
	filters := []string{"", "published=true", "views[gte]=10|status=draft"}
	byID := map[int64]post{}
	for _, p := range posts {
		byID[p.id] = p
	}

	for _, d := range databases {
		t.Run(d.name, func(t *testing.T) {
			for _, o := range orms {
				for _, sort := range sorts {
					for _, filter := range filters {
						for _, limit := range []string{"limit=1", "limit=3"} {
							base := filter + "&" + sort
							q, err := d.schema.Parse(base)
							if err != nil {
								t.Fatal(err)
							}
							want := expect(q, d.nullsFirst)

							var got []int64
							var pages [][]int64
							var lastQ *urlq.Query
							raw := base + "&" + limit
							for range len(posts) + 1 {
								q, err := d.schema.Parse(raw)
								if err != nil {
									t.Fatalf("%s: %v", raw, err)
								}
								ids, query, err := d.ids(t.Context(), o, q)
								if err != nil {
									t.Fatalf("%s: %v\n%s", o.name, err, query)
								}
								got = append(got, ids...)
								if len(ids) > 0 {
									pages = append(pages, ids)
									lastQ = q
								}
								if len(ids) < q.Limit {
									break
								}
								last := byID[ids[len(ids)-1]]
								next := *q
								next.After = sortValues(q, last)
								raw = d.schema.Encode(&next)
							}
							if !slices.Equal(got, want) {
								t.Errorf("%s %s %s: got %v, want %v", o.name, base, limit, got, want)
							}

							q = lastQ
							for i := len(pages) - 1; i > 0; i-- {
								prev := *q
								prev.After, prev.Before = sortValues(q, byID[pages[i][0]]), true
								q, err = d.schema.Parse(d.schema.Encode(&prev))
								if err != nil {
									t.Fatal(err)
								}
								ids, query, err := d.ids(t.Context(), o, q)
								if err != nil {
									t.Fatalf("%s: %v\n%s", o.name, err, query)
								}
								slices.Reverse(ids)
								if !slices.Equal(ids, pages[i-1]) {
									t.Errorf("%s %s %s back to page %d: got %v, want %v", o.name, base, limit, i-1, ids, pages[i-1])
									break
								}
							}
						}
					}
				}
			}
		})
	}
}

func sortValues(q *urlq.Query, p post) []any {
	values := make([]any, len(q.Sort))
	for i, k := range q.Sort {
		values[i] = postValue(cmp.Or(k.Field, "id"), p)
	}
	return values
}
