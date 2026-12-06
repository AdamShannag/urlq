package urlq

import (
	"errors"
	"strconv"
	"strings"
)

// Error kinds. Every error from [Schema.Parse] is an *Error that unwraps to
// one of these, so callers can map them with errors.Is.
var (
	ErrSyntax   = errors.New("syntax error")
	ErrField    = errors.New("unknown field")
	ErrOperator = errors.New("operator not allowed")
	ErrValue    = errors.New("invalid value")
	ErrLimit    = errors.New("limit exceeded")
)

// Error describes why a query string was rejected. The message is safe to
// return to the client.
type Error struct {
	Kind  error  // one of the Err* values above
	Pos   int    // byte offset in the raw query
	Field string // empty when the problem isn't tied to a field
	Msg   string
	Err   error // underlying cause, such as a strconv error
}

func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString("urlq: ")
	if e.Field != "" {
		b.WriteString(e.Field)
		b.WriteString(": ")
	}
	b.WriteString(e.Kind.Error())
	if e.Msg != "" {
		b.WriteString(": ")
		b.WriteString(e.Msg)
	}
	b.WriteString(" at offset ")
	b.WriteString(strconv.Itoa(e.Pos))
	return b.String()
}

// Unwrap exposes both the kind and the cause.
func (e *Error) Unwrap() []error {
	if e.Err == nil {
		return []error{e.Kind}
	}
	return []error{e.Kind, e.Err}
}
