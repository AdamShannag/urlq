package urlq

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Keys names the reserved query keys. Any of them can be renamed, for
// example to "_sort", when they would clash with a field.
type Keys struct {
	Sort   string
	Limit  string
	Offset string
	Fields string
	Cursor string
}

// Schema is the set of fields a query may use, with the limits that apply.
// Build it once with [NewSchema] and share it; it is safe for concurrent use.
type Schema struct {
	specs  []*spec
	fields map[string]*spec

	keys          Keys
	defaultLimit  int
	maxLimit      int
	maxOffset     int
	maxDepth      int
	maxConds      int
	maxValues     int
	ignoreUnknown bool
	sortRaw       string
	defaultSort   []Sort
	tieBreak      *Sort
	alwaysSelect  []Ref
	cursor        bool
	errs          []error
}

// Option configures a [Schema]. Fields are options too.
type Option interface {
	apply(*Schema)
}

type optionFunc func(*Schema)

func (f optionFunc) apply(s *Schema) { f(s) }

// WithKeys renames the reserved keys. Empty names keep their default.
func WithKeys(k Keys) Option {
	return optionFunc(func(s *Schema) {
		s.keys.Sort = cmp.Or(k.Sort, s.keys.Sort)
		s.keys.Limit = cmp.Or(k.Limit, s.keys.Limit)
		s.keys.Offset = cmp.Or(k.Offset, s.keys.Offset)
		s.keys.Fields = cmp.Or(k.Fields, s.keys.Fields)
		s.keys.Cursor = cmp.Or(k.Cursor, s.keys.Cursor)
	})
}

// WithLimit sets the page size used when the request gives none, and the
// largest one it may ask for. A maximum of 0 means no cap; a def of 0 with a
// cap means the cap.
func WithLimit(def, maximum int) Option {
	return optionFunc(func(s *Schema) { s.defaultLimit, s.maxLimit = def, maximum })
}

// WithMaxOffset caps the offset. Deep offsets are slow on most databases.
func WithMaxOffset(n int) Option {
	return optionFunc(func(s *Schema) { s.maxOffset = n })
}

// WithMaxDepth caps how deeply groups may nest. The default is 8.
func WithMaxDepth(n int) Option {
	return optionFunc(func(s *Schema) { s.maxDepth = n })
}

// WithMaxConds caps the number of conditions in one query. The default is 64.
func WithMaxConds(n int) Option {
	return optionFunc(func(s *Schema) { s.maxConds = n })
}

// WithMaxValues caps the values in one condition, such as the list given to
// in. The default is 100.
func WithMaxValues(n int) Option {
	return optionFunc(func(s *Schema) { s.maxValues = n })
}

// WithDefaultSort sets the order used when the request gives none, written as
// it would be in the query string: "-created_at,id".
func WithDefaultSort(sort string) Option {
	return optionFunc(func(s *Schema) { s.sortRaw = sort })
}

// WithTieBreak adds a final sort on a unique column, such as "p.id", unless
// the order already includes it. Without one, rows that tie come back in any
// order, and pages overlap or skip rows. The column need not be a field.
//
//	urlq.WithTieBreak("-p.id") // newest first among ties
func WithTieBreak(column string) Option {
	return optionFunc(func(s *Schema) {
		name, desc := strings.CutPrefix(column, "-")
		s.tieBreak = &Sort{Column: name, Desc: desc}
	})
}

// WithAlwaysSelect keeps columns in every response that names its fields, so
// code that needs an id for links or scanning still gets it. Requests
// without fields keep the caller's columns.
//
//	urlq.WithAlwaysSelect("p.id") // fields=title selects p.id, title
func WithAlwaysSelect(columns ...string) Option {
	return optionFunc(func(s *Schema) {
		for _, c := range columns {
			s.alwaysSelect = append(s.alwaysSelect, Ref{Column: c})
		}
	})
}

// IgnoreUnknown drops top-level keys that are not fields instead of
// rejecting the query, which helps when the same query string also carries
// parameters for other code. Unknown keys inside a group are still an error,
// since dropping them would change what the group means.
func IgnoreUnknown() Option {
	return optionFunc(func(s *Schema) { s.ignoreUnknown = true })
}

// NewSchema builds a schema from fields and options. It panics if the
// definition is invalid, such as a duplicate field or an operator a field's
// type cannot support, since that is a bug in the calling code.
func NewSchema(opts ...Option) *Schema {
	s := &Schema{
		keys:      Keys{Sort: "sort", Limit: "limit", Offset: "offset", Fields: "fields", Cursor: "cursor"},
		maxDepth:  8,
		maxConds:  64,
		maxValues: 100,
	}
	for _, opt := range opts {
		opt.apply(s)
	}
	if err := s.init(); err != nil {
		panic("urlq: " + err.Error())
	}
	return s
}

func (s *Schema) init() error {
	if s.defaultLimit < 0 || s.maxLimit < 0 || s.maxOffset < 0 {
		return errors.New("limits must not be negative")
	}
	if s.maxLimit > 0 && s.defaultLimit > s.maxLimit {
		return fmt.Errorf("default limit %d is above the max %d", s.defaultLimit, s.maxLimit)
	}
	if err := errors.Join(s.errs...); err != nil {
		return err
	}
	if s.tieBreak != nil && s.tieBreak.Column == "" {
		return errors.New("empty tie-break column")
	}
	if slices.ContainsFunc(s.alwaysSelect, func(r Ref) bool { return r.Column == "" }) {
		return errors.New("empty column in WithAlwaysSelect")
	}
	if !s.cursor {
		s.keys.Cursor = ""
	} else if s.tieBreak == nil {
		return errors.New("WithCursor needs WithTieBreak, so that every row has a unique position")
	}
	if s.maxLimit > 0 && s.defaultLimit == 0 {
		s.defaultLimit = s.maxLimit
	}

	s.fields = make(map[string]*spec, len(s.specs))
	for _, f := range s.specs {
		if err := f.validate(); err != nil {
			return fmt.Errorf("field %q: %w", f.name, err)
		}
		if _, dup := s.fields[f.name]; dup {
			return fmt.Errorf("field %q declared twice", f.name)
		}
		if s.reserved(f.name) {
			return fmt.Errorf("field %q clashes with a reserved key; rename it with WithKeys", f.name)
		}
		s.fields[f.name] = f
	}

	if s.sortRaw != "" {
		sort, err := s.parseSort(s.sortRaw, 0)
		if err != nil {
			return fmt.Errorf("default sort: %w", err)
		}
		s.defaultSort = sort
	}
	return nil
}

func (s *Schema) reserved(key string) bool {
	return s.reservedIndex(key) >= 0
}

func (f *spec) validate() error {
	if f.name == "" || strings.ContainsAny(f.name, "[]=&|(),%+") {
		return errors.New("name must be non-empty and free of query syntax")
	}
	if f.column == "" && f.expr == "" {
		return errors.New("empty column")
	}
	if strings.Contains(f.expr, "?") {
		return errors.New("expression must not contain '?'")
	}
	if e := f.exists; e != nil {
		switch {
		case e.From == "" || e.Where == "":
			return errors.New("an Exists field needs both from and where")
		case strings.Contains(e.From+e.Where, "?"):
			return errors.New("an Exists subquery must not contain '?'")
		case f.sortable:
			return errors.New("an Exists field cannot be sortable")
		}
	}
	if !f.text && f.ops&(Matching|Patterns) != 0 {
		return errors.New("matching operators need a string field")
	}
	if f.ops != 0 && !f.ops.Has(f.defaultOp) {
		return fmt.Errorf("default operator %s is not allowed", f.defaultOp)
	}
	return nil
}

func (f *spec) ref() Ref {
	if f.expr != "" {
		return Ref{Field: f.name, Expr: f.expr}
	}
	return Ref{Field: f.name, Column: f.column}
}
