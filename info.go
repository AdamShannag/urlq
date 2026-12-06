package urlq

import (
	"iter"
	"reflect"
	"slices"
)

// FieldInfo describes a declared field, for generating API documentation.
type FieldInfo struct {
	Name       string
	Type       reflect.Type // the T of the Field[T]
	Ops        OpSet
	DefaultOp  Op
	Sortable   bool
	Selectable bool
	Values     []string // the allowed values of an Enum field
}

// Fields yields the schema's fields in declaration order.
func (s *Schema) Fields() iter.Seq[FieldInfo] {
	return func(yield func(FieldInfo) bool) {
		for _, f := range s.specs {
			info := FieldInfo{
				Name:       f.name,
				Type:       f.typ,
				Ops:        f.ops,
				DefaultOp:  f.defaultOp,
				Sortable:   f.sortable,
				Selectable: !f.hidden && f.exists == nil,
				Values:     slices.Clone(f.values),
			}
			if !yield(info) {
				return
			}
		}
	}
}

// Keys returns the names of the reserved keys.
func (s *Schema) Keys() Keys { return s.keys }

// Limits returns the default and maximum page size and the maximum offset.
// Zero means unset.
func (s *Schema) Limits() (def, maxLimit, maxOffset int) {
	return s.defaultLimit, s.maxLimit, s.maxOffset
}
