package text

import (
	"fmt"
	"strings"
)

// ShellQuote returns a POSIX double-quoted shell argument whose expansion
// yields value exactly. $, backticks, quotes and backslashes are
// backslash-escaped; non-newline control bytes are emitted through
// $(printf '\ooo') segments so the report text contains no raw control bytes
// and the command still round-trips through /bin/sh. Newlines stay literal
// inside double quotes (POSIX shells preserve them). A NUL byte cannot be
// passed through execve argv at all, so it is rendered as the visible \0
// escape instead of a raw NUL byte.
func ShellQuote(value string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c == '\\' || c == '"' || c == '$' || c == '`':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == 0:
			b.WriteString(`\0`)
		case c == '\n':
			b.WriteByte('\n')
		case c < 0x20 || c == 0x7f:
			fmt.Fprintf(&b, "$(printf '\\%03o')", c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
