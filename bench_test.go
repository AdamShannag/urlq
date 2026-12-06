package urlq_test

import (
	"strings"
	"testing"

	"github.com/AdamShannag/urlq"
)

const (
	simpleQuery  = "name=jo&age[gte]=18&sort=-age&limit=10"
	complexQuery = "name[icontains]=jo&(age[gte]=18|role=admin,member)&created[gt]=2026-01-01" +
		"&(score[lt]=9.5|active=true)&name=a|b|c&sort=-created,name&fields=name,age&limit=50&offset=100"
)

func BenchmarkParse(b *testing.B) {
	for _, bc := range []struct{ name, q string }{
		{"simple", simpleQuery},
		{"complex", complexQuery},
		{"wide", strings.Repeat("name=a&", 60) + "limit=5"},
		{"deep", strings.Repeat("(", 8) + "name=a|age=1" + strings.Repeat(")", 8)},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(bc.q)))
			for b.Loop() {
				if _, err := users.Parse(bc.q); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkEncode(b *testing.B) {
	q, err := users.Parse(complexQuery)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = users.Encode(q)
	}
}

type count struct{ n int }

func (c *count) Cond(*urlq.Cond) (int, error)  { c.n++; return 1, nil }
func (c *count) Group(_ bool, items []int) int { return len(items) }

func BenchmarkBuild(b *testing.B) {
	q, err := users.Parse(complexQuery)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := urlq.Build(q.Filter, &count{}); err != nil {
			b.Fatal(err)
		}
	}
}
