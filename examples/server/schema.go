package main

import (
	"time"

	"github.com/AdamShannag/urlq"
)

type post struct {
	ID        int64      `db:"id"         urlq:"id,sort"`
	AuthorID  int64      `db:"author_id"`
	Title     string     `db:"title"      urlq:"title,sort,ops=equality|matching|patterns"`
	Status    string     `db:"status"     urlq:"status,enum=draft|published|archived"`
	Score     float64    `db:"score"      urlq:"score,sort"`
	Views     int64      `db:"views"      urlq:"views,sort"`
	Published bool       `db:"published"  urlq:"published"`
	Created   time.Time  `db:"created_at" urlq:"created,sort"`
	Deleted   *time.Time `db:"deleted_at" urlq:"deleted"`
}

type author struct {
	ID      int64   `db:"id"`
	Name    string  `db:"name"    urlq:"author.name,sort"`
	Email   *string `db:"email"   urlq:"author.email,ops=equality|matching"`
	Country string  `db:"country" urlq:"author.country,sort,enum=no|se|dk|fi|de|nl|fr|es"`
}

var schema = urlq.NewSchema(
	urlq.FieldsOf[post]().Table("p"),
	urlq.FieldsOf[author]().Table("a"),

	urlq.String("city").Expr("p.meta->>'city'").Nullable().Sortable(),
	urlq.Int("title_length").Expr("char_length(p.title)").Sortable(),

	urlq.Int("comments.likes").Column("c.likes").Exists("comments c", "c.post_id = p.id"),
	urlq.String("comments.body").Column("c.body").Exists("comments c", "c.post_id = p.id"),

	urlq.WithLimit(20, 100),
	urlq.WithMaxOffset(20000),
	urlq.WithDefaultSort("-created"),
	urlq.WithTieBreak("-p.id"),
	urlq.WithAlwaysSelect("p.id"),
	urlq.WithCursor(),
)

var defaultSelect = func() []urlq.Ref {
	fields := "id,title,status,score,views,published,created,deleted,author.name,author.email,author.country,city,title_length"
	q, err := schema.Parse("fields=" + fields)
	if err != nil {
		panic(err)
	}
	return q.Select
}()
