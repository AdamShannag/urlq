package urlqhuma_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/AdamShannag/urlq"
	"github.com/AdamShannag/urlq/adapters/urlqhuma"
)

var users = urlq.NewSchema(
	urlq.String("name").Sortable(),
	urlq.Int("age").Check(urlq.Between[int64](0, 150)).Sortable(),
	urlq.Time("created"),
	urlq.Bool("active").Hidden(),
	urlq.WithLimit(20, 100),
	urlq.WithMaxOffset(1000),
	urlq.WithTieBreak("id"),
	urlq.WithCursor(),
)

type userSchema struct{}

func (userSchema) Schema() *urlq.Schema { return users }

type listInput struct {
	urlqhuma.Filter[userSchema]
}

type listOutput struct {
	Body struct {
		Conds int `json:"conds"`
		Limit int `json:"limit"`
	}
}

func newAPI(t *testing.T) humatest.TestAPI {
	_, api := humatest.New(t)
	huma.Register(api, huma.Operation{
		OperationID: "list-users",
		Method:      http.MethodGet,
		Path:        "/users",
		Parameters:  urlqhuma.Params(users),
	}, func(_ context.Context, in *listInput) (*listOutput, error) {
		out := &listOutput{}
		for range in.Query.Conds() {
			out.Body.Conds++
		}
		out.Body.Limit = in.Query.Limit
		return out, nil
	})
	return api
}

func TestFilter(t *testing.T) {
	resp := newAPI(t).Get("/users?name[contains]=jo&(age[gte]=18|active=true)&limit=5")
	if resp.Code != http.StatusOK {
		t.Fatalf("status %d: %s", resp.Code, resp.Body)
	}
	var body struct{ Conds, Limit int }
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Conds != 3 || body.Limit != 5 {
		t.Errorf("got %+v", body)
	}
}

func TestFilterRejects(t *testing.T) {
	resp := newAPI(t).Get("/users?age[gte]=200")
	if resp.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d: %s", resp.Code, resp.Body)
	}
	var body struct {
		Errors []huma.ErrorDetail `json:"errors"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := huma.ErrorDetail{Location: "query.age", Message: `invalid value: "200": must be between 0 and 150 (at offset 9)`}
	if len(body.Errors) != 1 || body.Errors[0].Location != want.Location || body.Errors[0].Message != want.Message {
		t.Errorf("got %+v\nwant %+v", body.Errors, want)
	}
}

func TestParams(t *testing.T) {
	op := newAPI(t).OpenAPI().Paths["/users"].Get
	byName := map[string]*huma.Param{}
	for _, p := range op.Parameters {
		byName[p.Name] = p
	}

	for name, typ := range map[string]string{
		"name": "string", "age": "integer", "created": "string", "active": "boolean",
		"sort": "string", "fields": "string", "limit": "integer", "offset": "integer",
		"cursor": "string",
	} {
		p := byName[name]
		if p == nil {
			t.Errorf("missing parameter %q", name)
			continue
		}
		if p.In != "query" || p.Schema.Type != typ {
			t.Errorf("%s: in %q, type %q; want query, %s", name, p.In, p.Schema.Type, typ)
		}
	}
	if f := byName["created"].Schema.Format; f != "date-time" {
		t.Errorf("created format %q", f)
	}
	if l := byName["limit"].Schema; l.Default != 20 || *l.Maximum != 100 {
		t.Errorf("limit schema: default %v, max %v", l.Default, *l.Maximum)
	}
	if d := byName["fields"].Description; d != "Comma-separated fields to return. Selectable: name, age, created." {
		t.Errorf("fields description: %s", d)
	}
}
