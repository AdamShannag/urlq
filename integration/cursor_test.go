package integration

import (
	"cmp"
	"slices"
	"testing"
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
								if len(ids) < q.Limit {
									break
								}
								last := byID[ids[len(ids)-1]]
								next := *q
								next.After = make([]any, len(q.Sort))
								for i, k := range q.Sort {
									next.After[i] = postValue(cmp.Or(k.Field, "id"), last)
								}
								raw = d.schema.Encode(&next)
							}
							if !slices.Equal(got, want) {
								t.Errorf("%s %s %s: got %v, want %v", o.name, base, limit, got, want)
							}
						}
					}
				}
			}
		})
	}
}
