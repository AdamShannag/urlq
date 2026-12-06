package urlq_test

import (
	"database/sql"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/AdamShannag/urlq"
)

type audit struct {
	Created time.Time  `db:"created_at" urlq:"created,sort"`
	Deleted *time.Time `db:"deleted_at" urlq:"deleted"`
}

type article struct {
	audit
	ID       int64           `db:"id" urlq:"id,sort,hidden"`
	Title    string          `db:"title" urlq:"title,ops=equality|matching|patterns"`
	Status   string          `db:"status" urlq:"status,enum=draft|published"`
	Score    float32         `urlq:",default=gte"`
	Views    uint            `json:"view_count" urlq:""`
	Draft    bool            `urlq:"draft"`
	Author   sql.NullString  `db:"name" urlq:"author,column=a.name"`
	Rating   sql.Null[int16] `urlq:"rating"`
	Body     string          `db:"body"`
	Internal string          `urlq:"-"`
}

var articles = urlq.NewSchema(urlq.FieldsOf[article]().Table("p"), urlq.WithTieBreak("-p.id"))

func TestFieldsOf(t *testing.T) {
	byName := map[string]urlq.FieldInfo{}
	var names []string
	for f := range articles.Fields() {
		byName[f.Name] = f
		names = append(names, f.Name)
	}
	want := []string{"created", "deleted", "id", "title", "status", "score", "view_count", "draft", "author", "rating"}
	if !slices.Equal(names, want) {
		t.Fatalf("fields %v, want %v", names, want)
	}

	for _, tc := range []struct {
		name string
		typ  reflect.Type
		ops  urlq.OpSet
	}{
		{"created", reflect.TypeFor[time.Time](), urlq.Comparison},
		{"deleted", reflect.TypeFor[time.Time](), urlq.Comparison | urlq.Nullable},
		{"title", reflect.TypeFor[string](), urlq.Equality | urlq.Matching | urlq.Patterns},
		{"status", reflect.TypeFor[string](), urlq.Equality},
		{"score", reflect.TypeFor[float64](), urlq.Comparison},
		{"view_count", reflect.TypeFor[int64](), urlq.Comparison},
		{"draft", reflect.TypeFor[bool](), urlq.Ops(urlq.Eq, urlq.Ne)},
		{"author", reflect.TypeFor[string](), urlq.Equality | urlq.Matching | urlq.Nullable},
		{"rating", reflect.TypeFor[int64](), urlq.Comparison | urlq.Nullable},
	} {
		f := byName[tc.name]
		if f.Type != tc.typ || f.Ops != tc.ops {
			t.Errorf("%s: type %v ops %b, want %v %b", tc.name, f.Type, f.Ops, tc.typ, tc.ops)
		}
	}
	if f := byName["id"]; !f.Sortable || f.Selectable {
		t.Errorf("id: sortable %v selectable %v", f.Sortable, f.Selectable)
	}
	if byName["score"].DefaultOp != urlq.Gte {
		t.Errorf("score default op %v", byName["score"].DefaultOp)
	}

	q, err := articles.Parse("title[prefix]=Go&author=ann&deleted[null]&score=4&sort=-created")
	if err != nil {
		t.Fatal(err)
	}
	var columns []string
	for c := range q.Conds() {
		columns = append(columns, c.Column)
	}
	if want := []string{"p.title", "a.name", "p.deleted_at", "p.score"}; !slices.Equal(columns, want) {
		t.Errorf("columns %v, want %v", columns, want)
	}
	if c := slices.Collect(q.Conds())[3]; c.Op != urlq.Gte {
		t.Errorf("score=4 used %v, want the default gte", c.Op)
	}

	if _, err := articles.Parse("status=archived"); !errors.Is(err, urlq.ErrValue) {
		t.Errorf("enum accepted a value outside it: %v", err)
	}
}

func TestFieldsOfPanics(t *testing.T) {
	type unknownOption struct {
		A string `urlq:"a,srot"`
	}
	type badType struct {
		A []string `urlq:"a"`
	}
	type badOp struct {
		A string `urlq:"a,ops=equality|bogus"`
	}
	type enumOnInt struct {
		A int `urlq:"a,enum=1|2"`
	}
	type unexported struct {
		a string `urlq:"a"`
	}
	_ = unexported{a: "tagged but unexported"}
	tests := map[string]urlq.Option{
		"unknown option": urlq.FieldsOf[unknownOption](),
		"bad type":       urlq.FieldsOf[badType](),
		"bad operator":   urlq.FieldsOf[badOp](),
		"enum on int":    urlq.FieldsOf[enumOnInt](),
		"unexported":     urlq.FieldsOf[unexported](),
		"not a struct":   urlq.FieldsOf[string](),
	}
	for name, opt := range tests {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected a panic")
				}
			}()
			urlq.NewSchema(opt)
		})
	}
}

func TestTieBreak(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want []urlq.Sort
	}{
		{"", []urlq.Sort{{Column: "p.id", Desc: true}}},
		{"sort=created", []urlq.Sort{
			{Field: "created", Column: "p.created_at"},
			{Column: "p.id", Desc: true},
		}},
		{"sort=id", []urlq.Sort{{Field: "id", Column: "p.id"}}},
	} {
		q, err := articles.Parse(tc.raw)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(q.Sort, tc.want) {
			t.Errorf("%q: sort %+v, want %+v", tc.raw, q.Sort, tc.want)
		}
		if got := articles.Encode(q); got != tc.raw {
			t.Errorf("%q encodes as %q: the tie-break leaked into the query string", tc.raw, got)
		}
	}

	s := urlq.NewSchema(urlq.Int("n").Sortable(), urlq.WithDefaultSort("n"), urlq.WithTieBreak("id"))
	for range 3 {
		q, _ := s.Parse("")
		if len(q.Sort) != 2 {
			t.Fatalf("sort %+v", q.Sort)
		}
	}
}

func TestAlwaysSelect(t *testing.T) {
	s := urlq.NewSchema(
		urlq.Int("id").Column("p.id"),
		urlq.String("title").Column("p.title"),
		urlq.String("city"),
		urlq.WithAlwaysSelect("p.id", "p.tenant_id"),
	)
	for _, tc := range []struct {
		raw  string
		want []urlq.Ref
	}{
		{"", nil},
		{"fields=title,city", []urlq.Ref{
			{Column: "p.id"},
			{Column: "p.tenant_id"},
			{Field: "title", Column: "p.title"},
			{Field: "city", Column: "city"},
		}},
		{"fields=id,title", []urlq.Ref{
			{Column: "p.tenant_id"},
			{Field: "id", Column: "p.id"},
			{Field: "title", Column: "p.title"},
		}},
	} {
		q, err := s.Parse(tc.raw)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(q.Select, tc.want) {
			t.Errorf("%q: select %+v, want %+v", tc.raw, q.Select, tc.want)
		}
		if got := s.Encode(q); got != tc.raw {
			t.Errorf("%q encodes as %q: kept columns leaked into the query string", tc.raw, got)
		}
	}

	defer func() {
		if recover() == nil {
			t.Error("an empty column should panic")
		}
	}()
	urlq.NewSchema(urlq.WithAlwaysSelect(""))
}
