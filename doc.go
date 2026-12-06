// Package urlq turns URL query strings into validated, typed filters that can
// be rendered by goqu, bob or jet.
//
// A [Schema] lists the fields a client may use. Each field has a Go type, a
// column, and a set of allowed operators, so anything the schema does not
// allow is rejected while parsing, before a database is involved:
//
//	var users = urlq.NewSchema(
//		urlq.String("name").Sortable(),
//		urlq.Int("age").Check(urlq.Between[int64](0, 150)).Sortable(),
//		urlq.Time("created").Column("u.created_at").Sortable(),
//		urlq.Enum("role", "admin", "member"),
//		urlq.WithLimit(20, 100),
//		urlq.WithDefaultSort("-created"),
//	)
//
//	q, err := users.Parse("name[icontains]=jo&age[gte]=18&role=admin,member&sort=name")
//
// The result is a small tree of [Cond] and [Group] nodes plus sort, select
// and paging. Adapters in the urlqgoqu, urlqbob and urlqjet modules render it.
// Another builder needs a [Builder] implementation, which is two methods.
package urlq
