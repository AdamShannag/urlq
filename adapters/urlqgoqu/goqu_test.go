package urlqgoqu_test

import (
	"fmt"
	"testing"

	"github.com/doug-martin/goqu/v9"
	_ "github.com/doug-martin/goqu/v9/dialect/mysql"
	_ "github.com/doug-martin/goqu/v9/dialect/postgres"

	"github.com/AdamShannag/urlq"
	"github.com/AdamShannag/urlq/adapters/urlqgoqu"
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

	sql, args, err := urlqgoqu.Select(goqu.Dialect("postgres").From("users"), q).ToSQL()
	if err != nil {
		panic(err)
	}
	fmt.Println(sql)
	fmt.Println(args)
	// Output:
	// SELECT * FROM "users" WHERE (LOWER("name") LIKE LOWER($1) ESCAPE '!' AND (("age" >= $2) OR ("role" IN ($3, $4)))) ORDER BY "u"."created_at" DESC LIMIT $5
	// [%jo% 18 admin member 10]
}

func TestOperators(t *testing.T) {
	tests := []struct {
		in, sql string
		args    []any
	}{
		{"name=a", `("name" = $1)`, []any{"a"}},
		{"name[ne]=a", `("name" != $1)`, []any{"a"}},
		{"age[gt]=1", `("age" > $1)`, []any{int64(1)}},
		{"age[lte]=1", `("age" <= $1)`, []any{int64(1)}},
		{"name[nin]=a,b", `("name" NOT IN ($1, $2))`, []any{"a", "b"}},
		{"created[null]", `("u"."created_at" IS NULL)`, nil},
		{"created[notnull]", `("u"."created_at" IS NOT NULL)`, nil},
		{"name[prefix]=50%25", `"name" LIKE $1 ESCAPE '!'`, []any{"50!%%"}},
		{"name[nlike]=a%25", `"name" NOT LIKE $1 ESCAPE '!'`, []any{"a%"}},
		{"name[nilike]=a%25", `LOWER("name") NOT LIKE LOWER($1) ESCAPE '!'`, []any{"a%"}},
		{"name[contains]=a,b", `("name" LIKE $1 ESCAPE '!' OR "name" LIKE $2 ESCAPE '!')`, []any{"%a%", "%b%"}},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			q, err := users.Parse(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			q.Limit = 0
			sql, args, err := urlqgoqu.Select(goqu.Dialect("postgres").From("t"), q).ToSQL()
			if err != nil {
				t.Fatal(err)
			}
			if want := `SELECT * FROM "t" WHERE ` + tt.sql; sql != want {
				t.Errorf("sql\n got  %s\n want %s", sql, want)
			}
			if fmt.Sprint(args) != fmt.Sprint(tt.args) {
				t.Errorf("args = %v, want %v", args, tt.args)
			}
		})
	}
}

func TestSelectColumnsAndOffset(t *testing.T) {
	q, err := users.Parse("fields=name,created&offset=40&sort=age")
	if err != nil {
		t.Fatal(err)
	}
	sql, args, err := urlqgoqu.Select(goqu.Dialect("mysql").From("users"), q).ToSQL()
	if err != nil {
		t.Fatal(err)
	}
	want := "SELECT `name`, `u`.`created_at` FROM `users` ORDER BY `age` ASC LIMIT ? OFFSET ?"
	if sql != want {
		t.Errorf("got  %s\nwant %s", sql, want)
	}
	if fmt.Sprint(args) != "[20 40]" {
		t.Errorf("args = %v", args)
	}
}

func TestEmptyGroups(t *testing.T) {
	for _, tt := range []struct {
		filter urlq.Node
		want   string
	}{
		{&urlq.Group{}, `SELECT * FROM "t" WHERE 1 = 1`},
		{&urlq.Group{Or: true}, `SELECT * FROM "t" WHERE 1 = 0`},
		{nil, `SELECT * FROM "t"`},
	} {
		sql, _, err := urlqgoqu.Select(goqu.Dialect("postgres").From("t"), &urlq.Query{Filter: tt.filter}).ToSQL()
		if err != nil {
			t.Fatal(err)
		}
		if sql != tt.want {
			t.Errorf("got %s, want %s", sql, tt.want)
		}
	}
}

func TestBadCondSurfacesFromToSQL(t *testing.T) {
	q := &urlq.Query{Filter: urlq.Where("age", urlq.Gt)}
	if _, _, err := urlqgoqu.Select(goqu.From("t"), q).ToSQL(); err == nil {
		t.Error("a condition without a value should fail")
	}
}

var posts = urlq.NewSchema(
	urlq.String("title").Column("p.title"),
	urlq.String("city").Expr("p.meta->>'city'").Sortable(),
	urlq.Int("comments.likes").Column("c.likes").Exists("comments c", "c.post_id = p.id"),
)

func ExampleSelect_expressions() {
	q, err := posts.Parse("city=Oslo&comments.likes[gt]=10&sort=-city&fields=title,city")
	if err != nil {
		panic(err)
	}

	sql, args, err := urlqgoqu.Select(goqu.Dialect("postgres").From(goqu.T("posts").As("p")), q).ToSQL()
	if err != nil {
		panic(err)
	}
	fmt.Println(sql)
	fmt.Println(args)
	// Output:
	// SELECT "p"."title", (p.meta->>'city') AS "city" FROM "posts" AS "p" WHERE (((p.meta->>'city') = $1) AND EXISTS (SELECT 1 FROM comments c WHERE c.post_id = p.id AND ("c"."likes" > $2))) ORDER BY (p.meta->>'city') DESC
	// [Oslo 10]
}
