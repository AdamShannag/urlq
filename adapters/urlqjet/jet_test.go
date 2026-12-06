package urlqjet_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	. "github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/sqlite"

	"github.com/AdamShannag/urlq"
	"github.com/AdamShannag/urlq/adapters/urlqjet"
)

var (
	userName    = StringColumn("name")
	userAge     = IntegerColumn("age")
	userScore   = FloatColumn("score")
	userActive  = BoolColumn("active")
	userCreated = TimestampzColumn("created_at")
	userBorn    = DateColumn("born")
	userRole    = StringColumn("role")
	allColumns  = ColumnList{userName, userAge, userScore, userActive, userCreated, userBorn, userRole}
	Users       = NewTable("public", "users", "", allColumns...)
)

var schema = urlq.NewSchema(
	urlq.String("name").Ops(urlq.Equality|urlq.Matching|urlq.Patterns).Sortable(),
	urlq.Int("age").Sortable(),
	urlq.Float("score"),
	urlq.Bool("active"),
	urlq.Time("created").Column("users.created_at").Sortable().Nullable(),
	urlq.Time("born"),
	urlq.Enum("role", "admin", "member"),
	urlq.WithLimit(20, 100),
)

var cols = urlqjet.Postgres.Columns(allColumns...)

func Example() {
	q, err := schema.Parse("name[icontains]=jo&(age[gte]=18|role=admin,member)&sort=-created&limit=10")
	if err != nil {
		panic(err)
	}

	stmt, err := cols.Apply(SELECT(userName, userAge).FROM(Users), q)
	if err != nil {
		panic(err)
	}
	sql, args := stmt.Sql()
	fmt.Println(strings.Join(strings.Fields(sql), " "))
	fmt.Println(args)
	// Output:
	// SELECT users.name AS "users.name", users.age AS "users.age" FROM public.users WHERE ( (LOWER(users.name) LIKE LOWER($1::text) ESCAPE '!') AND ( (users.age >= $2) OR (users.role IN ($3::text, $4::text)) ) ) ORDER BY users.created_at DESC LIMIT $5;
	// [%jo% 18 admin member 10]
}

func where(t *testing.T, raw string) (string, []any) {
	t.Helper()
	q, err := schema.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	e, err := cols.Where(q)
	if err != nil {
		t.Fatal(err)
	}
	sql, args := SELECT(Int(1)).WHERE(e).Sql()
	sql = strings.Join(strings.Fields(sql), " ")
	sql = strings.TrimPrefix(sql, "SELECT $1 WHERE ")
	return strings.TrimSuffix(sql, ";"), args[1:]
}

func TestOperators(t *testing.T) {
	tests := []struct {
		in, sql string
		args    string
	}{
		{"name=a", `users.name = $2::text`, "[a]"},
		{"name[ne]=a", `users.name != $2::text`, "[a]"},
		{"age[gt]=1", `users.age > $2`, "[1]"},
		{"age[lte]=1", `users.age <= $2`, "[1]"},
		{"age=1,2", `users.age IN ($2, $3)`, "[1 2]"},
		{"name[nin]=a,b", `users.name NOT IN ($2::text, $3::text)`, "[a b]"},
		{"score[lt]=1.5", `users.score < $2`, "[1.5]"},
		{"active=true", `users.active = $2::boolean`, "[true]"},
		{"created[gte]=2026-01-31", `users.created_at >= $2::timestamp with time zone`, "[2026-01-31 00:00:00 +0000 UTC]"},
		{"born[lt]=2000-01-01", `users.born < $2::date`, "[2000-01-01 00:00:00 +0000 UTC]"},
		{"created[null]", `users.created_at IS NULL`, "[]"},
		{"created[notnull]", `users.created_at IS NOT NULL`, "[]"},
		{"name[prefix]=50%25", `users.name LIKE $2::text ESCAPE '!'`, "[50!%%]"},
		{"name[nilike]=a%25", `LOWER(users.name) NOT LIKE LOWER($2::text) ESCAPE '!'`, "[a%]"},
		{"name[contains]=a,b", `( (users.name LIKE $2::text ESCAPE '!') OR (users.name LIKE $3::text ESCAPE '!') )`, "[%a% %b%]"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			sql, args := where(t, tt.in)
			if sql != tt.sql {
				t.Errorf("sql\n got  %s\n want %s", sql, tt.sql)
			}
			if fmt.Sprint(args) != tt.args {
				t.Errorf("args = %v, want %s", args, tt.args)
			}
		})
	}
}

func TestOrderAndSelect(t *testing.T) {
	q, err := schema.Parse("fields=name,created&sort=-age,name&offset=40")
	if err != nil {
		t.Fatal(err)
	}
	proj, err := cols.Select(q)
	if err != nil {
		t.Fatal(err)
	}
	stmt, err := cols.Apply(SELECT(proj[0], proj[1:]...).FROM(Users), q)
	if err != nil {
		t.Fatal(err)
	}
	sql, args := stmt.Sql()
	want := `SELECT users.name AS "users.name", users.created_at AS "users.created_at" FROM public.users ORDER BY users.age DESC, users.name ASC LIMIT $1 OFFSET $2;`
	if got := strings.Join(strings.Fields(sql), " "); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if fmt.Sprint(args) != "[20 40]" {
		t.Errorf("args = %v", args)
	}

	none, _ := cols.Select(&urlq.Query{})
	if none != nil {
		t.Error("no fields requested should give a nil projection")
	}
}

func TestNamedStringType(t *testing.T) {
	type role string
	s := urlq.NewSchema(urlq.Enum[role]("role", "admin"))
	q, err := s.Parse("role=admin")
	if err != nil {
		t.Fatal(err)
	}
	e, err := cols.Where(q)
	if err != nil {
		t.Fatal(err)
	}
	if _, args := SELECT(Int(1)).WHERE(e).Sql(); !slices.Contains(args, any("admin")) {
		t.Errorf("args = %v", args)
	}
}

func TestUnknownColumn(t *testing.T) {
	s := urlq.NewSchema(urlq.String("nope"))
	q, err := s.Parse("nope=1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cols.Where(q); err == nil {
		t.Error("a column jet does not know should fail")
	}
}

func TestMatchNeedsStringColumn(t *testing.T) {
	s := urlq.NewSchema(urlq.String("age").Column("age"))
	q, err := s.Parse("age[contains]=1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cols.Where(q); err == nil {
		t.Error("contains on an integer column should fail")
	}
}

func TestMySQL(t *testing.T) {
	q, err := schema.Parse("name=a&age[gt]=1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := urlqjet.MySQL.Columns(allColumns...).Where(q); err != nil {
		t.Fatal(err)
	}
	s := urlq.NewSchema(urlq.Time("created").Column("created_at"))
	if q, err = s.Parse("created=2026-01-01"); err != nil {
		t.Fatal(err)
	}
	if _, err := urlqjet.MySQL.Columns(allColumns...).Where(q); err == nil {
		t.Error("timestamptz has no MySQL literal and should fail, not panic")
	}
}

var exprSchema = urlq.NewSchema(
	urlq.String("name"),
	urlq.String("city").Expr("users.meta->>'city'").Sortable().Nullable(),
	urlq.Int("visits").Expr("(users.stats->>'visits')::int").Sortable(),
	urlq.Int("orders.total").Column("orders.total").Exists("orders", "orders.user_id = users.id"),
)

var (
	orderTotal = IntegerColumn("total")
	Orders     = NewTable("public", "orders", "", orderTotal)
)

func ExampleColumns_Apply_expressions() {
	q, err := exprSchema.Parse("city[prefix]=Os&visits[gte]=3&orders.total[gt]=100&sort=-visits")
	if err != nil {
		panic(err)
	}
	cols := urlqjet.Postgres.Columns(append(allColumns, orderTotal)...)

	stmt, err := cols.Apply(SELECT(userName).FROM(Users), q)
	if err != nil {
		panic(err)
	}
	sql, args := stmt.Sql()
	fmt.Println(strings.Join(strings.Fields(sql), " "))
	fmt.Println(args)
	// Output:
	// SELECT users.name AS "users.name" FROM public.users WHERE ( ((users.meta->>'city') LIKE $1::text ESCAPE '!') AND (((users.stats->>'visits')::int) >= $2) AND (EXISTS (SELECT 1 FROM orders WHERE orders.user_id = users.id AND (orders.total > $3))) ) ORDER BY ((users.stats->>'visits')::int) DESC;
	// [Os% 3 100]
}

func TestExprSelectAndNull(t *testing.T) {
	q, err := exprSchema.Parse("city[null]&fields=name,city")
	if err != nil {
		t.Fatal(err)
	}
	ec := urlqjet.Postgres.Columns(allColumns...)
	proj, err := ec.Select(q)
	if err != nil {
		t.Fatal(err)
	}
	stmt, err := ec.Apply(SELECT(proj[0], proj[1:]...).FROM(Users), q)
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := stmt.Sql()
	want := `SELECT users.name AS "users.name", (users.meta->>'city') AS "city" FROM public.users WHERE (users.meta->>'city') IS NULL;`
	if got := strings.Join(strings.Fields(sql), " "); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestSQLiteTimesAreBoundAsIs(t *testing.T) {
	created := sqlite.TimestampColumn("created_at")
	born := sqlite.DateColumn("born")
	sqlite.NewTable("", "users", "", created, born)

	s := urlq.NewSchema(urlq.Time("created").Column("created_at"), urlq.Time("born"))
	q, err := s.Parse("created[gt]=2026-01-01T10:00:00Z&born=2000-02-03")
	if err != nil {
		t.Fatal(err)
	}
	where, err := urlqjet.SQLite.Columns(created, born).Where(q)
	if err != nil {
		t.Fatal(err)
	}
	sql, args := sqlite.SELECT(created).WHERE(where).Sql()
	if strings.Contains(sql, "DATE") {
		t.Errorf("times are wrapped in a function:\n%s", sql)
	}
	want := []any{
		time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC),
		time.Date(2000, 2, 3, 0, 0, 0, 0, time.UTC),
	}
	if !slices.EqualFunc(args, want, func(a, b any) bool { return a.(time.Time).Equal(b.(time.Time)) }) {
		t.Errorf("args %v, want %v", args, want)
	}
}
