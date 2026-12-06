package urlq_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/AdamShannag/urlq"
)

var posts = urlq.NewSchema(
	urlq.String("title").Sortable(),
	urlq.Int("views").Sortable(),
	urlq.Time("created").Column("p.created_at").Sortable(),
	urlq.Enum("status", "draft", "published"),
	urlq.String("rank").Expr("lower(title)").Sortable(),
	urlq.WithDefaultSort("-created"),
	urlq.WithTieBreak("-p.id"),
	urlq.WithLimit(20, 100),
	urlq.WithCursor(),
)

func sqlOf(n urlq.Node) string {
	switch n := n.(type) {
	case *urlq.Cond:
		name := n.Column
		if name == "" {
			name = n.Expr
		}
		if n.Field != "" {
			name = "field:" + n.Field
		}
		return fmt.Sprintf("%s %s %v", name, n.Op, n.Values[0])
	case *urlq.Group:
		parts := make([]string, len(n.Nodes))
		for i, c := range n.Nodes {
			parts[i] = sqlOf(c)
		}
		sep := " AND "
		if n.Or {
			sep = " OR "
		}
		return "(" + strings.Join(parts, sep) + ")"
	}
	return ""
}

func TestCursorRoundTrip(t *testing.T) {
	created := time.Date(2026, 3, 1, 10, 20, 30, 123456000, time.UTC)
	q, err := posts.Parse("status=published&sort=views,-created")
	if err != nil {
		t.Fatal(err)
	}
	next := *q
	next.After = []any{int64(42), created, 7}
	link := posts.Encode(&next)
	if !strings.HasPrefix(link, "status=published&sort=views,-created&limit=20&cursor=") {
		t.Fatalf("link = %s", link)
	}

	got, err := posts.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	if want := []any{int64(42), created, int64(7)}; !reflect.DeepEqual(got.After, want) {
		t.Errorf("After = %#v, want %#v", got.After, want)
	}
	if again := posts.Encode(got); again != link {
		t.Errorf("Encode(Parse(link)) = %s, want %s", again, link)
	}

	want := "(field:status eq published AND (views gte 42 AND (views gt 42 OR (views eq 42 AND " +
		"(p.created_at lt 2026-03-01 10:20:30.123456 +0000 UTC OR (p.created_at eq 2026-03-01 10:20:30.123456 +0000 UTC AND p.id lt 7))))))"
	if s := sqlOf(got.Filter); s != want {
		t.Errorf("filter\n got %s\nwant %s", s, want)
	}
	if got.Offset != 0 || got.Limit != 20 {
		t.Errorf("paging = %d, %d", got.Limit, got.Offset)
	}
}

func TestCursorSingleTerm(t *testing.T) {
	s := urlq.NewSchema(urlq.WithTieBreak("id"), urlq.WithCursor())
	q, _ := s.Parse("")
	q, err := s.Parse("cursor=" + q.Cursor(int64(9)))
	if err != nil {
		t.Fatal(err)
	}
	if got := sqlOf(q.Filter); got != "id gt 9" {
		t.Errorf("filter = %s", got)
	}
}

func TestCursorExpr(t *testing.T) {
	q, _ := posts.Parse("sort=rank")
	q, err := posts.Parse("sort=rank&cursor=" + q.Cursor("abc", int64(3)))
	if err != nil {
		t.Fatal(err)
	}
	want := "(lower(title) gte abc AND (lower(title) gt abc OR (lower(title) eq abc AND p.id lt 3)))"
	if got := sqlOf(q.Filter); got != want {
		t.Errorf("filter = %s", got)
	}
}

func TestCursorErrors(t *testing.T) {
	q, _ := posts.Parse("")
	valid := q.Cursor(time.Now(), int64(1))
	tests := []struct {
		raw  string
		kind error
		msg  string
	}{
		{"cursor=" + valid + "&offset=20", urlq.ErrValue, "cannot be combined with offset"},
		{"cursor=" + valid + "&sort=views", urlq.ErrValue, "different sort"},
		{"cursor=@@@", urlq.ErrValue, "malformed"},
		{"cursor=" + q.Cursor(time.Now()), urlq.ErrValue, "different sort"},
		{"cursor=" + q.Cursor("yesterday", int64(1)), urlq.ErrValue, "created: bad value"},
		{"cursor=" + q.Cursor(nil, int64(1)), urlq.ErrValue, "NULL"},
		{"cursor=" + q.Cursor(time.Now(), (*int64)(nil)), urlq.ErrValue, "NULL"},
		{"cursor=" + strings.Repeat("a", 5000), urlq.ErrLimit, "longer than"},
		{"cursor=a&cursor=b", urlq.ErrSyntax, "more than once"},
	}
	for _, tt := range tests {
		_, err := posts.Parse(tt.raw)
		if !errors.Is(err, tt.kind) || !strings.Contains(err.Error(), tt.msg) {
			t.Errorf("Parse(%.60s) = %v, want %v containing %q", tt.raw, err, tt.kind, tt.msg)
		}
	}
}

func TestCursorTieBreakKeepsType(t *testing.T) {
	q, _ := posts.Parse("")
	created := time.Now().UTC()
	for _, id := range []any{"9b2f", int32(5), uint8(5), 2.5, true} {
		got, err := posts.Parse("cursor=" + q.Cursor(created, id))
		if err != nil {
			t.Errorf("%T: %v", id, err)
			continue
		}
		want := reflect.ValueOf(id)
		switch want.Kind() {
		case reflect.Int32, reflect.Uint8:
			want = reflect.ValueOf(int64(5))
		default:
		}
		if !reflect.DeepEqual(got.After[1], want.Interface()) {
			t.Errorf("%T: After[1] = %#v", id, got.After[1])
		}
	}
	ptr := int64(4)
	got, err := posts.Parse("cursor=" + q.Cursor(&created, &ptr))
	if err != nil || got.After[1] != int64(4) {
		t.Errorf("pointers: %v, %#v", err, got)
	}
}

func TestCursorIsOptIn(t *testing.T) {
	s := urlq.NewSchema(urlq.String("cursor"), urlq.WithTieBreak("id"))
	if s.Keys().Cursor != "" {
		t.Errorf("Keys().Cursor = %q without WithCursor", s.Keys().Cursor)
	}
	if _, err := s.Parse("cursor=abc"); err != nil {
		t.Errorf("a field named cursor: %v", err)
	}
	q := &urlq.Query{After: []any{1}}
	if got := s.Encode(q); got != "" {
		t.Errorf("Encode without WithCursor = %q", got)
	}

	renamed := urlq.NewSchema(urlq.String("cursor"), urlq.WithTieBreak("id"), urlq.WithCursor(), urlq.WithKeys(urlq.Keys{Cursor: "after"}))
	if renamed.Keys().Cursor != "after" {
		t.Errorf("renamed key = %q", renamed.Keys().Cursor)
	}
}

func TestCursorNeedsTieBreak(t *testing.T) {
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "WithTieBreak") {
			t.Errorf("recover() = %v", r)
		}
	}()
	urlq.NewSchema(urlq.WithCursor())
}

func TestCursorKeyClash(t *testing.T) {
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "reserved") {
			t.Errorf("recover() = %v", r)
		}
	}()
	urlq.NewSchema(urlq.String("cursor"), urlq.WithTieBreak("id"), urlq.WithCursor())
}

func TestCursorInSchemaJSON(t *testing.T) {
	b, err := posts.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"cursor":"cursor"`) {
		t.Errorf("JSON lacks the cursor key: %s", b)
	}
	b, _ = users.MarshalJSON()
	if strings.Contains(string(b), `"cursor"`) {
		t.Errorf("JSON has a cursor key without WithCursor: %s", b)
	}
}

func TestCursorBefore(t *testing.T) {
	q, err := posts.Parse("sort=views")
	if err != nil {
		t.Fatal(err)
	}
	back, err := posts.Parse("sort=views&cursor=" + q.CursorBefore(int64(42), 7))
	if err != nil {
		t.Fatal(err)
	}
	if !back.Before {
		t.Fatal("Before is not set")
	}
	if got := sqlOf(back.Filter); got != "(views lte 42 AND (views lt 42 OR (views eq 42 AND p.id gt 7)))" {
		t.Errorf("filter = %s", got)
	}
	if back.Sort[0].Desc != true || back.Sort[1].Desc != false {
		t.Errorf("sort is not reversed: %+v", back.Sort)
	}

	link := posts.Encode(back)
	if !strings.HasPrefix(link, "sort=views&limit=20&cursor=") {
		t.Errorf("Encode writes the reversed sort: %s", link)
	}
	if again, err := posts.Parse(link); err != nil || !again.Before {
		t.Errorf("Parse(Encode(back)) = %v, %v", again, err)
	}

	next := *back
	next.After, next.Before = []any{int64(50), 9}, false
	fwd, err := posts.Parse(posts.Encode(&next))
	if err != nil || fwd.Before || fwd.Sort[0].Desc {
		t.Errorf("forward from a backward page: %+v, %v", fwd, err)
	}
	if got := sqlOf(fwd.Filter); got != "(views gte 50 AND (views gt 50 OR (views eq 50 AND p.id lt 9)))" {
		t.Errorf("filter = %s", got)
	}
}
