# urlq

[![CI](https://github.com/AdamShannag/urlq/actions/workflows/ci.yml/badge.svg)](https://github.com/AdamShannag/urlq/actions/workflows/ci.yml)
[![Security](https://github.com/AdamShannag/urlq/actions/workflows/security.yml/badge.svg)](https://github.com/AdamShannag/urlq/actions/workflows/security.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/AdamShannag/urlq.svg)](https://pkg.go.dev/github.com/AdamShannag/urlq)
[![npm](https://img.shields.io/npm/v/@adamshannag/urlq)](https://www.npmjs.com/package/@adamshannag/urlq)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/AdamShannag/urlq/badge)](https://scorecard.dev/viewer/?uri=github.com/AdamShannag/urlq)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/17552/badge)](https://www.bestpractices.dev/projects/17552)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

Filtering, sorting and paging for REST APIs, from the query string to SQL.
You declare which fields a client may filter on. urlq parses the request
against that declaration, types every value, and hands the result to goqu,
bob or jet as a parameterized query. A TypeScript package speaks the same
syntax in the browser.

```
GET /users?name[icontains]=jo&(age[gte]=18|role=admin)&sort=-created&limit=20
```

```go
var users = urlq.NewSchema(
	urlq.String("name").Sortable(),
	urlq.Int("age").Check(urlq.Between[int64](0, 150)),
	urlq.Enum("role", "admin", "member"),
	urlq.Time("created").Column("u.created_at").Sortable(),
	urlq.WithLimit(20, 100),
)

func listUsers(w http.ResponseWriter, r *http.Request) {
	q, err := users.Parse(r.URL.RawQuery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sql, args, err := urlqgoqu.Select(goqu.Dialect("postgres").From("users"), q).ToSQL()
	// ...
}
```

```sql
SELECT * FROM "users"
WHERE (LOWER("name") LIKE LOWER($1) ESCAPE '!' AND (("age" >= $2) OR ("role" = $3)))
ORDER BY "u"."created_at" DESC LIMIT $4
-- [%jo% 18 admin 20]
```

**The schema is the allowlist.** A field that isn't declared, an operator the
field doesn't allow, or a value that doesn't parse into the field's Go type is
rejected by `Parse`, with the offset of the problem in the query string. By the
time a query reaches the database, `age` is an `int64`, `created` is a
`time.Time`, and every value is a bound parameter.

**[Try the playground](https://adamshannag.github.io/urlq/)**: type a query
string or build one, and see the parsed tree and the SQL that goqu, bob and jet
write for it, run over 20,000 posts. It runs entirely in your browser: the Go
code is compiled to WebAssembly and the database is
[PGlite](https://pglite.dev). To run it as a real API on PostgreSQL, use
`make demo` (see [examples](examples)).

## Contents

- [Install](#install)
- [Query syntax](#query-syntax)
- [Declaring a schema](#declaring-a-schema)
- [Joins, expressions and relations](#joins-expressions-and-relations)
- [SQL builders](#sql-builders)
- [Web frameworks](#web-frameworks)
- [Working with a parsed query](#working-with-a-parsed-query)
- [Cursor pagination](#cursor-pagination)
- [TypeScript](#typescript)
- [Errors](#errors)
- [Security model](#security-model)
- [Database differences](#database-differences)
- [Performance](#performance)
- [Repository layout](#repository-layout)
- [Contributing](#contributing)

## Install

Requires Go 1.27.

```sh
go get github.com/AdamShannag/urlq
go get github.com/AdamShannag/urlq/adapters/urlqgoqu   # or urlqbob, urlqjet
go get github.com/AdamShannag/urlq/adapters/urlqhuma   # optional, for Huma
```

```sh
npm install @adamshannag/urlq
```

The core module has no dependencies. Each adapter is its own module, so you
only pull in the SQL builder you use.

| Go module                                                | What it does                                                                        |
| -------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| [`urlq`](https://pkg.go.dev/github.com/AdamShannag/urlq) | Schema, parser, encoder, the filter tree                                            |
| [`adapters/urlqgoqu`](adapters/urlqgoqu)                 | Filters, sorting, fields and paging for [goqu](https://github.com/doug-martin/goqu) |
| [`adapters/urlqbob`](adapters/urlqbob)                   | The same for [bob](https://github.com/stephenafamo/bob), every dialect              |
| [`adapters/urlqjet`](adapters/urlqjet)                   | The same for [jet](https://github.com/go-jet/jet)                                   |
| [`adapters/urlqhuma`](adapters/urlqhuma)                 | Parsing and OpenAPI parameters for [Huma](https://huma.rocks)                       |

| npm package                                          | What it does                                                                    |
| ---------------------------------------------------- | ------------------------------------------------------------------------------- |
| [`@adamshannag/urlq`](js/packages/core)              | Parse, encode and build queries; no dependencies                                |
| [`@adamshannag/urlq-react`](js/packages/react)       | `useUrlq()`: the query in the address bar as React state                        |
| [`@adamshannag/urlq-svelte`](js/packages/svelte)     | `new Urlq()`, plus `kitLocation()` for SvelteKit                                |
| [`@adamshannag/urlq-vue`](js/packages/vue)           | `useUrlq()` with refs                                                           |
| [`@adamshannag/urlq-angular`](js/packages/angular)   | `injectUrlq()` with signals                                                     |
| [`@adamshannag/urlq-tanstack`](js/packages/tanstack) | `bindTable()`: TanStack Table's sorting, filters, paging and columns in the URL |

## Query syntax

| Query                 | Meaning                                         |
| --------------------- | ----------------------------------------------- |
| `name=jo`             | `name = 'jo'` (or the field's default operator) |
| `name=a,b`            | `name IN ('a', 'b')`                            |
| `age[gte]=18`         | `age >= 18`                                     |
| `name=a\|b`           | `name = 'a' OR name = 'b'`                      |
| `name=a\|age=3`       | `name = 'a' OR age = 3`                         |
| `(a=1&b=2)\|c=3`      | `(a = 1 AND b = 2) OR c = 3`                    |
| `deleted[null]`       | `deleted IS NULL`                               |
| `sort=-created,name`  | `ORDER BY created DESC, name ASC`               |
| `fields=id,name`      | `SELECT id, name`                               |
| `limit=20&offset=40`  | paging                                          |
| `limit=20&cursor=...` | keyset paging, with `WithCursor`                |

`|` binds tighter than `&`, because `&` already separates query parameters:
`a=1|b=2&c=3` is `(a OR b) AND c`.

| Operators                          | For                                 |
| ---------------------------------- | ----------------------------------- |
| `eq ne`                            | equality                            |
| `gt gte lt lte`                    | comparison                          |
| `in nin`                           | lists                               |
| `contains icontains prefix suffix` | substring search, wildcards escaped |
| `like nlike ilike nilike`          | raw LIKE patterns                   |
| `null notnull`                     | nullable fields                     |

`contains`, `prefix` and `suffix` escape `%` and `_` in the value, so searching
for `50%` finds "50%" and nothing else. The raw `like` family passes your
wildcards through. Every LIKE is rendered with `ESCAPE '!'`, which reads the
same in PostgreSQL, MySQL and SQLite. Case-insensitive operators compare
`LOWER()` of both sides instead of using `ILIKE`, which only PostgreSQL has.

A comma list on a single-value operator becomes one condition per value:
`name[contains]=a,b` is `contains a OR contains b`. Negated operators use AND:
`name[nlike]=a,b` is `NOT LIKE a AND NOT LIKE b`.

Pass `r.URL.RawQuery` as is, without unescaping it first. Structure is read
from the raw bytes, so `%26`, `%7C` and `%2C` are a literal `&`, `|` and `,`
inside values.

## Declaring a schema

| Constructor             | Go type     | Default operators                                   |
| ----------------------- | ----------- | --------------------------------------------------- |
| `String(name)`          | `string`    | equality, contains/prefix/suffix                    |
| `Int(name)`             | `int64`     | equality, comparison                                |
| `Float(name)`           | `float64`   | equality, comparison                                |
| `Bool(name)`            | `bool`      | `eq`, `ne`                                          |
| `Time(name)`            | `time.Time` | equality, comparison                                |
| `Enum(name, values...)` | `~string`   | equality, listed values only                        |
| `NewField(name, parse)` | any `T`     | equality, comparison (as `String` for string kinds) |

```go
urlq.String("title").
	Column("p.title").                  // defaults to the field name
	Ops(urlq.Equality | urlq.Matching). // replace the allowed operators
	Nullable().                         // also allow null / notnull
	DefaultOp(urlq.IContains).          // title=go means title[icontains]=go
	Sortable().                         // allow in sort (off by default)
	Hidden()                            // filterable, not selectable

urlq.NewField("id", uuid.Parse)         // any parser works
urlq.Int("qty").Check(urlq.Between[int64](1, 99))
```

Columns come from your code, never from the request, so adapters can quote
them without guessing which names are safe.

### From struct tags

If you already have a model, tag the fields you want to expose:

```go
type Post struct {
	ID      int64        `db:"id"         urlq:"id,sort"`
	Title   string       `db:"title"      urlq:"title,ops=equality|matching"`
	Status  string       `db:"status"     urlq:"status,enum=draft|published"`
	Created time.Time    `db:"created_at" urlq:"created,sort"`
	Deleted sql.NullTime `db:"deleted_at" urlq:"deleted"`
	Body    string       `db:"body"` // untagged: not part of the API
}

var posts = urlq.NewSchema(
	urlq.FieldsOf[Post]().Table("p"),       // columns become p.id, p.title, ...
	urlq.String("author").Column("a.name"), // mix with hand-written fields
	urlq.WithLimit(20, 100),
)
```

Only tagged fields are included, so a new column never joins the API by
accident. Options are `sort`, `hidden`, `null`, `ops=a|b`, `enum=a|b`,
`default=op` and `column=c`. The column comes from the `db` tag unless
`column=` says otherwise. Pointers and `sql.Null*` types are nullable.
Embedded structs are included.

### Schema options

```go
urlq.WithLimit(20, 100)                 // default page size, max page size
urlq.WithMaxOffset(10_000)
urlq.WithDefaultSort("-created")
urlq.WithTieBreak("p.id")               // a unique last sort key, for stable pages
urlq.WithCursor()                       // keyset paging; needs WithTieBreak
urlq.WithAlwaysSelect("p.id")           // kept when the client picks its fields
urlq.WithKeys(urlq.Keys{Sort: "_sort"}) // rename reserved keys
urlq.WithMaxDepth(8)                    // nesting of ( )        (default 8)
urlq.WithMaxConds(64)                   // conditions per query  (default 64)
urlq.WithMaxValues(100)                 // values per condition  (default 100)
urlq.IgnoreUnknown()                    // drop unknown top-level keys
```

Rows with equal sort values can come back in any order, so without a unique
last key, pages overlap or skip rows. `WithTieBreak` appends one unless the
request already sorts by it. It stays out of `Encode`'s output, so pagination
links are unchanged.

`NewSchema` panics on a broken definition, such as a duplicate field or
`contains` on an int. That is a bug in your code, not in the request, and it
shows up at startup. A schema is immutable once built and safe to share.

## Joins, expressions and relations

A field's name is what the client sees; its column can be any qualified
column. You write the joins, urlq writes the filter:

```go
var posts = urlq.NewSchema(
	urlq.String("title").Column("p.title"),
	urlq.String("author.name").Column("a.name").Sortable(),

	// an SQL expression instead of a column
	urlq.String("city").Expr("p.meta->>'city'").Sortable(),

	// a one-to-many relation, checked with EXISTS instead of a join
	urlq.Int("comments.likes").Column("c.likes").Exists("comments c", "c.post_id = p.id"),
)
```

```
GET /posts?author.name[icontains]=jo&city=Oslo&comments.likes[gt]=10&sort=-city
```

```sql
WHERE LOWER("a"."name") LIKE LOWER($1) ESCAPE '!'
  AND (p.meta->>'city') = $2
  AND EXISTS (SELECT 1 FROM comments c WHERE c.post_id = p.id AND "c"."likes" > $3)
ORDER BY (p.meta->>'city') DESC
```

`Expr` fields can be filtered, sorted and selected; a selected expression is
named after its field. `Exists` fields can only be filtered, and each condition
on one is its own subquery, so `comments.likes[gt]=10&comments.likes[lt]=20`
means "has a comment with over 10 likes and has one with under 20", not
necessarily the same comment.

## SQL builders

When a request names its fields (`fields=title,city`), they replace the
columns your query selects; without one, your columns stay. Add columns every
response needs, such as an id, with `WithAlwaysSelect`.

### goqu

```go
ds := urlqgoqu.Select(goqu.Dialect("postgres").From("users"), q)
sql, args, err := ds.ToSQL()

where, err := urlqgoqu.Where(q) // just the filter
```

### bob

One generic mod works with every dialect.

```go
mod, err := urlqbob.Mod[*dialect.SelectQuery](q)
sql, args, err := psql.Select(sm.Columns("id", "name"), sm.From("users"), mod).Build(ctx)
// put mod after sm.Columns, so requested fields replace them
```

### jet

Give it your generated columns once, from every table the query touches.

```go
cols := urlqjet.Postgres.Columns(table.Users.AllColumns...)

stmt, err := cols.Apply(SELECT(table.Users.AllColumns).FROM(table.Users), q)
proj, err := cols.Select(q) // the client's fields, or nil for your own
```

jet can't change the columns of a statement that already exists, so build the
projection first:

```go
proj, err := cols.Select(q)
if proj == nil {
	proj = []Projection{table.Users.AllColumns}
}
stmt, err := cols.Apply(SELECT(proj[0], proj[1:]...).FROM(table.Users), q)
```

### Another builder

An adapter is a `urlq.Builder[E]`, where `E` is the builder's expression type:

```go
type Builder[E any] interface {
	Cond(c *urlq.Cond) (E, error)
	Group(or bool, items []E) E
}

expr, err := urlq.Build(q.Filter, myBuilder{})
```

`Cond.Value()` and `Cond.Pattern()` handle arity checks and LIKE escaping, so a
`Cond` method is mostly a switch on `c.Op`. To support `Exists` fields, also
implement `urlq.ExistsBuilder[E]`; `Build` wraps the condition for you. Use
`q.Paging()` for LIMIT and OFFSET, which covers MySQL's need for a limit.
`Schema.Fields()` describes the schema, for generating documentation.

## Web frameworks

`Parse` takes the raw query string, so any router works:

```go
q, err := users.Parse(r.URL.RawQuery)           // net/http, chi
q, err := users.Parse(c.Request().URL.RawQuery) // Echo
q, err := users.Parse(c.Request.URL.RawQuery)   // Gin
```

Don't pass `r.URL.Query().Encode()`: decoding and re-encoding loses the
difference between a literal `%26` and a real `&`.

### Huma

`urlqhuma` parses the query before your handler runs and lists the fields in
the OpenAPI spec.

```go
type userSchema struct{}

func (userSchema) Schema() *urlq.Schema { return users }

type ListUsersInput struct {
	urlqhuma.Filter[userSchema] // in.Query holds the parsed query
}

huma.Register(api, huma.Operation{
	Method:     http.MethodGet,
	Path:       "/users",
	Parameters: urlqhuma.Params(users),
}, func(ctx context.Context, in *ListUsersInput) (*UsersOutput, error) { ... })
```

A bad query gets a 422 with the field in the error's location, such as
`query.age`. If the input struct also has its own `query` parameters, add them
to the schema as fields or use `urlq.IgnoreUnknown()`.

## Working with a parsed query

```go
q.And(urlq.Where("p.tenant_id", urlq.Eq, tenantID)) // scope it server-side; Encode leaves it out

id, ok := q.Value[int64]("account_id")               // first eq/in value
roles := q.Values[string]("role")
for c := range q.Conds() { ... }

next := *q                                            // pagination links
next.Offset += next.Limit
link := "/users?" + users.Encode(&next)
```

## Cursor pagination

`OFFSET 100000` makes the database read and discard 100,000 rows, and rows
added between requests shift every page. With `WithCursor`, a page starts
after the last row the client saw instead:

```go
var posts = urlq.NewSchema(
	urlq.Time("created").Column("p.created_at").Sortable(),
	urlq.WithDefaultSort("-created"),
	urlq.WithTieBreak("-p.id"),
	urlq.WithLimit(20, 100),
	urlq.WithCursor(),
)
```

`Parse` turns `?cursor=...` into a filter on the sort columns, so every
adapter renders it with no extra code:

```sql
WHERE p.created_at <= $1 AND (p.created_at < $1 OR (p.created_at = $1 AND p.id < $2))
ORDER BY p.created_at DESC, p.id DESC
```

With an index on the sort columns, the thousandth page is as fast as the first.
To link to the next page, pass the last row's values for each term of `q.Sort`,
the tie-break included:

```go
last := rows[len(rows)-1]
next := *q
next.After = []any{last.CreatedAt, last.ID}
link := "/posts?" + posts.Encode(&next) // or token := q.Cursor(last.CreatedAt, last.ID)
```

For a back button, link to the page before the first row the same way, with
`next.Before = true` or `q.CursorBefore(first.CreatedAt, first.ID)`. A
request with such a cursor comes back with `q.Before` set and `q.Sort`
reversed, so the database reads backward from the cursor; reverse the rows
before showing them:

```go
if q.Before {
	slices.Reverse(rows)
}
```

- Fetch `limit + 1` rows to know whether there is another page, instead of
  counting, so the last page links nowhere instead of to an empty page.
- The cursor is tied to the sort. A request that changes the sort and keeps
  the cursor is rejected, as is one that sends both `cursor` and `offset`.
- Sort only on columns that are never NULL: a NULL can't be compared, so the
  rows after it can't be reached.
- `cursor` is only reserved once `WithCursor` is set, so existing fields named
  `cursor` keep working. Rename the key with `WithKeys(urlq.Keys{Cursor: "after"})`.

## TypeScript

[`@adamshannag/urlq`](js/packages/core) parses and encodes the same syntax in
the browser, byte for byte. CI checks it against a golden file that the Go
package writes. The Go `Schema` marshals to JSON, so the client can get field
types, operators and enum values from the server instead of repeating them.

```ts
import { and, encode, where } from '@adamshannag/urlq'

const schema = await fetch('/api/schema').then((r) => r.json())
encode({ filter: and(where('name', 'icontains', 'jo'), where('age', 'gte', 18)) }, schema)
// name[icontains]=jo&age[gte]=18
```

The framework packages keep the query in the address bar as reactive state, so
filters survive a reload and can be shared as a link. See each package's README
for its API.

## Errors

Every error from `Parse` is a `*urlq.Error` that unwraps to one of
`ErrSyntax`, `ErrField`, `ErrOperator`, `ErrValue` or `ErrLimit`, plus the
underlying cause where there is one. Messages are safe to show to clients.

```go
if e, ok := errors.AsType[*urlq.Error](err); ok {
	log.Printf("bad query at %d: %v", e.Pos, e)
}
```

## Security model

- **Values never reach the SQL text.** Every value from the request is a bound
  parameter, after being parsed into the field's Go type.
- **Identifiers never come from the request.** Field names map to columns and
  expressions declared in your code. A name that isn't declared is rejected
  before any SQL is built.
- **Expressions are trusted code.** `Expr` and `Exists` are written into the SQL
  as is, so keep them constant. They may not contain `?`, which the adapters
  reserve for arguments.
- **Request size is bounded.** Nesting depth, conditions and values per
  condition have default limits you can tighten. Page size and offset are
  unbounded until you set `WithLimit` and `WithMaxOffset`, which you should
  on any public endpoint.
- **Server-side scope stays server-side.** Conditions added with `q.And` are
  applied to the query but never written back by `Encode`.

To report a vulnerability, see [SECURITY.md](SECURITY.md).

## Database differences

The integration tests run every query on PostgreSQL, MySQL and SQLite and
compare the rows. urlq renders the same SQL on all three, but a few behaviors
belong to the database, not the query:

- **MySQL collations.** The default, `utf8mb4_0900_ai_ci`, ignores case and
  accents, so `eq` and `contains` do too. Use a binary collation such as
  `utf8mb4_0900_bin` on columns that should compare exactly.
- **SQLite LIKE** ignores ASCII case unless the connection sets
  `PRAGMA case_sensitive_like = ON`. Its `LOWER()` only folds ASCII, so
  `icontains` won't match "É" against "é".
- **NULL order.** PostgreSQL sorts NULL last in ascending order; MySQL and
  SQLite sort it first.
- **SQLite times** are text in the format your driver writes. Comparisons are
  correct as long as every row is written the same way and in UTC.

An `offset` without a `limit` gets the largest `LIMIT` every database accepts,
because MySQL has no `OFFSET` on its own.

## Performance

Parsing is a single pass over the raw string with no regular expressions, and
values are only copied when they need unescaping. A query with nine
conditions, two groups, sort, fields and paging parses in under 2µs with 31
allocations on a Ryzen 9 7900X3D, including parsing every value into its Go
type. Run `make bench` to see your numbers.

## Repository layout

```
.                     the core Go module: github.com/AdamShannag/urlq
├── adapters/         one Go module per SQL builder or framework
│   ├── urlqgoqu/
│   ├── urlqbob/
│   ├── urlqjet/
│   └── urlqhuma/
├── integration/      tests against PostgreSQL, MySQL and SQLite, and six routers
├── js/               the pnpm workspace
│   └── packages/     the npm packages: core, react, svelte, vue, angular, tanstack
├── examples/         the playground: Go API, Postgres seed, SvelteKit and React UIs, the Pages build
└── scripts/          release tooling
```

## Contributing

Report bugs and request features in
[GitHub issues](https://github.com/AdamShannag/urlq/issues); report security
problems privately as described in [SECURITY.md](SECURITY.md). Pull requests
are welcome: [CONTRIBUTING.md](CONTRIBUTING.md) covers the development setup,
the checks a pull request must pass, and how releases are made.

## License

[MIT](LICENSE)
