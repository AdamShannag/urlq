package urlq

import "strings"

// LikeEscape is the escape character of every LIKE pattern urlq produces.
// Adapters render matches as LIKE ? ESCAPE '!', which reads the same in
// PostgreSQL, MySQL and SQLite, unlike a backslash.
const LikeEscape = '!'

var likeEscaper = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")

// Pattern returns the LIKE pattern to bind for a matching operator.
//
// Contains, IContains, Prefix and Suffix escape the value, so a user searching
// for "50%" gets exactly that. Like, NotLike, ILike and NotILike pass the
// value through untouched: the caller wrote the wildcards and can escape them
// with [LikeEscape].
func Pattern(op Op, value string) string {
	switch op {
	case Contains, IContains:
		return "%" + likeEscaper.Replace(value) + "%"
	case Prefix:
		return likeEscaper.Replace(value) + "%"
	case Suffix:
		return "%" + likeEscaper.Replace(value)
	default:
		return value
	}
}
