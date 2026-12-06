package urlq_test

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/AdamShannag/urlq"
)

type role string

var users = urlq.NewSchema(
	urlq.String("name").Ops(urlq.Equality|urlq.Matching|urlq.Patterns).Nullable().Sortable(),
	urlq.Int("age").Check(urlq.Between[int64](0, 150)).Sortable(),
	urlq.Float("score"),
	urlq.Bool("active"),
	urlq.Time("created").Column("u.created_at").Sortable(),
	urlq.Enum[role]("role", "admin", "member", "guest"),
	urlq.String("email").Hidden().Ops(urlq.Ops(urlq.Eq)),
	urlq.String("title").DefaultOp(urlq.IContains),
	urlq.WithLimit(20, 100),
	urlq.WithMaxOffset(1000),
)

func TestParse(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"", "limit=20"},
		{"name=jo", "name=jo&limit=20"},
		{"name=a,b", "name[in]=a,b&limit=20"},
		{"name[ne]=a,b", "name[nin]=a,b&limit=20"},
		{"age[gte]=18&age[lt]=65", "age[gte]=18&age[lt]=65&limit=20"},
		{"name=a|b", "name=a|name=b&limit=20"},
		{"name=a|age=3", "name=a|age=3&limit=20"},
		{"name[prefix]=a|b", "name[prefix]=a|name[prefix]=b&limit=20"},
		{"(name=a&age=3)|role=admin", "(name=a&age=3)|role=admin&limit=20"},
		{"((name=a|name=b)&age=1)", "name=a|name=b&age=1&limit=20"},
		{"name=a|b&age=1", "name=a|name=b&age=1&limit=20"},
		{"title=foo", "title[icontains]=foo&limit=20"},
		{"name[contains]=a,b", "name[contains]=a|name[contains]=b&limit=20"},
		{"name[nilike]=a,b", "name[nilike]=a&name[nilike]=b&limit=20"},
		{"name=x&(name[nilike]=a,b|age=1)", "name=x&(name[nilike]=a&name[nilike]=b)|age=1&limit=20"},
		{"name[null]", "name[null]&limit=20"},
		{"name[notnull]=", "name[notnull]&limit=20"},
		{"name=R%26D", "name=R%26D&limit=20"},
		{"name=a%2Cb", "name=a%2Cb&limit=20"},
		{"name=Acme+(UK)", "name=Acme+%28UK%29&limit=20"},
		{"created[gte]=2026-01-31", "created[gte]=2026-01-31T00:00:00Z&limit=20"},
		{"score[lt]=1.5&active=true", "score[lt]=1.5&active=true&limit=20"},
		{"&&name=a&", "name=a&limit=20"},
		{"sort=-age,+name&limit=5&offset=10&fields=name,age", "sort=-age,name&fields=name,age&limit=5&offset=10"},
		{"sort=&fields=&limit=&offset=&name=a", "name=a&limit=20"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			q, err := users.Parse(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if got := users.Encode(q); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		in   string
		kind error
		pos  int
	}{
		{"nope=1", urlq.ErrField, 0},
		{"name=a&age=abc", urlq.ErrValue, 11},
		{"age=1,200", urlq.ErrValue, 6},
		{"role=boss", urlq.ErrValue, 5},
		{"name[gt]=a", urlq.ErrOperator, 0},
		{"name[wat]=a", urlq.ErrOperator, 5},
		{"age[contains]=1", urlq.ErrOperator, 0},
		{"active=true,false", urlq.ErrOperator, 7},
		{"name=%zz", urlq.ErrValue, 5},
		{"name[null]=x", urlq.ErrValue, 11},
		{"age", urlq.ErrSyntax, 3},
		{"name[eq=a", urlq.ErrSyntax, 4},
		{"(name=a", urlq.ErrSyntax, 0},
		{"(name=a))", urlq.ErrSyntax, 8},
		{"name=a|", urlq.ErrSyntax, 7},
		{"name=1|limit=2", urlq.ErrSyntax, 7},
		{"limit=1&limit=2", urlq.ErrSyntax, 8},
		{"limit=101", urlq.ErrLimit, 6},
		{"limit=0", urlq.ErrValue, 6},
		{"limit=-1", urlq.ErrValue, 6},
		{"offset=1001", urlq.ErrLimit, 7},
		{"sort=score", urlq.ErrField, 5},
		{"sort=age,nope", urlq.ErrField, 9},
		{"sort=age,", urlq.ErrField, 9},
		{"fields=email", urlq.ErrField, 7},
		{strings.Repeat("(", 9) + "name=a" + strings.Repeat(")", 9), urlq.ErrLimit, 8},
		{strings.Repeat("name=a&", 65), urlq.ErrLimit, 64*7 + 5},
		{"name=" + strings.Repeat("a,", 100) + "a", urlq.ErrLimit, 5},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			_, err := users.Parse(tt.in)
			if !errors.Is(err, tt.kind) {
				t.Fatalf("got %v, want %v", err, tt.kind)
			}
			e, ok := errors.AsType[*urlq.Error](err)
			if !ok {
				t.Fatalf("%T is not *urlq.Error", err)
			}
			if e.Pos != tt.pos {
				t.Errorf("pos %d, want %d (%v)", e.Pos, tt.pos, err)
			}
		})
	}
}

func TestErrorKeepsCause(t *testing.T) {
	_, err := users.Parse("age=12x")
	if _, ok := errors.AsType[*strconv.NumError](err); !ok {
		t.Errorf("cause lost: %v", err)
	}
}

func TestValues(t *testing.T) {
	q, err := users.Parse("age=30&role=admin,member&created[gt]=2026-01-01")
	if err != nil {
		t.Fatal(err)
	}

	if age, ok := q.Value[int64]("age"); !ok || age != 30 {
		t.Errorf("Value[int64](age) = %v, %v", age, ok)
	}
	if _, ok := q.Value[string]("age"); ok {
		t.Error("Value[string](age) should not match an int64")
	}
	if got := q.Values[role]("role"); len(got) != 2 || got[0] != "admin" || got[1] != "member" {
		t.Errorf("Values[role](role) = %v", got)
	}
	if _, ok := q.Value[time.Time]("created"); ok {
		t.Error("Value should ignore operators other than eq and in")
	}
	if !q.Has("created") || q.Has("name") {
		t.Error("Has is wrong")
	}
}

func TestAnd(t *testing.T) {
	q, err := users.Parse("name=a|name=b")
	if err != nil {
		t.Fatal(err)
	}
	q.And(urlq.Where("tenant_id", urlq.Eq, int64(7)))

	g, ok := q.Filter.(*urlq.Group)
	if !ok || g.Or || len(g.Nodes) != 2 {
		t.Fatalf("filter = %#v", q.Filter)
	}
	if inner, ok := g.Nodes[0].(*urlq.Group); !ok || !inner.Or {
		t.Errorf("user filter should stay an OR group, got %#v", g.Nodes[0])
	}

	empty := &urlq.Query{}
	empty.And(urlq.Where("tenant_id", urlq.Eq, int64(7)))
	if _, ok := empty.Filter.(*urlq.Cond); !ok {
		t.Errorf("And on an empty filter should yield the condition, got %#v", empty.Filter)
	}
}

func TestColumnsAreResolved(t *testing.T) {
	q, err := users.Parse("created[gte]=2026-01-01&sort=-created&fields=created")
	if err != nil {
		t.Fatal(err)
	}
	c := q.Filter.(*urlq.Cond)
	if c.Field != "created" || c.Column != "u.created_at" {
		t.Errorf("cond ref = %+v", c.Ref)
	}
	if q.Sort[0].Column != "u.created_at" || !q.Sort[0].Desc {
		t.Errorf("sort = %+v", q.Sort[0])
	}
	if q.Select[0].Column != "u.created_at" {
		t.Errorf("select = %+v", q.Select[0])
	}
}

func TestIgnoreUnknown(t *testing.T) {
	s := urlq.NewSchema(urlq.String("name"), urlq.IgnoreUnknown())

	q, err := s.Parse("page=2&name=a&token=x%26y")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Encode(q); got != "name=a" {
		t.Errorf("got %s", got)
	}

	if _, err := s.Parse("name=a|page=2"); !errors.Is(err, urlq.ErrField) {
		t.Errorf("unknown key inside an OR must fail, got %v", err)
	}
}

func TestKeysAndDefaults(t *testing.T) {
	s := urlq.NewSchema(
		urlq.String("sort").Sortable(),
		urlq.Int("id").Sortable(),
		urlq.WithKeys(urlq.Keys{Sort: "_sort"}),
		urlq.WithDefaultSort("-id,sort"),
	)

	q, err := s.Parse("sort=x")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Encode(q); got != "sort=x&_sort=-id,sort" {
		t.Errorf("got %s", got)
	}
	if q.Limit != 0 {
		t.Errorf("no WithLimit means no limit, got %d", q.Limit)
	}
}

func TestDefaultSortIsCopied(t *testing.T) {
	s := urlq.NewSchema(urlq.Int("id").Sortable(), urlq.WithDefaultSort("id"))
	q, _ := s.Parse("")
	q.Sort[0].Desc = true
	q2, _ := s.Parse("")
	if q2.Sort[0].Desc {
		t.Error("mutating one result changed the schema default")
	}
}

func TestNewSchemaPanics(t *testing.T) {
	tests := map[string][]urlq.Option{
		"duplicate":        {urlq.String("a"), urlq.Int("a")},
		"reserved":         {urlq.String("limit")},
		"syntax in name":   {urlq.String("a[b]")},
		"match on int":     {urlq.Int("a").Ops(urlq.Matching)},
		"bad default op":   {urlq.Int("a").DefaultOp(urlq.Contains)},
		"default > max":    {urlq.WithLimit(50, 10)},
		"bad default sort": {urlq.Int("a"), urlq.WithDefaultSort("a")},
		"? in expr":        {urlq.String("a").Expr("data ? 'a'")},
		"? in exists":      {urlq.Int("a").Exists("t", "t.x = ?")},
		"empty exists":     {urlq.Int("a").Exists("t", "")},
		"sortable exists":  {urlq.Int("a").Exists("t", "t.id = u.id").Sortable()},
	}
	for name, opts := range tests {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected a panic")
				}
			}()
			urlq.NewSchema(opts...)
		})
	}
}

func TestFieldChangesAfterSchemaDoNotLeak(t *testing.T) {
	f := urlq.Int("n")
	s := urlq.NewSchema(f)
	f.Check(urlq.Between[int64](0, 1)).Column("other")

	q, err := s.Parse("n=5")
	if err != nil {
		t.Fatalf("check added later leaked into the schema: %v", err)
	}
	if q.Filter.(*urlq.Cond).Column != "n" {
		t.Error("column changed later leaked into the schema")
	}
}

func TestPattern(t *testing.T) {
	tests := []struct {
		op   urlq.Op
		in   string
		want string
	}{
		{urlq.Contains, "50%_off!", "%50!%!_off!!%"},
		{urlq.IContains, "a", "%a%"},
		{urlq.Prefix, "a_", "a!_%"},
		{urlq.Suffix, "a", "%a"},
		{urlq.Like, "a%", "a%"},
	}
	for _, tt := range tests {
		if got := urlq.Pattern(tt.op, tt.in); got != tt.want {
			t.Errorf("Pattern(%s, %q) = %q, want %q", tt.op, tt.in, got, tt.want)
		}
	}
	if got := urlq.Pattern(urlq.Prefix, "_"); got != string(urlq.LikeEscape)+"_%" {
		t.Errorf("Pattern does not escape with LikeEscape: %q", got)
	}
}

func TestMaxValues(t *testing.T) {
	s := urlq.NewSchema(urlq.Int("id"), urlq.WithMaxValues(2))
	if _, err := s.Parse("id=1,2"); err != nil {
		t.Errorf("two values: %v", err)
	}
	if _, err := s.Parse("id=1,2,3"); !errors.Is(err, urlq.ErrLimit) {
		t.Errorf("three values: %v, want ErrLimit", err)
	}
}

func TestParseOp(t *testing.T) {
	for op := urlq.Eq; op <= urlq.NotNull; op++ {
		got, ok := urlq.ParseOp(op.String())
		if !ok || got != op {
			t.Errorf("ParseOp(%q) = %v, %v", op.String(), got, ok)
		}
	}
	if _, ok := urlq.ParseOp("invalid"); ok {
		t.Error(`ParseOp("invalid") should fail`)
	}
}

func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		"name=a|b&age[gte]=1",
		"(name=a&(age=1|age=2))|role=admin",
		"sort=-age&limit=5&offset=1&fields=name",
		"name[contains]=a%2Cb,c",
		"title=x&name[null]&created[lt]=2026-01-01T10:00:00Z",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, in string) {
		q, err := users.Parse(in)
		if err != nil {
			if _, ok := errors.AsType[*urlq.Error](err); !ok {
				t.Fatalf("error is %T, not *urlq.Error", err)
			}
			return
		}
		enc := users.Encode(q)
		q2, err := users.Parse(enc)
		if err != nil {
			t.Fatalf("Encode output does not parse: %q -> %q: %v", in, enc, err)
		}
		if again := users.Encode(q2); again != enc {
			t.Fatalf("round trip changed the query:\n%q\n%q", enc, again)
		}
	})
}

var related = urlq.NewSchema(
	urlq.String("city").Expr("meta->>'city'").Sortable(),
	urlq.Int("orders.total").Column("o.total").Exists("orders o", "o.user_id = u.id"),
)

func TestExprAndExistsRefs(t *testing.T) {
	q, err := related.Parse("city=Oslo&orders.total[gt]=5&sort=city&fields=city")
	if err != nil {
		t.Fatal(err)
	}
	var conds []*urlq.Cond
	for c := range q.Conds() {
		conds = append(conds, c)
	}
	city, total := conds[0], conds[1]
	if city.Ref != (urlq.Ref{Field: "city", Expr: "meta->>'city'"}) || city.Exists != nil {
		t.Errorf("city: %+v", city)
	}
	if total.Column != "o.total" || *total.Exists != (urlq.Subquery{From: "orders o", Where: "o.user_id = u.id"}) {
		t.Errorf("orders.total: %+v", total)
	}
	if q.Sort[0].Expr == "" || q.Select[0].Expr == "" {
		t.Errorf("sort and select lost the expression: %+v %+v", q.Sort, q.Select)
	}

	if _, err := related.Parse("fields=orders.total"); !errors.Is(err, urlq.ErrField) {
		t.Errorf("selecting an Exists field: got %v, want ErrField", err)
	}
}

func TestBuildNeedsExistsBuilder(t *testing.T) {
	q, err := related.Parse("orders.total[gt]=5")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := urlq.Build(q.Filter, &count{}); err == nil {
		t.Error("a builder without Exists rendered an Exists field")
	}
	n, err := urlq.Build(q.Filter, &existsCount{})
	if err != nil || n != 2 {
		t.Errorf("got %d, %v; want the Exists wrapper to run", n, err)
	}
}

type existsCount struct{ count }

func (*existsCount) Exists(_ *urlq.Subquery, cond int) int { return cond + 1 }

func TestFieldsInfo(t *testing.T) {
	var got []urlq.FieldInfo
	for f := range related.Fields() {
		got = append(got, f)
	}
	want := []urlq.FieldInfo{
		{Name: "city", Type: reflect.TypeFor[string](), Ops: urlq.Equality | urlq.Matching, DefaultOp: urlq.Eq, Sortable: true, Selectable: true},
		{Name: "orders.total", Type: reflect.TypeFor[int64](), Ops: urlq.Comparison, DefaultOp: urlq.Eq},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if def, maxLimit, off := users.Limits(); def != 20 || maxLimit != 100 || off != 1000 {
		t.Errorf("Limits() = %d, %d, %d", def, maxLimit, off)
	}
}

func TestOpSetAll(t *testing.T) {
	got := slices.Collect(urlq.Ops(urlq.Suffix, urlq.Eq, urlq.NotNull).All())
	if want := []urlq.Op{urlq.Eq, urlq.Suffix, urlq.NotNull}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestPaging(t *testing.T) {
	for _, tc := range []struct {
		limit, offset         int
		wantLimit, wantOffset int64
	}{
		{0, 0, 0, 0},
		{10, 0, 10, 0},
		{10, 20, 10, 20},
		{0, 20, math.MaxInt64, 20},
	} {
		q := &urlq.Query{Limit: tc.limit, Offset: tc.offset}
		if l, o := q.Paging(); l != tc.wantLimit || o != tc.wantOffset {
			t.Errorf("Paging(%d, %d) = %d, %d", tc.limit, tc.offset, l, o)
		}
	}
}

func TestEncodeLeavesOutServerFilters(t *testing.T) {
	q, err := users.Parse("name=jo|ann&sort=-age")
	if err != nil {
		t.Fatal(err)
	}
	q.And(urlq.Where("u.tenant_id", urlq.Eq, int64(7)))
	q.And(urlq.Or(urlq.Where("u.deleted_at", urlq.IsNull), urlq.Where("u.archived", urlq.Eq, false)))

	link := users.Encode(q)
	if want := "name=jo|name=ann&sort=-age&limit=20"; link != want {
		t.Fatalf("Encode = %q, want %q", link, want)
	}
	if _, err := users.Parse(link); err != nil {
		t.Errorf("the link does not parse: %v", err)
	}
}

func TestBadEscapeInReservedLists(t *testing.T) {
	for _, raw := range []string{"sort=%zz", "fields=name,%zz"} {
		if _, err := users.Parse(raw); !errors.Is(err, urlq.ErrSyntax) {
			t.Errorf("%s: got %v, want ErrSyntax", raw, err)
		}
	}
}
