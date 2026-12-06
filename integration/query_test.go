package integration

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/AdamShannag/urlq"
)

var namedQueries = []struct {
	name, raw string
	want      []int64
}{
	{"everything", "", []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}},

	{"contains percent", "title[contains]=50%25", []int64{2}},
	{"contains underscore", "title[contains]=_", []int64{3, 11}},
	{"contains escape char", "title[contains]=!", []int64{4}},
	{"suffix question mark", "title[suffix]=%3F", []int64{11}},
	{"like wildcard underscore", "title[like]=%25_case%25", []int64{3}},
	{"nlike list is AND", "title[nlike]=%25o%25,%25a%25", []int64{8}},
	{"contains list is OR", "title[contains]=GO,Bang", []int64{4, 8}},

	{"contains is case-sensitive", "title[contains]=Go", []int64{1}},
	{"icontains", "title[icontains]=go", []int64{1, 8}},
	{"prefix", "title[prefix]=GO", []int64{8}},
	{"ilike", "title[ilike]=go%25", []int64{1, 8}},
	{"nilike", "title[nilike]=%25o%25", []int64{3, 4, 7, 12}},

	{"unicode, plus and ampersand", "title=Caf%C3%A9+culture+%26+code", []int64{5}},
	{"encoded pipe", "title[contains]=%7C", []int64{7}},
	{"encoded comma", "title[contains]=%2C", []int64{6, 10}},
	{"encoded parens", "title[contains]=%28and+parens%29", []int64{6}},
	{"encoded plus", "title[contains]=Plus%2Bsigns", []int64{12}},
	{"plus is a space", "title[contains]=Plus+signs", []int64{}},

	{"| binds tighter than &", "status=draft|views[gt]=1000&published=true", []int64{1, 8, 9}},
	{"group", "(status=draft&views[lt]=10)|score[gte]=4.75", []int64{3, 4, 9, 11}},
	{
		"nested groups",
		"((author.name=alice|author.name=carol)&(score[gt]=4|views[lt]=200))|(city=oslo&status=published)",
		[]int64{1, 5, 8, 9, 11},
	},
	{"deep nesting", "((((((status=published))))))&views[gt]=4000", []int64{8}},
	{"bare value repeats field", "author.name=alice|bob", []int64{1, 2, 3, 4, 9, 10}},
	{"list is IN", "status=draft,archived", []int64{3, 5, 7, 10, 11}},
	{"nin", "status[nin]=draft,archived", []int64{1, 2, 4, 6, 8, 9, 12}},

	{"null", "deleted[null]", []int64{1, 2, 3, 4, 6, 7, 8, 9, 11, 12}},
	{"notnull", "deleted[notnull]", []int64{5, 10}},
	{"ne skips NULL", "author.email[ne]=alice@example.com", []int64{5, 6, 11}},
	{"join and notnull", "author.country=no&author.email[notnull]", []int64{1, 2, 5, 6, 9, 11}},

	{"json expression", "city=oslo", []int64{1, 5, 8}},
	{"json expression null", "city[null]", []int64{3, 7, 11}},
	{"json expression nin skips NULL", "city[nin]=oslo,bergen", []int64{4, 6, 10, 12}},
	{"length counts characters", "title_length=19", []int64{5}},
	{"longest title", "sort=-title_length&limit=1", []int64{10}},

	{"exists", "comments.likes[gt]=40", []int64{4, 8}},
	{"exists twice", "comments.body[icontains]=go&comments.likes[gte]=98", []int64{8}},
	{"exists conditions are separate", "comments.likes[gt]=10&comments.likes[lt]=3", []int64{9}},

	{"date range", "created[gte]=2026-03-01&created[lt]=2026-05-01", []int64{5, 6, 7, 8}},
	{"timestamp", "created[gt]=2026-04-30T23:59:58Z", []int64{8, 9, 10, 11, 12}},
	{"bool", "published=false", []int64{3, 5, 7, 10, 11}},
	{"float range", "score[gte]=3.25&score[lte]=3.75", []int64{2, 5, 12}},

	{"sort desc", "sort=-views&limit=3", []int64{8, 9, 1}},
	{"sort and offset", "sort=score&limit=3&offset=2", []int64{3, 8, 10}},
	{"sort by join", "sort=author.name,-created&limit=4", []int64{9, 2, 1, 10}},
}

func TestNamedQueries(t *testing.T) {
	for _, d := range databases {
		t.Run(d.name, func(t *testing.T) {
			for _, tc := range namedQueries {
				t.Run(tc.name, func(t *testing.T) {
					q, err := d.schema.Parse(tc.raw)
					if err != nil {
						t.Fatal(err)
					}
					if ref := expect(q, d.nullsFirst); !slices.Equal(ref, tc.want) {
						t.Fatalf("reference gives %v, test wants %v", ref, tc.want)
					}
					for _, o := range orms {
						got, query, err := d.ids(t.Context(), o, q)
						if err != nil {
							t.Errorf("%s: %v\n%s", o.name, err, query)
							continue
						}
						if !slices.Equal(got, tc.want) {
							t.Errorf("%s: got %v, want %v\n%s", o.name, got, tc.want, query)
						}
					}
				})
			}
		})
	}
}

func TestRandomQueries(t *testing.T) {
	seed := uint64(envInt("URLQ_SEED", 1))
	n := envInt("URLQ_QUERIES", 500)
	t.Logf("seed %d, %d queries", seed, n)

	g := newGen(seed)
	raws := make([]string, n)
	for i := range raws {
		raws[i] = g.query()
	}

	for _, d := range databases {
		t.Run(d.name, func(t *testing.T) {
			failures, matched := 0, 0
			for _, raw := range raws {
				q, err := d.schema.Parse(raw)
				if err != nil {
					t.Fatalf("generated query does not parse: %v\n%s", err, raw)
				}
				want := expect(q, d.nullsFirst)
				if len(want) > 0 {
					matched++
				}
				for _, o := range orms {
					got, query, err := d.ids(t.Context(), o, q)
					if err == nil && slices.Equal(got, want) {
						continue
					}
					failures++
					if failures <= 10 {
						t.Errorf("%s\nquery: %s\nsql:   %s\ngot %v (err %v), want %v", o.name, raw, query, got, err, want)
					}
				}
			}
			if failures > 10 {
				t.Errorf("%d more failures", failures-10)
			}
			if matched < n/3 {
				t.Errorf("only %d of %d queries matched any rows", matched, n)
			}
		})
	}
}

func TestSelectFields(t *testing.T) {
	want := map[string]string{"id": "2", "title": "50% off: a pricing story", "city": "bergen"}
	for _, d := range databases {
		q, err := d.schema.Parse("fields=title,city&id=2")
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range orms {
			t.Run(d.name+"/"+o.name, func(t *testing.T) {
				query, args, err := o.project(d.name, q)
				if err != nil {
					t.Fatal(err)
				}
				row, err := scanRow(t.Context(), d, query, args)
				if err != nil {
					t.Fatalf("%v\n%s", err, query)
				}
				for col, v := range want {
					if row[col] != v {
						t.Errorf("%s = %q, want %q\n%s", col, row[col], v, query)
					}
				}
			})
		}
	}
}

func scanRow(ctx context.Context, d *database, query string, args []any) (map[string]string, error) {
	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		return nil, cmp.Or(rows.Err(), os.ErrNotExist)
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	row := make(map[string]string, len(cols))
	for i, c := range cols {
		c = c[strings.LastIndexByte(c, '.')+1:]
		switch v := vals[i].(type) {
		case []byte:
			row[c] = string(v)
		case string:
			row[c] = v
		case nil:
		default:
			row[c] = fmt.Sprint(v)
		}
	}
	return row, nil
}

func TestOffsetWithoutLimit(t *testing.T) {
	s := urlq.NewSchema(urlq.Int("id").Column("p.id").Sortable(), urlq.WithTieBreak("p.id"))
	q, err := s.Parse("offset=10")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range databases {
		for _, o := range orms {
			got, query, err := d.ids(t.Context(), o, q)
			if err != nil || !slices.Equal(got, []int64{11, 12}) {
				t.Errorf("%s/%s: got %v, %v\n%s", d.name, o.name, got, err, query)
			}
		}
	}
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return def
}
