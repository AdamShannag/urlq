package urlq

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Parse parses a raw query string, as found in url.URL.RawQuery.
//
// Pass it still escaped. The structure (& | ( ) [ ] = ,) is read from the raw
// bytes first and each key and value is unescaped afterwards, so a literal
// "&" or "," inside a value must be sent as %26 or %2C.
//
// The grammar, loosely:
//
//	query  = clause *("&" clause)
//	clause = choice | reserved
//	choice = term *("|" term)
//	term   = "(" choice *("&" choice) ")" | cond | value
//	cond   = field ["[" op "]"] ["=" value *("," value)]
//
// "|" binds tighter than "&", so a=1|b=2&c=3 means (a=1 OR b=2) AND c=3. A
// bare value after "|" repeats the previous field and operator: name=a|b.
func (s *Schema) Parse(raw string) (*Query, error) {
	p := parser{s: s, src: raw}
	return p.parse()
}

type parser struct {
	s        *Schema
	src      string
	pos      int
	depth    int
	conds    int
	seen     [5]bool
	limitSet bool
	cursor   string
	cursorAt int
}

const (
	keySort = iota
	keyLimit
	keyOffset
	keyFields
	keyCursor
)

type key struct {
	f  *spec
	op Op
}

func (p *parser) parse() (*Query, error) {
	q := &Query{}
	filters := make([]Node, 0, strings.Count(p.src, "&")+1)
	for {
		for p.eat('&') {
		}
		if p.eof() {
			break
		}
		n, err := p.clause(q)
		if err != nil {
			return nil, err
		}
		if n != nil {
			filters = append(filters, n)
		}
		if !p.eof() && p.peek() != '&' {
			return nil, errorf(ErrSyntax, p.pos, "", "unexpected %q", p.peek())
		}
	}
	q.Filter = collapse(false, filters)

	if !p.limitSet {
		q.Limit = p.s.defaultLimit
	}
	if q.Sort == nil {
		q.Sort = slices.Clone(p.s.defaultSort)
	}
	if t := p.s.tieBreak; t != nil && !slices.ContainsFunc(q.Sort, func(o Sort) bool { return o.Column == t.Column }) {
		q.Sort = append(q.Sort, *t)
	}
	if p.cursor != "" {
		if q.Offset > 0 {
			return nil, errorf(ErrValue, p.cursorAt, p.s.keys.Cursor, "cannot be combined with %s", p.s.keys.Offset)
		}
		after, before, err := p.s.decodeCursor(p.cursor, q.Sort, p.cursorAt)
		if err != nil {
			return nil, err
		}
		if before {
			q.Sort, q.Before, q.reversed = reverse(q.Sort), true, true
		}
		q.After = after
		q.And(keyset(q.Sort, after))
	}
	return q, nil
}

func (p *parser) clause(q *Query) (Node, error) {
	if p.peek() == '(' {
		return p.choice()
	}
	start := p.pos
	name, ok := unescape(p.scan(&keyEnd))
	if !ok {
		return nil, errorf(ErrSyntax, start, "", "bad escape in key")
	}
	if i := p.s.reservedIndex(name); i >= 0 {
		return nil, p.reserved(q, i, name, start)
	}
	p.pos = start

	if p.s.ignoreUnknown && p.s.fields[name] == nil {
		end := p.clauseEnd()
		if !strings.Contains(p.src[start:end], "|") {
			p.pos = end
			return nil, nil
		}
	}
	return p.choice()
}

func (p *parser) choice() (Node, error) {
	first, k, err := p.term(key{})
	if err != nil {
		return nil, err
	}
	if p.peek() != '|' {
		return first, nil
	}
	nodes := make([]Node, 1, 4)
	nodes[0] = first
	for p.eat('|') {
		var n Node
		if n, k, err = p.term(k); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return &Group{Or: true, Nodes: nodes}, nil
}

func (p *parser) term(prev key) (Node, key, error) {
	if p.peek() == '(' {
		n, err := p.group()
		return n, key{}, err
	}
	if prev.f != nil && p.bareValue() {
		n, err := p.values(prev, p.pos)
		return n, prev, err
	}
	return p.cond()
}

func (p *parser) group() (Node, error) {
	open := p.pos
	p.pos++
	p.depth++
	if p.depth > p.s.maxDepth {
		return nil, errorf(ErrLimit, open, "", "groups nest deeper than %d", p.s.maxDepth)
	}
	var nodes []Node
	for {
		n, err := p.choice()
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
		if !p.eat('&') {
			break
		}
	}
	if !p.eat(')') {
		return nil, errorf(ErrSyntax, open, "", "unclosed '('")
	}
	p.depth--
	return collapse(false, nodes), nil
}

func (p *parser) cond() (Node, key, error) {
	start := p.pos
	rawKey := p.scan(&keyEnd)
	if rawKey == "" {
		return nil, key{}, errorf(ErrSyntax, start, "", "expected a field name")
	}
	name, ok := unescape(rawKey)
	if !ok {
		return nil, key{}, errorf(ErrSyntax, start, "", "bad escape in key")
	}
	f := p.s.fields[name]
	if f == nil {
		if p.s.reservedIndex(name) >= 0 {
			return nil, key{}, errorf(ErrSyntax, start, name, "reserved key inside a filter expression")
		}
		return nil, key{}, errorf(ErrField, start, name, "")
	}

	k := key{f: f, op: f.defaultOp}
	if p.eat('[') {
		opStart := p.pos
		end := strings.IndexByte(p.src[p.pos:], ']')
		if end < 0 {
			return nil, key{}, errorf(ErrSyntax, opStart-1, name, "unclosed '['")
		}
		opName := p.src[p.pos : p.pos+end]
		p.pos += end + 1
		if k.op, ok = ParseOp(opName); !ok {
			return nil, key{}, errorf(ErrOperator, opStart, name, "unknown operator %q", opName)
		}
	}
	if !f.ops.Has(k.op) {
		return nil, key{}, errorf(ErrOperator, start, name, "%s", k.op)
	}

	valueStart := p.pos
	if p.eat('=') {
		valueStart = p.pos
	} else if k.op.takesValue() {
		return nil, key{}, errorf(ErrSyntax, p.pos, name, "expected '='")
	}
	n, err := p.values(k, valueStart)
	return n, k, err
}

func (p *parser) values(k key, start int) (Node, error) {
	raw := p.scanValue()
	f, op := k.f, k.op

	if !op.takesValue() {
		if raw != "" {
			return nil, errorf(ErrValue, start, f.name, "%s takes no value", op)
		}
		return p.newListCond(f, op, nil, start)
	}

	n := strings.Count(raw, ",") + 1
	if n > p.s.maxValues {
		return nil, errorf(ErrLimit, start, f.name, "more than %d values", p.s.maxValues)
	}
	if n == 1 {
		v, err := p.value(f, raw, start)
		if err != nil {
			return nil, err
		}
		return p.newCond(f, op, v, start)
	}

	switch op {
	case Eq:
		op = In
	case Ne:
		op = NotIn
	default:
	}
	if !f.ops.Has(op) {
		return nil, errorf(ErrOperator, start, f.name, "%s, implied by the list of values", op)
	}
	vals := make([]any, 0, n)
	pos := start
	for piece := range strings.SplitSeq(raw, ",") {
		v, err := p.value(f, piece, pos)
		if err != nil {
			return nil, err
		}
		vals = append(vals, v)
		pos += len(piece) + 1
	}
	if op.takesList() {
		return p.newListCond(f, op, vals, start)
	}

	nodes := make([]Node, len(vals))
	for i, v := range vals {
		c, err := p.newCond(f, op, v, start)
		if err != nil {
			return nil, err
		}
		nodes[i] = c
	}
	return &Group{Or: !op.Negated(), Nodes: nodes}, nil
}

func (p *parser) value(f *spec, raw string, pos int) (any, error) {
	s, ok := unescape(raw)
	if !ok {
		return nil, errorf(ErrValue, pos, f.name, "bad escape")
	}
	v, err := f.parse(s)
	if err != nil {
		e := errorf(ErrValue, pos, f.name, "%q: %s", s, causeText(err))
		e.Err = err
		return nil, e
	}
	return v, nil
}

func (p *parser) newCond(f *spec, op Op, v any, pos int) (*Cond, error) {
	if err := p.count(pos); err != nil {
		return nil, err
	}
	b := &struct {
		Cond
		slot [1]any
	}{}
	b.slot[0] = v
	b.Cond = Cond{Ref: f.ref(), Op: op, Values: b.slot[:], Exists: f.exists}
	return &b.Cond, nil
}

func (p *parser) newListCond(f *spec, op Op, vals []any, pos int) (*Cond, error) {
	if err := p.count(pos); err != nil {
		return nil, err
	}
	return &Cond{Ref: f.ref(), Op: op, Values: vals, Exists: f.exists}, nil
}

func (p *parser) count(pos int) error {
	p.conds++
	if p.conds > p.s.maxConds {
		return errorf(ErrLimit, pos, "", "more than %d conditions", p.s.maxConds)
	}
	return nil
}

func (p *parser) reserved(q *Query, i int, name string, start int) error {
	if p.seen[i] {
		return errorf(ErrSyntax, start, name, "given more than once")
	}
	p.seen[i] = true
	if !p.eat('=') {
		return errorf(ErrSyntax, p.pos, name, "expected '='")
	}
	valueStart := p.pos
	raw := p.scan(&pairEnd)
	if raw == "" {
		return nil
	}

	var err error
	switch i {
	case keySort:
		q.Sort, err = p.s.parseSort(raw, valueStart)
	case keyLimit:
		p.limitSet = true
		q.Limit, err = number(name, raw, valueStart, p.s.maxLimit)
		if err == nil && q.Limit == 0 && p.s.maxLimit > 0 {
			err = errorf(ErrValue, valueStart, name, "must be between 1 and %d", p.s.maxLimit)
		}
	case keyOffset:
		q.Offset, err = number(name, raw, valueStart, p.s.maxOffset)
	case keyFields:
		q.Select, err = p.s.parseSelect(raw, valueStart)
	case keyCursor:
		var ok bool
		if p.cursor, ok = unescape(raw); !ok {
			err = errorf(ErrSyntax, valueStart, name, "bad escape")
		}
		p.cursorAt = valueStart
	}
	return err
}

func number(name, raw string, pos, limit int) (int, error) {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, errorf(ErrValue, pos, name, "%q is not a non-negative integer", raw)
	}
	if limit > 0 && n > limit {
		return 0, errorf(ErrLimit, pos, name, "%d is above the max of %d", n, limit)
	}
	return n, nil
}

func (s *Schema) parseSort(raw string, pos int) ([]Sort, error) {
	out := make([]Sort, 0, strings.Count(raw, ",")+2)
	for piece := range strings.SplitSeq(raw, ",") {
		name, desc := piece, false
		if name != "" && (name[0] == '-' || name[0] == '+') {
			name, desc = name[1:], name[0] == '-'
		}
		f, err := s.listedField(name, pos, s.keys.Sort)
		if err != nil {
			return nil, err
		}
		if !f.sortable {
			return nil, errorf(ErrField, pos, f.name, "not sortable")
		}
		out = append(out, Sort{Ref: f.ref(), Desc: desc})
		pos += len(piece) + 1
	}
	return out, nil
}

func (s *Schema) parseSelect(raw string, pos int) ([]Ref, error) {
	out := make([]Ref, 0, strings.Count(raw, ",")+1)
	for piece := range strings.SplitSeq(raw, ",") {
		f, err := s.listedField(piece, pos, s.keys.Fields)
		if err != nil {
			return nil, err
		}
		if f.hidden || f.exists != nil {
			return nil, errorf(ErrField, pos, f.name, "in %s", s.keys.Fields)
		}
		out = append(out, f.ref())
		pos += len(piece) + 1
	}
	if len(s.alwaysSelect) == 0 {
		return out, nil
	}
	cols := make([]Ref, 0, len(s.alwaysSelect)+len(out))
	for _, r := range s.alwaysSelect {
		if !slices.ContainsFunc(out, func(o Ref) bool { return o.Column == r.Column }) {
			cols = append(cols, r)
		}
	}
	return append(cols, out...), nil
}

func (s *Schema) listedField(raw string, pos int, key string) (*spec, error) {
	name, ok := unescape(raw)
	if !ok {
		return nil, errorf(ErrSyntax, pos, "", "bad escape in %s", key)
	}
	f := s.fields[name]
	if f == nil {
		return nil, errorf(ErrField, pos, name, "in %s", key)
	}
	return f, nil
}

func (s *Schema) reservedIndex(name string) int {
	switch name {
	case s.keys.Sort:
		return keySort
	case s.keys.Limit:
		return keyLimit
	case s.keys.Offset:
		return keyOffset
	case s.keys.Fields:
		return keyFields
	}
	if name != "" && name == s.keys.Cursor {
		return keyCursor
	}
	return -1
}

func (p *parser) eof() bool { return p.pos >= len(p.src) }

func (p *parser) peek() byte {
	if p.eof() {
		return 0
	}
	return p.src[p.pos]
}

func (p *parser) eat(c byte) bool {
	if p.peek() == c {
		p.pos++
		return true
	}
	return false
}

type byteSet [256]bool

func newByteSet(chars string) (s byteSet) {
	for i := range len(chars) {
		s[chars[i]] = true
	}
	return s
}

var (
	keyEnd        = newByteSet("[=&|()")
	pairEnd       = newByteSet("&")
	valueEnd      = newByteSet("&|")
	groupValueEnd = newByteSet("&|)")
	termEnd       = newByteSet("&|()")
)

func (p *parser) scan(stop *byteSet) string {
	start := p.pos
	for p.pos < len(p.src) && !stop[p.src[p.pos]] {
		p.pos++
	}
	return p.src[start:p.pos]
}

func (p *parser) scanValue() string {
	if p.depth > 0 {
		return p.scan(&groupValueEnd)
	}
	return p.scan(&valueEnd)
}

func (p *parser) bareValue() bool {
	for i := p.pos; i < len(p.src); i++ {
		switch c := p.src[i]; {
		case c == '=' || c == '[':
			return false
		case termEnd[c]:
			return i > p.pos
		}
	}
	return p.pos < len(p.src)
}

func (p *parser) clauseEnd() int {
	depth := 0
	for i := p.pos; i < len(p.src); i++ {
		switch p.src[i] {
		case '(':
			depth++
		case ')':
			depth--
		case '&':
			if depth <= 0 {
				return i
			}
		}
	}
	return len(p.src)
}

func errorf(kind error, pos int, field, format string, args ...any) *Error {
	return &Error{Kind: kind, Pos: pos, Field: field, Msg: fmt.Sprintf(format, args...)}
}

func unescape(s string) (string, bool) {
	if !strings.ContainsAny(s, "%+") {
		return s, true
	}
	v, err := url.QueryUnescape(s)
	return v, err == nil
}

func causeText(err error) string {
	if ne, ok := errors.AsType[*strconv.NumError](err); ok {
		return ne.Err.Error()
	}
	return err.Error()
}
