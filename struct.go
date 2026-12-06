package urlq

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// StructFields declares fields from the urlq tags of a struct. Build it with
// [FieldsOf] and pass it to [NewSchema] like any field.
type StructFields struct {
	typ   reflect.Type
	table string
}

// FieldsOf declares a field for each field of T that has a urlq tag, so a
// schema can come from the model you already have:
//
//	type Post struct {
//		ID      int64        `db:"id"         urlq:"id,sort"`
//		Title   string       `db:"title"      urlq:"title,ops=equality|matching"`
//		Status  string       `db:"status"     urlq:"status,enum=draft|published"`
//		Created time.Time    `db:"created_at" urlq:"created,sort"`
//		Deleted sql.NullTime `db:"deleted_at" urlq:"deleted"`
//		Body    string       `db:"body"` // no tag: not filterable
//	}
//
//	var posts = urlq.NewSchema(urlq.FieldsOf[Post]().Table("p"), urlq.WithLimit(20, 100))
//
// Fields without a urlq tag are left out: the schema is your API, and a new
// column should not join it by accident. The tag is a name followed by
// options:
//
//	sort          the field is sortable
//	hidden        filterable but not selectable
//	null          allow null and notnull (implied by pointers and sql.Null types)
//	ops=a|b       allowed operators: names such as eq or contains, or the sets
//	              equality, comparison, matching, patterns and nullable
//	enum=a|b      only these values, compared with equality operators
//	default=op    the operator used without brackets
//	column=c      the column, when it differs from the db tag
//
// An empty name falls back to the json tag, then to the Go field name in
// lower case. The column comes from column=, then the db tag, then the name.
// Embedded structs are walked as if their fields were T's.
//
// Strings, integers, floats, bools, time.Time, pointers to those and the
// database/sql Null types are supported. Declare anything else with
// [NewField], and leave its struct field untagged.
func FieldsOf[T any]() *StructFields {
	return &StructFields{typ: reflect.TypeFor[T]()}
}

// Table qualifies every column that has no table yet, so "title" becomes
// "p.title".
func (f *StructFields) Table(alias string) *StructFields {
	f.table = alias
	return f
}

func (f *StructFields) apply(s *Schema) {
	if f.typ.Kind() != reflect.Struct {
		s.errs = append(s.errs, fmt.Errorf("FieldsOf[%s]: not a struct", f.typ))
		return
	}
	if err := f.declare(s, f.typ); err != nil {
		s.errs = append(s.errs, fmt.Errorf("FieldsOf[%s]: %w", f.typ, err))
	}
}

func (f *StructFields) declare(s *Schema, t reflect.Type) error {
	for sf := range t.Fields() {
		tag, tagged := sf.Tag.Lookup("urlq")
		if !tagged {
			if sf.Anonymous && indirect(sf.Type).Kind() == reflect.Struct {
				if err := f.declare(s, indirect(sf.Type)); err != nil {
					return err
				}
			}
			continue
		}
		if tag == "-" {
			continue
		}
		if !sf.IsExported() {
			return fmt.Errorf("%s: unexported fields cannot be tagged", sf.Name)
		}
		field, err := f.field(sf, tag)
		if err != nil {
			return fmt.Errorf("%s: %w", sf.Name, err)
		}
		field.apply(s)
	}
	return nil
}

type tagged interface {
	Option
	base() *spec
}

func (f *Field[T]) base() *spec { return &f.spec }

func (f *StructFields) field(sf reflect.StructField, tag string) (tagged, error) {
	name, opts, _ := strings.Cut(tag, ",")
	if name == "" {
		name, _, _ = strings.Cut(sf.Tag.Get("json"), ",")
	}
	if name == "" || name == "-" {
		name = strings.ToLower(sf.Name)
	}

	t, nullable := sf.Type, false
	if t.Kind() == reflect.Pointer {
		t, nullable = t.Elem(), true
	}
	if t.PkgPath() == "database/sql" && strings.HasPrefix(t.Name(), "Null") {
		t, nullable = t.Field(0).Type, true
	}

	var field tagged
	switch {
	case t == reflect.TypeFor[time.Time]():
		field = Time(name)
	case t.Kind() == reflect.String:
		field = String(name)
	case t.Kind() == reflect.Bool:
		field = Bool(name)
	case reflect.Int <= t.Kind() && t.Kind() <= reflect.Uint64:
		field = Int(name)
	case t.Kind() == reflect.Float32 || t.Kind() == reflect.Float64:
		field = Float(name)
	default:
		return nil, fmt.Errorf("unsupported type %s; declare it with NewField", sf.Type)
	}

	sp := field.base()
	sp.column = name
	if db, _, _ := strings.Cut(sf.Tag.Get("db"), ","); db != "" && db != "-" {
		sp.column = db
	}
	for opt := range strings.SplitSeq(opts, ",") {
		key, value, _ := strings.Cut(opt, "=")
		switch key {
		case "":
		case "sort":
			sp.sortable = true
		case "hidden":
			sp.hidden = true
		case "null":
			nullable = true
		case "column":
			sp.column = value
		case "default":
			op, ok := ParseOp(value)
			if !ok {
				return nil, fmt.Errorf("unknown operator %q", value)
			}
			sp.defaultOp = op
		case "enum":
			str, ok := field.(*Field[string])
			if !ok {
				return nil, errors.New("enum needs a string field")
			}
			str.values = strings.Split(value, "|")
			str.Ops(Equality).Check(OneOf(str.values...))
		case "ops":
			ops, err := parseOps(value)
			if err != nil {
				return nil, err
			}
			sp.ops = ops
		default:
			return nil, fmt.Errorf("unknown option %q", opt)
		}
	}
	if nullable {
		sp.ops |= Nullable
	}
	if f.table != "" && !strings.Contains(sp.column, ".") {
		sp.column = f.table + "." + sp.column
	}
	return field, nil
}

var opSets = map[string]OpSet{
	"equality":   Equality,
	"comparison": Comparison,
	"matching":   Matching,
	"patterns":   Patterns,
	"nullable":   Nullable,
}

func parseOps(s string) (OpSet, error) {
	var set OpSet
	for name := range strings.SplitSeq(s, "|") {
		if ops, ok := opSets[name]; ok {
			set |= ops
			continue
		}
		op, ok := ParseOp(name)
		if !ok {
			return 0, fmt.Errorf("unknown operator %q", name)
		}
		set |= Ops(op)
	}
	return set, nil
}

func indirect(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Pointer {
		return t.Elem()
	}
	return t
}
