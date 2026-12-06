package integration

import (
	"context"
	"fmt"
	"slices"

	"github.com/doug-martin/goqu/v9"
	_ "github.com/doug-martin/goqu/v9/dialect/mysql"
	_ "github.com/doug-martin/goqu/v9/dialect/postgres"
	_ "github.com/doug-martin/goqu/v9/dialect/sqlite3"
	jetmysql "github.com/go-jet/jet/v2/mysql"
	"github.com/go-jet/jet/v2/postgres"
	jetsqlite "github.com/go-jet/jet/v2/sqlite"
	bobmysql "github.com/stephenafamo/bob/dialect/mysql"
	mysqldialect "github.com/stephenafamo/bob/dialect/mysql/dialect"
	mysqlsm "github.com/stephenafamo/bob/dialect/mysql/sm"
	"github.com/stephenafamo/bob/dialect/psql"
	psqldialect "github.com/stephenafamo/bob/dialect/psql/dialect"
	psqlsm "github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/stephenafamo/bob/dialect/sqlite"
	sqlitedialect "github.com/stephenafamo/bob/dialect/sqlite/dialect"
	sqlitesm "github.com/stephenafamo/bob/dialect/sqlite/sm"

	"github.com/AdamShannag/urlq"
	"github.com/AdamShannag/urlq/adapters/urlqbob"
	"github.com/AdamShannag/urlq/adapters/urlqgoqu"
	"github.com/AdamShannag/urlq/adapters/urlqjet"
)

// An orm renders a query as
//
//	SELECT p.id FROM posts p JOIN authors a ON a.id = p.author_id ...
//
// with one SQL builder, for one database. With project set, the request's
// fields replace p.id. goqu and bob do that themselves; jet needs the
// projection passed to SELECT.
type orm struct {
	name   string
	render func(db string, q *urlq.Query, project bool) (string, []any, error)
}

func (o orm) sql(db string, q *urlq.Query) (string, []any, error) { return o.render(db, q, false) }

func (o orm) project(db string, q *urlq.Query) (string, []any, error) {
	return o.render(db, q, true)
}

var orms = []orm{
	{"goqu", goquSQL},
	{"bob", bobSQL},
	{"jet", jetSQL},
}

func (d *database) ids(ctx context.Context, o orm, q *urlq.Query) ([]int64, string, error) {
	query, args, err := o.sql(d.name, q)
	if err != nil {
		return nil, query, err
	}
	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, query, err
	}
	defer func() { _ = rows.Close() }()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, query, err
		}
		ids = append(ids, id)
	}
	return ids, query, rows.Err()
}

func goquSQL(db string, q *urlq.Query, _ bool) (string, []any, error) {
	dialect := map[string]string{"postgres": "postgres", "mysql": "mysql", "sqlite": "sqlite3"}[db]
	ds := goqu.Dialect(dialect).
		From(goqu.T("posts").As("p")).
		InnerJoin(goqu.T("authors").As("a"), goqu.On(goqu.I("a.id").Eq(goqu.I("p.author_id")))).
		Select(goqu.I("p.id"))
	return urlqgoqu.Select(ds, q).ToSQL()
}

func bobSQL(db string, q *urlq.Query, _ bool) (string, []any, error) {
	ctx := context.Background()
	switch db {
	case "postgres":
		mod, err := urlqbob.Mod[*psqldialect.SelectQuery](q)
		if err != nil {
			return "", nil, err
		}
		return psql.Select(
			psqlsm.Columns(psql.Quote("p", "id")),
			psqlsm.From("posts").As("p"),
			psqlsm.InnerJoin("authors").As("a").On(psql.Quote("a", "id").EQ(psql.Quote("p", "author_id"))),
			mod,
		).Build(ctx)
	case "mysql":
		mod, err := urlqbob.Mod[*mysqldialect.SelectQuery](q)
		if err != nil {
			return "", nil, err
		}
		return bobmysql.Select(
			mysqlsm.Columns(bobmysql.Quote("p", "id")),
			mysqlsm.From("posts").As("p"),
			mysqlsm.InnerJoin("authors").As("a").On(bobmysql.Quote("a", "id").EQ(bobmysql.Quote("p", "author_id"))),
			mod,
		).Build(ctx)
	case "sqlite":
		mod, err := urlqbob.Mod[*sqlitedialect.SelectQuery](q)
		if err != nil {
			return "", nil, err
		}
		return sqlite.Select(
			sqlitesm.Columns(sqlite.Quote("p", "id")),
			sqlitesm.From("posts").As("p"),
			sqlitesm.InnerJoin("authors").As("a").On(sqlite.Quote("a", "id").EQ(sqlite.Quote("p", "author_id"))),
			mod,
		).Build(ctx)
	}
	return "", nil, fmt.Errorf("bob: no dialect for %s", db)
}

type jetModel struct {
	postID, postAuthor, authorID postgres.ColumnInteger
	posts, authors, comments     []postgres.Column
}

func newJetModel(timestamp func(string) postgres.Column) *jetModel {
	m := &jetModel{
		postID:     postgres.IntegerColumn("id"),
		postAuthor: postgres.IntegerColumn("author_id"),
		authorID:   postgres.IntegerColumn("id"),
	}
	m.posts = []postgres.Column{
		m.postID, m.postAuthor,
		postgres.StringColumn("title"), postgres.StringColumn("status"),
		postgres.FloatColumn("score"), postgres.IntegerColumn("views"), postgres.BoolColumn("published"),
		timestamp("created_at"), timestamp("deleted_at"),
	}
	m.authors = []postgres.Column{
		m.authorID, postgres.StringColumn("name"), postgres.StringColumn("email"), postgres.StringColumn("country"),
	}
	m.comments = []postgres.Column{postgres.IntegerColumn("likes"), postgres.StringColumn("body")}
	return m
}

func (m *jetModel) columns(d urlqjet.Dialect) *urlqjet.Columns {
	return d.Columns(slices.Concat(m.posts, m.authors, m.comments)...)
}

var jetSQL = func() func(string, *urlq.Query, bool) (string, []any, error) {
	pg := newJetModel(func(n string) postgres.Column { return postgres.TimestampzColumn(n) })
	pgPosts := postgres.NewTable("", "posts", "p", pg.posts...)
	pgAuthors := postgres.NewTable("", "authors", "a", pg.authors...)
	postgres.NewTable("", "comments", "c", pg.comments...)
	pgCols := pg.columns(urlqjet.Postgres)

	my := newJetModel(func(n string) postgres.Column { return jetmysql.TimestampColumn(n) })
	myPosts := jetmysql.NewTable("", "posts", "p", my.posts...)
	myAuthors := jetmysql.NewTable("", "authors", "a", my.authors...)
	jetmysql.NewTable("", "comments", "c", my.comments...)
	myCols := my.columns(urlqjet.MySQL)

	lite := newJetModel(func(n string) postgres.Column { return jetsqlite.TimestampColumn(n) })
	litePosts := jetsqlite.NewTable("", "posts", "p", lite.posts...)
	liteAuthors := jetsqlite.NewTable("", "authors", "a", lite.authors...)
	jetsqlite.NewTable("", "comments", "c", lite.comments...)
	liteCols := lite.columns(urlqjet.SQLite)

	project := func(cols *urlqjet.Columns, id postgres.Projection, q *urlq.Query, on bool) (postgres.Projection, []postgres.Projection, error) {
		if !on {
			return id, nil, nil
		}
		proj, err := cols.Select(q)
		if err != nil || len(proj) == 0 {
			return id, nil, err
		}
		return proj[0], proj[1:], nil
	}

	return func(db string, q *urlq.Query, on bool) (string, []any, error) {
		var (
			query string
			args  []any
		)
		switch db {
		case "postgres":
			first, rest, err := project(pgCols, pg.postID, q, on)
			if err != nil {
				return "", nil, err
			}
			stmt := postgres.SELECT(first, rest...).FROM(pgPosts.INNER_JOIN(pgAuthors, pg.authorID.EQ(pg.postAuthor)))
			if stmt, err = pgCols.Apply(stmt, q); err != nil {
				return "", nil, err
			}
			query, args = stmt.Sql()
		case "mysql":
			first, rest, err := project(myCols, my.postID, q, on)
			if err != nil {
				return "", nil, err
			}
			stmt := jetmysql.SELECT(first, rest...).FROM(myPosts.INNER_JOIN(myAuthors, my.authorID.EQ(my.postAuthor)))
			if stmt, err = myCols.Apply(stmt, q); err != nil {
				return "", nil, err
			}
			query, args = stmt.Sql()
		case "sqlite":
			first, rest, err := project(liteCols, lite.postID, q, on)
			if err != nil {
				return "", nil, err
			}
			stmt := jetsqlite.SELECT(first, rest...).FROM(litePosts.INNER_JOIN(liteAuthors, lite.authorID.EQ(lite.postAuthor)))
			if stmt, err = liteCols.Apply(stmt, q); err != nil {
				return "", nil, err
			}
			query, args = stmt.Sql()
		default:
			return "", nil, fmt.Errorf("jet: no dialect for %s", db)
		}
		return query, args, nil
	}
}()
