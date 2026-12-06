package main

import (
	"context"
	"slices"

	"github.com/doug-martin/goqu/v9"
	_ "github.com/doug-martin/goqu/v9/dialect/postgres"
	"github.com/go-jet/jet/v2/postgres"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/dialect"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/AdamShannag/urlq"
	"github.com/AdamShannag/urlq/adapters/urlqbob"
	"github.com/AdamShannag/urlq/adapters/urlqgoqu"
	"github.com/AdamShannag/urlq/adapters/urlqjet"
)

type statement struct {
	SQL  string `json:"sql"`
	Args []any  `json:"args"`
}

type renderer func(ctx context.Context, q *urlq.Query) (page, count statement, err error)

var renderers = map[string]renderer{
	"goqu": renderGoqu,
	"bob":  renderBob,
	"jet":  renderJet,
}

func renderGoqu(_ context.Context, q *urlq.Query) (page, count statement, err error) {
	from := goqu.Dialect("postgres").
		From(goqu.T("posts").As("p")).
		InnerJoin(goqu.T("authors").As("a"), goqu.On(goqu.I("a.id").Eq(goqu.I("p.author_id"))))

	if page.SQL, page.Args, err = urlqgoqu.Select(from, q).ToSQL(); err != nil {
		return page, count, err
	}
	where, err := urlqgoqu.Where(q)
	if err != nil {
		return page, count, err
	}
	ds := from.Select(goqu.COUNT(goqu.Star())).Prepared(true)
	if where != nil {
		ds = ds.Where(where)
	}
	count.SQL, count.Args, err = ds.ToSQL()
	return page, count, err
}

func renderBob(ctx context.Context, q *urlq.Query) (page, count statement, err error) {
	from := sm.From("posts").As("p")
	join := sm.InnerJoin("authors").As("a").On(psql.Quote("a", "id").EQ(psql.Quote("p", "author_id")))

	mod, err := urlqbob.Mod[*dialect.SelectQuery](q)
	if err != nil {
		return page, count, err
	}
	if page.SQL, page.Args, err = psql.Select(from, join, mod).Build(ctx); err != nil {
		return page, count, err
	}
	where, err := urlqbob.Where(q)
	if err != nil {
		return page, count, err
	}
	countQuery := psql.Select(sm.Columns(psql.Raw("count(*)")), from, join)
	if where != nil {
		countQuery.Apply(sm.Where(where))
	}
	count.SQL, count.Args, err = countQuery.Build(ctx)
	return page, count, err
}

var (
	jetPostID     = postgres.IntegerColumn("id")
	jetPostAuthor = postgres.IntegerColumn("author_id")
	jetAuthorID   = postgres.IntegerColumn("id")

	jetPostColumns = []postgres.Column{
		jetPostID, jetPostAuthor,
		postgres.StringColumn("title"), postgres.StringColumn("status"),
		postgres.FloatColumn("score"), postgres.IntegerColumn("views"), postgres.BoolColumn("published"),
		postgres.TimestampzColumn("created_at"), postgres.TimestampzColumn("deleted_at"),
	}
	jetAuthorColumns = []postgres.Column{
		jetAuthorID, postgres.StringColumn("name"), postgres.StringColumn("email"), postgres.StringColumn("country"),
	}
	jetCommentColumns = []postgres.Column{postgres.IntegerColumn("likes"), postgres.StringColumn("body")}

	jetPosts   = postgres.NewTable("", "posts", "p", jetPostColumns...)
	jetAuthors = postgres.NewTable("", "authors", "a", jetAuthorColumns...)
	_          = postgres.NewTable("", "comments", "c", jetCommentColumns...)

	jetColumns = urlqjet.Postgres.Columns(slices.Concat(jetPostColumns, jetAuthorColumns, jetCommentColumns)...)
	jetFrom    = jetPosts.INNER_JOIN(jetAuthors, jetAuthorID.EQ(jetPostAuthor))
)

func renderJet(_ context.Context, q *urlq.Query) (page, count statement, err error) {
	proj, err := jetColumns.Select(q)
	if err != nil {
		return page, count, err
	}
	stmt, err := jetColumns.Apply(postgres.SELECT(proj[0], proj[1:]...).FROM(jetFrom), q)
	if err != nil {
		return page, count, err
	}
	page.SQL, page.Args = stmt.Sql()

	where, err := jetColumns.Where(q)
	if err != nil {
		return page, count, err
	}
	countStmt := postgres.SELECT(postgres.COUNT(postgres.STAR)).FROM(jetFrom)
	if where != nil {
		countStmt = countStmt.WHERE(where)
	}
	count.SQL, count.Args = countStmt.Sql()
	return page, count, nil
}
