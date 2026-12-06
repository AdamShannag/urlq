package urlq

import (
	"iter"
	"math/bits"
)

// Op is a comparison operator. In a query string it goes in brackets after
// the field name: age[gte]=18.
type Op uint8

// The operators, named in query strings as eq, ne, gt and so on.
const (
	Eq Op = iota + 1
	Ne
	Gt
	Gte
	Lt
	Lte
	In
	NotIn
	Like
	NotLike
	ILike
	NotILike
	Contains
	IContains
	Prefix
	Suffix
	IsNull
	NotNull

	opCount = iota
)

var opNames = [opCount + 1]string{
	Eq:        "eq",
	Ne:        "ne",
	Gt:        "gt",
	Gte:       "gte",
	Lt:        "lt",
	Lte:       "lte",
	In:        "in",
	NotIn:     "nin",
	Like:      "like",
	NotLike:   "nlike",
	ILike:     "ilike",
	NotILike:  "nilike",
	Contains:  "contains",
	IContains: "icontains",
	Prefix:    "prefix",
	Suffix:    "suffix",
	IsNull:    "null",
	NotNull:   "notnull",
}

// String returns the name used in query strings.
func (o Op) String() string {
	if o == 0 || int(o) > opCount {
		return "invalid"
	}
	return opNames[o]
}

// ParseOp looks up an operator by its query-string name.
func ParseOp(name string) (Op, bool) {
	for op := Eq; op <= opCount; op++ {
		if opNames[op] == name {
			return op, true
		}
	}
	return 0, false
}

// IsMatch reports whether o compiles to a LIKE expression. Use [Pattern]
// to get the pattern to bind.
func (o Op) IsMatch() bool { return o >= Like && o <= Suffix }

// Folds reports whether o matches case-insensitively.
func (o Op) Folds() bool { return o == ILike || o == NotILike || o == IContains }

// Negated reports whether o excludes rather than selects rows. Several values
// given to a negated operator are joined with AND; otherwise with OR.
func (o Op) Negated() bool {
	switch o {
	case Ne, NotIn, NotLike, NotILike, NotNull:
		return true
	default:
		return false
	}
}

func (o Op) takesList() bool { return o == In || o == NotIn }

func (o Op) takesValue() bool { return o != IsNull && o != NotNull }

// OpSet is a set of operators.
type OpSet uint32

// Common operator sets. Fields pick a sensible default from these based on
// their type; override it with [Field.Ops].
const (
	Equality   = OpSet(1<<Eq | 1<<Ne | 1<<In | 1<<NotIn)
	Comparison = Equality | OpSet(1<<Gt|1<<Gte|1<<Lt|1<<Lte)
	Matching   = OpSet(1<<Contains | 1<<IContains | 1<<Prefix | 1<<Suffix)
	Patterns   = OpSet(1<<Like | 1<<NotLike | 1<<ILike | 1<<NotILike)
	Nullable   = OpSet(1<<IsNull | 1<<NotNull)
)

// Ops builds a set from individual operators.
func Ops(ops ...Op) OpSet {
	var s OpSet
	for _, op := range ops {
		s |= 1 << op
	}
	return s
}

// Has reports whether op is in s.
func (s OpSet) Has(op Op) bool { return s&(1<<op) != 0 }

// All yields the operators in s in declaration order.
func (s OpSet) All() iter.Seq[Op] {
	return func(yield func(Op) bool) {
		for rest := uint32(s); rest != 0; rest &= rest - 1 {
			if !yield(Op(bits.TrailingZeros32(rest))) { //nolint:gosec // rest != 0, so at most 31
				return
			}
		}
	}
}

// Len returns the number of operators in s.
func (s OpSet) Len() int { return bits.OnesCount32(uint32(s)) }
