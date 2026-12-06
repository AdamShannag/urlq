package urlq_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/AdamShannag/urlq"
)

func TestSchemaJSON(t *testing.T) {
	type row struct {
		Status string `urlq:"status,enum=draft|live"`
	}
	s := urlq.NewSchema(
		urlq.Int("age").Sortable(),
		urlq.Time("created").Ops(urlq.Comparison).Nullable(),
		urlq.Float("score").Hidden(),
		urlq.Bool("active"),
		urlq.NewField("at", func(string) (time.Time, error) { return time.Time{}, nil }).Ops(urlq.Equality),
		urlq.Enum("role", "admin", "member"),
		urlq.FieldsOf[row](),
		urlq.Int("orders.total").Exists("orders o", "o.user_id = u.id"),
		urlq.WithKeys(urlq.Keys{Sort: "_sort"}),
		urlq.WithLimit(20, 100),
		urlq.WithMaxOffset(1000),
	)
	got, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"keys":{"sort":"_sort","limit":"limit","offset":"offset","fields":"fields"},` +
		`"limit":20,"maxLimit":100,"maxOffset":1000,"fields":[` +
		`{"name":"age","type":"int","ops":["eq","ne","gt","gte","lt","lte","in","nin"],"defaultOp":"eq","sortable":true,"selectable":true},` +
		`{"name":"created","type":"time","ops":["eq","ne","gt","gte","lt","lte","in","nin","null","notnull"],"defaultOp":"eq","sortable":false,"selectable":true},` +
		`{"name":"score","type":"float","ops":["eq","ne","gt","gte","lt","lte","in","nin"],"defaultOp":"eq","sortable":false,"selectable":false},` +
		`{"name":"active","type":"bool","ops":["eq","ne"],"defaultOp":"eq","sortable":false,"selectable":true},` +
		`{"name":"at","type":"time","ops":["eq","ne","in","nin"],"defaultOp":"eq","sortable":false,"selectable":true},` +
		`{"name":"role","type":"string","ops":["eq","ne","in","nin"],"defaultOp":"eq","sortable":false,"selectable":true,"values":["admin","member"]},` +
		`{"name":"status","type":"string","ops":["eq","ne","in","nin"],"defaultOp":"eq","sortable":false,"selectable":true,"values":["draft","live"]},` +
		`{"name":"orders.total","type":"int","ops":["eq","ne","gt","gte","lt","lte","in","nin"],"defaultOp":"eq","sortable":false,"selectable":false}]}`
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
