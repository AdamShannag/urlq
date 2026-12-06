package integration

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type author struct {
	id      int64
	name    string
	email   *string
	country string
}

type post struct {
	id        int64
	authorID  int64
	title     string
	status    string
	score     float64
	views     int64
	published bool
	created   time.Time
	deleted   *time.Time
	city      *string
}

type comment struct {
	id       int64
	postID   int64
	authorID int64
	likes    int64
	body     string
}

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

var authors = []author{
	{1, "alice", new("alice@example.com"), "no"},
	{2, "bob", nil, "se"},
	{3, "carol", new("carol@example.com"), "no"},
	{4, "dave", nil, "dk"},
}

var posts = []post{
	{1, 1, "Go generics in practice", "published", 4.5, 1200, true, at("2026-01-05T10:00:00Z"), nil, new("oslo")},
	{2, 1, "50% off: a pricing story", "published", 3.25, 300, true, at("2026-01-20T08:30:00Z"), nil, new("bergen")},
	{3, 2, "snake_case vs camelCase", "draft", 2.0, 0, false, at("2026-02-01T00:00:00Z"), nil, nil},
	{4, 2, "Bang! Escaping in LIKE", "published", 4.75, 860, true, at("2026-02-14T12:00:00Z"), nil, new("stockholm")},
	{5, 3, "Café culture & code", "archived", 3.5, 150, false, at("2026-03-01T00:00:00Z"), new(at("2026-06-01T00:00:00Z")), new("oslo")},
	{6, 3, "Ünïcode titles, commas (and parens)", "published", 4.0, 975, true, at("2026-03-15T18:45:00Z"), nil, new("copenhagen")},
	{7, 4, "pipes | and ampersands", "draft", 1.5, 12, false, at("2026-04-02T09:00:00Z"), nil, nil},
	{8, 4, "GO GO GO", "published", 2.75, 4100, true, at("2026-04-30T23:59:59Z"), nil, new("oslo")},
	{9, 1, "Testing with containers", "published", 5.0, 2300, true, at("2026-05-10T07:15:00Z"), nil, new("bergen")},
	{10, 2, "Nulls, NOT IN and three-valued logic", "archived", 3.0, 640, false, at("2026-05-31T00:00:00Z"), new(at("2026-07-01T00:00:00Z")), new("stockholm")},
	{11, 3, "100_percent coverage?", "draft", 0.5, 5, false, at("2026-06-15T14:00:00Z"), nil, nil},
	{12, 4, "Plus+signs and spaces", "published", 3.75, 410, true, at("2026-07-04T16:20:00Z"), nil, new("copenhagen")},
}

var comments = []comment{
	{1, 1, 2, 15, "great intro"},
	{2, 1, 3, 3, "typo in example"},
	{3, 2, 1, 0, "self reply"},
	{4, 3, 4, 8, "snake wins"},
	{5, 4, 3, 42, "escaping! finally"},
	{6, 4, 1, 7, "nice"},
	{7, 5, 4, 1, "merci"},
	{8, 6, 2, 20, "ÜBER cool"},
	{9, 8, 1, 99, "go go"},
	{10, 8, 2, 98, "GO!"},
	{11, 9, 3, 11, "containers ftw"},
	{12, 9, 4, 2, "flaky?"},
	{13, 10, 1, 5, "null is not false"},
	{14, 12, 3, 0, "plus or space?"},
}

var authorByID = func() map[int64]author {
	m := make(map[int64]author, len(authors))
	for _, a := range authors {
		m[a.id] = a
	}
	return m
}()

type ddl struct {
	text, double, boolean, timestamp, json, tableOptions string
}

func (d ddl) statements() []string {
	return []string{
		fmt.Sprintf(`CREATE TABLE authors (
			id BIGINT PRIMARY KEY, name %[1]s NOT NULL, email %[1]s, country %[1]s NOT NULL
		)%[2]s`, d.text, d.tableOptions),
		fmt.Sprintf(`CREATE TABLE posts (
			id BIGINT PRIMARY KEY, author_id BIGINT NOT NULL REFERENCES authors (id),
			title %[1]s NOT NULL, status %[1]s NOT NULL, score %[2]s NOT NULL, views BIGINT NOT NULL,
			published %[3]s NOT NULL, created_at %[4]s NOT NULL, deleted_at %[4]s, meta %[5]s NOT NULL
		)%[6]s`, d.text, d.double, d.boolean, d.timestamp, d.json, d.tableOptions),
		fmt.Sprintf(`CREATE TABLE comments (
			id BIGINT PRIMARY KEY, post_id BIGINT NOT NULL REFERENCES posts (id),
			author_id BIGINT NOT NULL REFERENCES authors (id), likes BIGINT NOT NULL, body %[1]s NOT NULL
		)%[2]s`, d.text, d.tableOptions),
	}
}

func seed(ctx context.Context, db *sql.DB, schema ddl, placeholder func(int) string) error {
	for _, stmt := range schema.statements() {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("%w\n%s", err, stmt)
		}
	}
	insert := func(table string, rows [][]any) error {
		for _, row := range rows {
			marks := make([]string, len(row))
			for i := range row {
				marks[i] = placeholder(i + 1)
			}
			stmt := "INSERT INTO " + table + " VALUES (" + strings.Join(marks, ", ") + ")"
			if _, err := db.ExecContext(ctx, stmt, row...); err != nil {
				return fmt.Errorf("%s: %w", table, err)
			}
		}
		return nil
	}

	var rows [][]any
	for _, a := range authors {
		rows = append(rows, []any{a.id, a.name, a.email, a.country})
	}
	if err := insert("authors", rows); err != nil {
		return err
	}

	rows = rows[:0]
	for _, p := range posts {
		meta := "{}"
		if p.city != nil {
			meta = fmt.Sprintf(`{"city": %q}`, *p.city)
		}
		rows = append(rows, []any{p.id, p.authorID, p.title, p.status, p.score, p.views, p.published, p.created, p.deleted, meta})
	}
	if err := insert("posts", rows); err != nil {
		return err
	}

	rows = rows[:0]
	for _, c := range comments {
		rows = append(rows, []any{c.id, c.postID, c.authorID, c.likes, c.body})
	}
	return insert("comments", rows)
}
