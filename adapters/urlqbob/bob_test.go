package urlqbob_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/mysql"
	mydialect "github.com/stephenafamo/bob/dialect/mysql/dialect"
	mysm "github.com/stephenafamo/bob/dialect/mysql/sm"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/dialect"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/stephenafamo/bob/dialect/sqlite"
	litedialect "github.com/stephenafamo/bob/dialect/sqlite/dialect"
	litesm "github.com/stephenafamo/bob/dialect/sqlite/sm"

	"github.com/AdamShannag/urlq"
	urlqbob "github.com/AdamShannag/urlq/adapters/urlqbob"
)

var users = urlq.NewSchema(
	urlq.String("name").Ops(urlq.Equality|urlq.Matching|urlq.Patterns).Sortable(),
	urlq.Int("age").Sortable(),
	urlq.Time("created").Column("u.created_at").Sortable().Nullable(),
	urlq.Enum("role", "admin", "member"),
	urlq.WithLimit(20, 100),
)

func Example() {
	q, err := users.Parse("name[icontains]=jo&(age[gte]=18|role=admin,member)&sort=-created&limit=10")
	if err != nil {
		panic(err)
	}
	mod, err := urlqbob.Mod[*dialect.SelectQuery](q)
	if err != nil {
		panic(err)
	}

	sql, args, err := psql.Select(sm.From("users"), mod).Build(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Join(strings.Fields(sql), " "))
	fmt.Println(args)
	// Output:
	// SELECT * FROM users WHERE (LOWER("name") LIKE LOWER($1) ESCAPE '!' AND ("age" >= $2 OR "role" IN ($3, $4))) ORDER BY "u"."created_at" DESC LIMIT 10
	// [%jo% 18 admin member]
}

func where(t *testing.T, raw string) (string, []any) {
	t.Helper()
	q, err := users.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	e, err := urlqbob.Where(q)
	if err != nil {
		t.Fatal(err)
	}
	return render(t, e)
}

func render(t *testing.T, e bob.Expression) (string, []any) {
	t.Helper()
	var b strings.Builder
	args, err := e.WriteSQL(context.Background(), &b, dialect.Dialect, 1)
	if err != nil {
		t.Fatal(err)
	}
	return b.String(), args
}

func TestOperators(t *testing.T) {
	tests := []struct {
		in, sql string
		args    []any
	}{
		{"name=a", `"name" = $1`, []any{"a"}},
		{"name[ne]=a", `"name" <> $1`, []any{"a"}},
		{"age[gt]=1", `"age" > $1`, []any{int64(1)}},
		{"age[lte]=1", `"age" <= $1`, []any{int64(1)}},
		{"name[nin]=a,b", `"name" NOT IN ($1, $2)`, []any{"a", "b"}},
		{"created[null]", `"u"."created_at" IS NULL`, nil},
		{"created[notnull]", `"u"."created_at" IS NOT NULL`, nil},
		{"name[prefix]=50%25", `"name" LIKE $1 ESCAPE '!'`, []any{"50!%%"}},
		{"name[nlike]=a%25", `"name" NOT LIKE $1 ESCAPE '!'`, []any{"a%"}},
		{"name[nilike]=a%25", `LOWER("name") NOT LIKE LOWER($1) ESCAPE '!'`, []any{"a%"}},
		{"name[contains]=a,b", `("name" LIKE $1 ESCAPE '!' OR "name" LIKE $2 ESCAPE '!')`, []any{"%a%", "%b%"}},
		{"name=a&(age=1|age=2)", `("name" = $1 AND ("age" = $2 OR "age" = $3))`, []any{"a", int64(1), int64(2)}},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			sql, args := where(t, tt.in)
			if sql != tt.sql {
				t.Errorf("sql\n got  %s\n want %s", sql, tt.sql)
			}
			if fmt.Sprint(args) != fmt.Sprint(tt.args) {
				t.Errorf("args = %v, want %v", args, tt.args)
			}
		})
	}
}

func TestDialects(t *testing.T) {
	q, err := users.Parse("name=a&fields=name,created&sort=age&offset=5")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	myMod, err := urlqbob.Mod[*mydialect.SelectQuery](q)
	if err != nil {
		t.Fatal(err)
	}
	sql, _, err := mysql.Select(mysm.From("users"), myMod).Build(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if want := "SELECT `name`, `u`.`created_at` FROM users WHERE `name` = ? ORDER BY `age` ASC LIMIT 20 OFFSET 5"; oneLine(sql) != want {
		t.Errorf("mysql\n got  %q\n want %q", sql, want)
	}

	liteMod, err := urlqbob.Mod[*litedialect.SelectQuery](q)
	if err != nil {
		t.Fatal(err)
	}
	sql, _, err = sqlite.Select(litesm.From("users"), liteMod).Build(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if want := `SELECT "name", "u"."created_at" FROM users WHERE "name" = ?1 ORDER BY "age" ASC LIMIT 20 OFFSET 5`; oneLine(sql) != want {
		t.Errorf("sqlite\n got  %q\n want %q", sql, want)
	}
}

func oneLine(sql string) string { return strings.Join(strings.Fields(sql), " ") }

func TestEmptyGroups(t *testing.T) {
	for _, tt := range []struct {
		g    *urlq.Group
		want string
	}{
		{&urlq.Group{}, "1 = 1"},
		{&urlq.Group{Or: true}, "1 = 0"},
	} {
		e, err := urlqbob.Where(&urlq.Query{Filter: tt.g})
		if err != nil {
			t.Fatal(err)
		}
		if sql, _ := render(t, e); sql != tt.want {
			t.Errorf("got %q, want %q", sql, tt.want)
		}
	}
}

func TestBadConds(t *testing.T) {
	for _, c := range []*urlq.Cond{
		urlq.Where("age", urlq.Gt),
		urlq.Where("age", urlq.In),
		urlq.Where("age", urlq.Contains, 1),
	} {
		if _, err := urlqbob.Where(&urlq.Query{Filter: c}); err == nil {
			t.Errorf("%s with %v should fail", c.Op, c.Values)
		}
	}
}

var posts = urlq.NewSchema(
	urlq.String("title").Column("p.title"),
	urlq.String("city").Expr("p.meta->>'city'").Sortable(),
	urlq.Int("comments.likes").Column("c.likes").Exists("comments c", "c.post_id = p.id"),
)

func ExampleMod_expressions() {
	q, err := posts.Parse("city=Oslo&comments.likes[gt]=10&sort=-city&fields=title,city")
	if err != nil {
		panic(err)
	}
	mod, err := urlqbob.Mod[*dialect.SelectQuery](q)
	if err != nil {
		panic(err)
	}

	sql, args, err := psql.Select(sm.From("posts").As("p"), mod).Build(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Join(strings.Fields(sql), " "))
	fmt.Println(args)
	// Output:
	// SELECT "p"."title", (p.meta->>'city') AS "city" FROM posts AS "p" WHERE ((p.meta->>'city') = $1 AND EXISTS (SELECT 1 FROM comments c WHERE c.post_id = p.id AND "c"."likes" > $2)) ORDER BY (p.meta->>'city') DESC
	// [Oslo 10]
}

func TestFieldsReplaceColumns(t *testing.T) {
	plain := urlq.NewSchema(urlq.String("title"), urlq.String("city"))
	keepID := urlq.NewSchema(urlq.String("title"), urlq.String("city"), urlq.WithAlwaysSelect("id"))

	for _, tc := range []struct {
		name   string
		schema *urlq.Schema
		raw    string
		want   string
	}{
		{"fields replace", plain, "fields=title,city", `SELECT "title", "city" FROM posts`},
		{"always kept", keepID, "fields=title,city", `SELECT "id", "title", "city" FROM posts`},
		{"no fields", keepID, "", `SELECT id, author FROM posts`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q, err := tc.schema.Parse(tc.raw)
			if err != nil {
				t.Fatal(err)
			}
			mod, err := urlqbob.Mod[*dialect.SelectQuery](q)
			if err != nil {
				t.Fatal(err)
			}
			sql, _, err := psql.Select(sm.Columns("id", "author"), sm.From("posts"), mod).Build(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if got := oneLine(sql); got != tc.want {
				t.Errorf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}
