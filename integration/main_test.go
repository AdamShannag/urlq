package integration

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go"
	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	_ "modernc.org/sqlite"

	"github.com/AdamShannag/urlq"
)

type database struct {
	name   string
	db     *sql.DB
	schema *urlq.Schema

	nullsFirst bool
}

var databases []*database

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "integration:", err)
		code = 1
	}
	os.Exit(code)
}

func run(m *testing.M) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	dir, err := os.MkdirTemp("", "urlq-integration")
	if err != nil {
		return 0, err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	var (
		wg      sync.WaitGroup
		pg, my  *database
		errs    [3]error
		closers []func()
		mu      sync.Mutex
	)
	onClose := func(f func()) {
		mu.Lock()
		closers = append(closers, f)
		mu.Unlock()
	}
	defer func() {
		for _, f := range closers {
			f()
		}
	}()

	wg.Go(func() { pg, errs[0] = startPostgres(ctx, onClose) })
	wg.Go(func() { my, errs[1] = startMySQL(ctx, onClose) })
	lite, err := startSQLite(ctx, filepath.Join(dir, "urlq.db"))
	errs[2] = err
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return 0, err
		}
	}
	databases = []*database{pg, my, lite}
	return m.Run(), nil
}

func startPostgres(ctx context.Context, onClose func(func())) (*database, error) {
	ctr, err := tcpostgres.Run(ctx, cmp.Or(os.Getenv("URLQ_POSTGRES_IMAGE"), "postgres:18"),
		tcpostgres.WithDatabase("urlq"),
		tcpostgres.WithUsername("urlq"),
		tcpostgres.WithPassword("urlq"),
		tcpostgres.BasicWaitStrategies(),
	)
	onClose(func() { _ = testcontainers.TerminateContainer(ctr) })
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, err
	}
	db, err := open(ctx, "pgx", dsn, onClose)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	err = seed(ctx, db, ddl{text: "TEXT", double: "DOUBLE PRECISION", boolean: "BOOLEAN", timestamp: "TIMESTAMPTZ", json: "JSONB"},
		func(i int) string { return "$" + strconv.Itoa(i) })
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	return &database{
		name:   "postgres",
		db:     db,
		schema: newSchema("p.meta->>'city'", "char_length(p.title)"),
	}, nil
}

func startMySQL(ctx context.Context, onClose func(func())) (*database, error) {
	ctr, err := tcmysql.Run(ctx, cmp.Or(os.Getenv("URLQ_MYSQL_IMAGE"), "mysql:8.0.35"),
		tcmysql.WithDatabase("urlq"),
		tcmysql.WithUsername("urlq"),
		tcmysql.WithPassword("urlq"),
	)
	onClose(func() { _ = testcontainers.TerminateContainer(ctr) })
	if err != nil {
		return nil, fmt.Errorf("mysql: %w", err)
	}
	dsn, err := ctr.ConnectionString(ctx, "parseTime=true", "loc=UTC")
	if err != nil {
		return nil, err
	}
	db, err := open(ctx, "mysql", dsn, onClose)
	if err != nil {
		return nil, fmt.Errorf("mysql: %w", err)
	}
	err = seed(ctx, db, ddl{
		text: "VARCHAR(255)", double: "DOUBLE", boolean: "BOOLEAN", timestamp: "DATETIME(6)", json: "JSON",
		tableOptions: " DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_bin",
	}, func(int) string { return "?" })
	if err != nil {
		return nil, fmt.Errorf("mysql: %w", err)
	}
	return &database{
		name:       "mysql",
		db:         db,
		schema:     newSchema("p.meta->>'$.city'", "CHAR_LENGTH(p.title)"),
		nullsFirst: true,
	}, nil
}

func startSQLite(ctx context.Context, path string) (*database, error) {
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=case_sensitive_like(1)&_time_format=sqlite"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	err = seed(ctx, db, ddl{text: "TEXT", double: "REAL", boolean: "BOOLEAN", timestamp: "DATETIME", json: "TEXT"},
		func(int) string { return "?" })
	if err != nil {
		return nil, fmt.Errorf("sqlite: %w", err)
	}
	return &database{
		name:       "sqlite",
		db:         db,
		schema:     newSchema("p.meta->>'$.city'", "length(p.title)"),
		nullsFirst: true,
	}, nil
}

func open(ctx context.Context, driver, dsn string, onClose func(func())) (*sql.DB, error) {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	onClose(func() { _ = db.Close() })
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	return db, nil
}

type postRow struct {
	ID        int64      `db:"id"         urlq:"id,sort"`
	AuthorID  int64      `db:"author_id"`
	Title     string     `db:"title"      urlq:"title,ops=equality|matching|patterns"`
	Status    string     `db:"status"     urlq:"status,enum=draft|published|archived"`
	Score     float64    `db:"score"      urlq:"score,sort"`
	Views     int64      `db:"views"      urlq:"views,sort"`
	Published bool       `db:"published"  urlq:"published"`
	Created   time.Time  `db:"created_at" urlq:"created,sort"`
	Deleted   *time.Time `db:"deleted_at" urlq:"deleted"`
}

type authorRow struct {
	ID      int64   `db:"id"`
	Name    string  `db:"name"    urlq:"author.name,sort"`
	Email   *string `db:"email"   urlq:"author.email,ops=equality"`
	Country string  `db:"country" urlq:"author.country,enum=no|se|dk"`
}

func newSchema(city, titleLength string) *urlq.Schema {
	return urlq.NewSchema(
		urlq.FieldsOf[postRow]().Table("p"),
		urlq.FieldsOf[authorRow]().Table("a"),

		urlq.String("city").Expr(city).Nullable().Sortable(),
		urlq.Int("title_length").Expr(titleLength).Sortable(),

		urlq.Int("comments.likes").Column("c.likes").Exists("comments c", "c.post_id = p.id"),
		urlq.String("comments.body").Column("c.body").Exists("comments c", "c.post_id = p.id"),

		urlq.WithLimit(50, 100),
		urlq.WithMaxConds(1000),
		urlq.WithTieBreak("p.id"),
		urlq.WithAlwaysSelect("p.id"),
		urlq.WithCursor(),
	)
}
