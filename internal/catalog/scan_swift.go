package catalog

import (
	"fmt"
	"regexp"
	"strings"

	scantext "github.com/FachengG/ai18n/internal/scan/text"
)

// maskSwiftComments replaces // and (nested) /* */ comments with spaces while
// preserving byte offsets and newlines. String literals (including multi-line
// and raw #"..."# forms) are skipped so comment markers inside them are kept.
func maskSwiftComments(text string) string {
	out := []byte(text)
	n := len(text)
	blank := func(from, to int) {
		for i := from; i < to && i < n; i++ {
			if out[i] != '\n' && out[i] != '\r' {
				out[i] = ' '
			}
		}
	}
	for i := 0; i < n; {
		c := text[i]
		if c == '/' && i+1 < n && text[i+1] == '/' {
			start := i
			i += 2
			for i < n && text[i] != '\n' && text[i] != '\r' {
				i++
			}
			blank(start, i)
			continue
		}
		if c == '/' && i+1 < n && text[i+1] == '*' {
			start := i
			i += 2
			depth := 1
			for i < n && depth > 0 {
				if i+1 < n && text[i] == '/' && text[i+1] == '*' {
					depth++
					i += 2
					continue
				}
				if i+1 < n && text[i] == '*' && text[i+1] == '/' {
					depth--
					i += 2
					continue
				}
				i++
			}
			blank(start, i)
			continue
		}
		if c == '"' || c == '#' {
			next := skipSwiftStringLiteral(text, i)
			if next <= i {
				next = i + 1
			}
			i = next
			continue
		}
		i++
	}
	return string(out)
}

// skipSwiftStringLiteral returns the byte offset just past the Swift string
// literal starting at i (which must point at the opening quote or at the
// leading '#' of a raw string). It handles escapes, interpolation expressions
// (\( ... )), raw strings and triple-quoted strings so brace/paren matching is
// not confused by delimiters inside strings.
func skipSwiftStringLiteral(text string, i int) int {
	n := len(text)
	if i < 0 || i >= n {
		return n
	}
	hashes := 0
	for i+hashes < n && text[i+hashes] == '#' {
		hashes++
	}
	j := i + hashes
	if j >= n || text[j] != '"' {
		return i + 1
	}
	raw := hashes > 0
	triple := j+2 < n && text[j+1] == '"' && text[j+2] == '"'
	k := j + 1
	if triple {
		k = j + 3
	}
	for k < n {
		if !raw && text[k] == '\\' {
			if k+1 < n && text[k+1] == '(' {
				next := skipSwiftInterpolation(text, k+2)
				if next <= k {
					next = k + 2
				}
				k = next
				continue
			}
			k += 2
			continue
		}
		if text[k] == '"' {
			if triple {
				if k+2 < n && text[k+1] == '"' && text[k+2] == '"' && swiftHashesAt(text, k+3, hashes) {
					return k + 3 + hashes
				}
				k++
				continue
			}
			if swiftHashesAt(text, k+1, hashes) {
				return k + 1 + hashes
			}
		}
		if !triple && (text[k] == '\n' || text[k] == '\r') {
			return k
		}
		k++
	}
	return n
}

func swiftHashesAt(text string, pos, hashes int) bool {
	if pos+hashes > len(text) {
		return false
	}
	for h := 0; h < hashes; h++ {
		if text[pos+h] != '#' {
			return false
		}
	}
	return true
}

// skipSwiftInterpolation skips the contents of a Swift string interpolation
// starting just after "\( (i points at the first expression byte) up to and
// including the matching ')'.
func skipSwiftInterpolation(text string, i int) int {
	depth := 1
	n := len(text)
	for i < n && depth > 0 {
		c := text[i]
		if c == '"' || (c == '#' && i+1 < n && (text[i+1] == '"' || text[i+1] == '#')) {
			next := skipSwiftStringLiteral(text, i)
			if next <= i {
				next = i + 1
			}
			i = next
			continue
		}
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		}
		i++
	}
	return i
}

// maskSwiftStringLiterals blanks Swift string literals (single-line, raw and
// triple-quoted) with spaces while preserving byte offsets and newlines. It is
// used only to locate declarations/properties/functions so text inside strings
// is not mistaken for code. Multiline string literals are intentionally not
// scanned as user-facing copy (they are usually embedded HTML/templates).
func maskSwiftStringLiterals(text string) string {
	out := []byte(text)
	n := len(text)
	for i := 0; i < n; {
		c := text[i]
		if c == '"' || (c == '#' && i+1 < n && (text[i+1] == '"' || text[i+1] == '#')) {
			end := skipSwiftStringLiteral(text, i)
			if end <= i {
				end = i + 1
			}
			for j := i; j < end && j < n; j++ {
				if out[j] != '\n' && out[j] != '\r' {
					out[j] = ' '
				}
			}
			i = end
			continue
		}
		i++
	}
	return string(out)
}

// matchingSwiftBrace returns the byte offset of the '}' matching the '{' at
// open. Comments must already be masked; string literals (including escapes
// and interpolations) are skipped so braces inside them do not affect depth.
func matchingSwiftBrace(masked string, open int) int {
	if open < 0 || open >= len(masked) || masked[open] != '{' {
		return -1
	}
	depth := 0
	for i := open; i < len(masked); {
		c := masked[i]
		if c == '"' || (c == '#' && i+1 < len(masked) && (masked[i+1] == '"' || masked[i+1] == '#')) {
			next := skipSwiftStringLiteral(masked, i)
			if next <= i {
				next = i + 1
			}
			i = next
			continue
		}
		switch c {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return -1
}

// matchingSwiftParen returns the byte offset of the ')' matching the '(' at
// open, skipping string literals and escapes.
func matchingSwiftParen(masked string, open int) int {
	if open < 0 || open >= len(masked) || masked[open] != '(' {
		return -1
	}
	depth := 0
	for i := open; i < len(masked); {
		c := masked[i]
		if c == '"' || (c == '#' && i+1 < len(masked) && (masked[i+1] == '"' || masked[i+1] == '#')) {
			next := skipSwiftStringLiteral(masked, i)
			if next <= i {
				next = i + 1
			}
			i = next
			continue
		}
		switch c {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return -1
}

type swiftStringLiteral struct {
	value string
	start int
	end   int
}

func isSwiftIdentByte(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// collectSwiftReturnLiterals scans masked from start to end and returns the
// single-line string literals that appear in a return statement, including
// literals in ternary expressions such as `return cond ? "a" : other`.
// Strings are skipped while looking for the `return` keyword, and
// triple-quoted/raw literals are ignored because multiline strings are
// intentionally not scanned.
func collectSwiftReturnLiterals(masked string, start, end int) []swiftStringLiteral {
	if start < 0 {
		start = 0
	}
	if end > len(masked) {
		end = len(masked)
	}
	var out []swiftStringLiteral
	for i := start; i < end; {
		c := masked[i]
		if c == '"' || (c == '#' && i+1 < end && (masked[i+1] == '"' || masked[i+1] == '#')) {
			next := skipSwiftStringLiteral(masked, i)
			if next <= i {
				next = i + 1
			}
			i = next
			continue
		}
		if strings.HasPrefix(masked[i:end], "return") &&
			(i == start || !isSwiftIdentByte(masked[i-1])) &&
			(i+6 >= end || !isSwiftIdentByte(masked[i+6])) {
			j := i + 6
			for j < end && masked[j] != '\n' && masked[j] != '\r' && masked[j] != ';' {
				cj := masked[j]
				if cj == '"' {
					if j+2 < end && masked[j+1] == '"' && masked[j+2] == '"' {
						next := skipSwiftStringLiteral(masked, j)
						if next <= j {
							next = j + 1
						}
						j = next
						continue
					}
					litStart := j + 1
					next := skipSwiftStringLiteral(masked, j)
					closing := next - 1
					if closing > j && closing < end && masked[closing] == '"' && litStart <= closing {
						out = append(out, swiftStringLiteral{value: masked[litStart:closing], start: litStart, end: closing})
					}
					if next <= j {
						next = j + 1
					}
					j = next
					continue
				}
				if cj == '#' {
					k := j
					for k < end && masked[k] == '#' {
						k++
					}
					if k < end && masked[k] == '"' {
						next := skipSwiftStringLiteral(masked, j)
						if next <= j {
							next = j + 1
						}
						j = next
						continue
					}
				}
				j++
			}
			i = j
			continue
		}
		i++
	}
	return out
}

// swiftHasInterpolation reports whether a matched Swift literal contains a
// real string interpolation (an odd number of backslashes followed by "(").
// Escaped backslashes before "(" (for example "\\(") are literal text and do
// not trigger interpolation handling.
func swiftHasInterpolation(value string) bool {
	for i := 0; i < len(value); {
		if value[i] == '\\' {
			j := i
			for j < len(value) && value[j] == '\\' {
				j++
			}
			if j < len(value) && value[j] == '(' && (j-i)%2 == 1 {
				return true
			}
			i = j
			continue
		}
		i++
	}
	return false
}

// addSwiftWarning emits a warning for a matched Swift string. Literals that
// contain string interpolation (\(...)) are routed to the dedicated
// swift_interpolated_string kind with manual migration guidance instead of an
// `ain add` suggestion, because a source-level interpolated literal cannot be
// passed to `ain add` as a reusable catalog message.
func addSwiftWarning(rel string, line, start, end int, kind, value, message, suggestion string, add func(ScanFinding)) {
	if swiftHasInterpolation(value) {
		add(ScanFinding{
			Severity:   "warning",
			File:       rel,
			Line:       line,
			StartByte:  start,
			EndByte:    end,
			Kind:       "swift_interpolated_string",
			Text:       value,
			Message:    `Swift string interpolation "\(expr)" cannot be passed to ain add; convert it to a catalog source "…{name}" and call I18n.t(Messages.…, ["name": expr])`,
			Suggestion: `replace "…\(expr)" with a catalog message using a {name} placeholder, then render it with I18n.t(Messages.…, ["name": expr])`,
		})
		return
	}
	add(ScanFinding{
		Severity:   "warning",
		File:       rel,
		Line:       line,
		StartByte:  start,
		EndByte:    end,
		Kind:       kind,
		Text:       value,
		Message:    message,
		Suggestion: suggestion,
	})
}

// swiftErrorHelperName reports whether a String-returning Swift function name
// is conservatively likely to return user-facing error copy. Emit
// swift_localized_error_text for these helpers in addition to
// LocalizedError.errorDescription. The heuristic intentionally only matches
// names starting with "describe" (for example describeLAError) or containing
// "errormessage", "failuremessage" or "cleanmessage" (case-insensitive, for
// example errorMessage, failureMessage, cleanMessage, secErrorMessage). Other
// String-returning helpers are not scanned, so ordinary functions returning
// internal identifiers or cache keys are not flagged.
func swiftErrorHelperName(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "describe") {
		return true
	}
	return strings.Contains(lower, "errormessage") ||
		strings.Contains(lower, "failuremessage") ||
		strings.Contains(lower, "cleanmessage")
}

// swiftSkippedHelperName matches helper names that are clearly not localized
// copy helpers (logging, assertions, query/collection utilities). The scanner
// only infers that a same-file String-returning helper takes user-facing copy
// from its signature, so names like log/query/append are kept out to avoid
// flagging diagnostic strings passed to utility functions.
func swiftSkippedHelperName(name string) bool {
	switch strings.ToLower(name) {
	case "log", "debug", "print", "trace", "nslog", "dump", "debugprint",
		"assert", "precondition", "fatalerror", "write", "append", "query", "exec":
		return true
	}
	return false
}

// swiftGenericHelperSkipped additionally excludes generic fixture/utility
// helper names from the broad "all String-returning helpers" return-literal
// scan. Error-named helpers are still handled before this filter.
func swiftGenericHelperSkipped(name string) bool {
	if swiftSkippedHelperName(name) {
		return true
	}
	lower := strings.ToLower(name)
	switch lower {
	case "ordinary", "plain", "dummy", "sample":
		return true
	}
	if strings.Contains(lower, "language") || strings.Contains(lower, "locale") || strings.Contains(lower, "authorization") {
		return true
	}
	for _, suffix := range []string{
		"code", "key", "id", "identifier", "token", "status", "state", "path", "url", "uri",
		"ext", "extension", "mime", "format", "date", "time", "timestamp", "slug", "hash",
		"signature", "header", "query", "scheme", "host", "port", "version",
	} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

// looksLikeSwiftTokenLiteral reports whether a helper-returned literal is a
// short lowercase technical token (for example "en", "zh", "authorized")
// rather than user-facing copy. Tokens contain no whitespace and only
// lowercase ASCII letters, digits, '_' or '-'; capitalized words such as
// "MyApp" are not treated as tokens so brand/tagline helpers remain covered.
func looksLikeSwiftTokenLiteral(value string) bool {
	if value == "" || len(value) > 24 {
		return false
	}
	for i, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '_' || r == '-':
			if i == 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// looksLikeInternalIdentifierToken reports whether value looks like an
// internal identifier such as a kebab-case cache key (cache-key-not-copy) or a
// dotted/slashed path rather than user-facing copy.
func looksLikeInternalIdentifierToken(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n") {
		return false
	}
	if strings.Count(trimmed, "-") >= 2 {
		return true
	}
	return strings.ContainsAny(trimmed, "._/\\")
}

func emitSwiftErrorLiteral(rel, masked string, lit swiftStringLiteral, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	line := lineAt(masked, lit.start)
	if ignoredLine(line) {
		report.noteIgnoredLine()
		return
	}
	value := lit.value
	interpolated := swiftHasInterpolation(value)
	if !looksLikeUserText(value) || (!interpolated && looksLikeCode(value)) {
		return
	}
	if interpolated {
		add(ScanFinding{
			Severity:   "warning",
			File:       rel,
			Line:       line,
			StartByte:  lit.start,
			EndByte:    lit.end,
			Kind:       "swift_localized_error_text",
			Text:       value,
			Message:    `potential hardcoded localized error text with Swift string interpolation (\(expr)); cannot be passed to ain add — convert it to a catalog source "…{name}" and call I18n.t(..., ["name": expr])`,
			Suggestion: `replace "…\(expr)" with a catalog message using a {name} placeholder, then render it with I18n.t(..., ["name": expr])`,
		})
		return
	}
	addSwiftWarning(rel, line, lit.start, lit.end, "swift_localized_error_text", value,
		"potential hardcoded localized error text", "ain add "+scantext.ShellQuote(value), add)
}

// swiftStringCapture returns the captured Swift string literal and its byte
// offsets, expanding to the real closing quote with skipSwiftStringLiteral so
// nested quotes inside interpolation expressions (e.g. "\(format("x"))") do
// not truncate the reported text.
func swiftStringCapture(text string, loc []int) (string, int, int) {
	value, start, end := firstCapture(text, loc)
	if start > 0 && start <= len(text) && text[start-1] == '"' {
		quote := start - 1
		next := skipSwiftStringLiteral(text, quote)
		closeQuote := next - 1
		if closeQuote > quote && closeQuote < len(text) && text[closeQuote] == '"' && closeQuote >= start {
			return text[start:closeQuote], start, closeQuote
		}
	}
	return value, start, end
}

// collectSwiftQuotedInRange finds plain Swift string literals within
// text[start:end], using skipSwiftStringLiteral so nested quotes inside
// interpolations stay part of the outer literal.
func collectSwiftQuotedInRange(text string, start, end int) []swiftStringLiteral {
	if start < 0 {
		start = 0
	}
	if end > len(text) {
		end = len(text)
	}
	out := make([]swiftStringLiteral, 0)
	for i := start; i < end; {
		c := text[i]
		if c == '#' && i+1 < end && (text[i+1] == '"' || text[i+1] == '#') {
			next := skipSwiftStringLiteral(text, i)
			if next <= i {
				i++
			} else {
				i = next
			}
			continue
		}
		if c != '"' {
			i++
			continue
		}
		// Multiline """...""" literals are intentionally not scanned.
		if i+2 < end && text[i+1] == '"' && text[i+2] == '"' {
			next := skipSwiftStringLiteral(text, i)
			if next <= i {
				i++
			} else {
				i = next
			}
			continue
		}
		next := skipSwiftStringLiteral(text, i)
		if next <= i {
			i++
			continue
		}
		closeQuote := next - 1
		if closeQuote > i && closeQuote < end && text[closeQuote] == '"' {
			out = append(out, swiftStringLiteral{value: text[i+1 : closeQuote], start: i + 1, end: closeQuote})
			i = next
			continue
		}
		i++
	}
	return out
}

// collectSwiftTopLevelQuotedInRange collects string literals at the top
// nesting level of text[start:end], skipping literals nested inside
// (), [] or {} (for example dictionary keys/values in I18n.t(...) calls or
// nested helper calls). Localized helper arguments use this so dictionary
// keys such as ["brand": value] are not mistaken for hardcoded copy.
func collectSwiftTopLevelQuotedInRange(text string, start, end int) []swiftStringLiteral {
	if start < 0 {
		start = 0
	}
	if end > len(text) {
		end = len(text)
	}
	out := make([]swiftStringLiteral, 0)
	paren, bracket, brace := 0, 0, 0
	for i := start; i < end; {
		c := text[i]
		if c == '#' && i+1 < end && (text[i+1] == '"' || text[i+1] == '#') {
			next := skipSwiftStringLiteral(text, i)
			if next <= i {
				i++
			} else {
				i = next
			}
			continue
		}
		if c == '"' {
			if i+2 < end && text[i+1] == '"' && text[i+2] == '"' {
				next := skipSwiftStringLiteral(text, i)
				if next <= i {
					i++
				} else {
					i = next
				}
				continue
			}
			next := skipSwiftStringLiteral(text, i)
			if next <= i {
				i++
				continue
			}
			closeQuote := next - 1
			if closeQuote > i && closeQuote < end && text[closeQuote] == '"' {
				if paren == 0 && bracket == 0 && brace == 0 {
					out = append(out, swiftStringLiteral{value: text[i+1 : closeQuote], start: i + 1, end: closeQuote})
				}
				i = next
				continue
			}
			i++
			continue
		}
		switch c {
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		case '[':
			bracket++
		case ']':
			if bracket > 0 {
				bracket--
			}
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			}
		}
		i++
	}
	return out
}

func swiftIsWhitespaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// swiftAssignmentTernaryRHS inspects a Swift property assignment RHS starting
// at start (the first non-space byte after "=") and reports whether it is a
// ternary expression, returning the end offset of that expression. It skips
// string literals and tracks (), [], {} depth plus whitespace-delimited ?:
// pairs so multi-line branches like "en\n ? \"a\"\n : \"b\"" are handled.
type swiftDelimiterDepth struct {
	paren, bracket, brace int
}

func swiftAssignmentTernaryRHS(masked string, start int) (int, bool) {
	n := len(masked)
	for start < n && (masked[start] == ' ' || masked[start] == '\t') {
		start++
	}
	if start < n && (masked[start] == '\n' || masked[start] == '\r') {
		j := start
		for j < n && swiftIsWhitespaceByte(masked[j]) {
			j++
		}
		if j >= n || masked[j] == '"' {
			return start, false
		}
		start = j
	}
	if start >= n || masked[start] == '"' {
		return start, false
	}
	paren, bracket, brace := 0, 0, 0
	ternaryDepths := make([]swiftDelimiterDepth, 0, 2)
	sawTernary := false
	depth := func() swiftDelimiterDepth {
		return swiftDelimiterDepth{paren: paren, bracket: bracket, brace: brace}
	}
	for i := start; i < n; {
		c := masked[i]
		if c == '"' || (c == '#' && i+1 < n && (masked[i+1] == '"' || masked[i+1] == '#')) {
			next := skipSwiftStringLiteral(masked, i)
			if next <= i {
				next = i + 1
			}
			i = next
			continue
		}
		if c == '\n' || c == '\r' {
			if len(ternaryDepths) == 0 && paren == 0 && bracket == 0 && brace == 0 {
				j := i + 1
				for j < n && swiftIsWhitespaceByte(masked[j]) {
					j++
				}
				if j >= n || masked[j] != '?' {
					return i, sawTernary
				}
			}
			i++
			continue
		}
		if c == ';' && len(ternaryDepths) == 0 && paren == 0 && bracket == 0 && brace == 0 {
			return i, sawTernary
		}
		if c == '?' && i > 0 && i+1 < n && masked[i+1] != '.' && masked[i+1] != '[' && masked[i+1] != '?' {
			prevIsSpace := swiftIsWhitespaceByte(masked[i-1])
			prevIsCloser := masked[i-1] == ')' || masked[i-1] == ']' || masked[i-1] == '"'
			if prevIsSpace || prevIsCloser {
				prev := precedingSwiftWord(masked, i)
				if prev != "try" && prev != "as" && prev != "is" {
					ternaryDepths = append(ternaryDepths, depth())
					sawTernary = true
					i++
					continue
				}
			}
		}
		if c == ':' && len(ternaryDepths) > 0 {
			top := ternaryDepths[len(ternaryDepths)-1]
			if top == depth() {
				ternaryDepths = ternaryDepths[:len(ternaryDepths)-1]
				i++
				continue
			}
		}
		switch c {
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		case '[':
			bracket++
		case ']':
			if bracket > 0 {
				bracket--
			}
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			}
		}
		i++
	}
	return n, sawTernary
}

// precedingSwiftWord returns the word immediately before offset pos in code
// (ignoring whitespace), used to distinguish a helper declaration ("func
// wizardText(...)") from a call.
func precedingSwiftWord(code string, pos int) string {
	end := pos
	for end > 0 && swiftIsWhitespaceByte(code[end-1]) {
		end--
	}
	start := end
	for start > 0 && isSwiftIdentByte(code[start-1]) {
		start--
	}
	return code[start:end]
}

// swiftLocMatchInsideString reports whether a regex match starting at start
// lies inside a Swift string literal (code has string literals blanked with
// spaces while preserving byte offsets), avoiding matches inside multiline
// """...""" or raw #"..."# strings.
func swiftLocMatchInsideString(code string, start int) bool {
	if start < 0 || start >= len(code) {
		return true
	}
	return code[start] == ' '
}

func scanSwiftFile(rel, text string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport, scanMultiline bool) {
	masked := maskSwiftComments(text)
	// Multiline Swift string literals ("""...""") and raw ##"..."## strings are
	// skipped by default: they are typically embedded HTML/templates rather
	// than short user-facing copy. When scanMultiline is true (opt-in
	// scan_swift_multiline), collectSwiftMultilineRawLiterals scans them and
	// reports user-facing content as swift_multiline_string. Single-line string
	// literals are matched below; code is a string-blanked view used only to
	// locate declarations and properties.
	code := maskSwiftStringLiterals(masked)
	// NSError userInfo localized keys: NSLocalizedDescriptionKey: "..." (and
	// failure/recovery key variants). Matches inside masked strings are skipped.
	for _, loc := range scanSwiftNSErrorLocalizedKey.FindAllStringSubmatchIndex(masked, -1) {
		if swiftLocMatchInsideString(code, loc[0]) {
			continue
		}
		value, start, end := swiftStringCapture(masked, loc)
		emitSwiftErrorLiteral(rel, masked, swiftStringLiteral{value: value, start: start, end: end}, ignoredLine, add, report)
	}
	// LocalizedError associated-value payloads: `throw VaultError.commandFailed("...")`.
	// Type names include direct LocalizedError conformances and extensions
	// (`enum X: Error` + `extension X: LocalizedError` in the same file).
	errorTypes := map[string]bool{}
	for _, decl := range scanSwiftLocalizedErrorNamed.FindAllStringSubmatchIndex(code, -1) {
		if len(decl) >= 4 {
			errorTypes[code[decl[2]:decl[3]]] = true
		}
	}
	errorCases := map[string]map[string]bool{}
	for typeName := range errorTypes {
		declRe := regexp.MustCompile(`\b(?:enum|struct|class)\s+` + regexp.QuoteMeta(typeName) + `\b[^{]*\{`)
		for _, dm := range declRe.FindAllStringIndex(code, -1) {
			openType := dm[1] - 1
			closeType := matchingSwiftBrace(masked, openType)
			if closeType < 0 {
				continue
			}
			body := code[openType+1 : closeType]
			for _, cm := range scanSwiftCaseWithPayload.FindAllStringSubmatch(body, -1) {
				if len(cm) < 2 {
					continue
				}
				if errorCases[typeName] == nil {
					errorCases[typeName] = map[string]bool{}
				}
				errorCases[typeName][cm[1]] = true
			}
		}
	}
	for typeName, cases := range errorCases {
		for caseName := range cases {
			callRe := regexp.MustCompile(`\b` + regexp.QuoteMeta(typeName) + `\.` + regexp.QuoteMeta(caseName) + `\s*\(`)
			for _, loc := range callRe.FindAllStringIndex(code, -1) {
				openParen := loc[1] - 1
				closeParen := matchingSwiftParen(masked, openParen)
				if closeParen < 0 {
					continue
				}
				for _, lit := range collectSwiftQuotedInRange(masked, openParen+1, closeParen) {
					emitSwiftErrorLiteral(rel, masked, lit, ignoredLine, add, report)
				}
			}
		}
	}
	patterns := []struct {
		re   *regexp.Regexp
		kind string
	}{
		{scanSwiftUICall, "swift_ui_string"},
		{scanSwiftUIModifier, "swift_ui_string"},
		{scanSwiftLabelArg, "swift_ui_string"},
		{scanSwiftPropertyAssign, "swift_ui_property"},
	}
	for _, pat := range patterns {
		for _, loc := range pat.re.FindAllStringSubmatchIndex(masked, -1) {
			if swiftLocMatchInsideString(code, loc[0]) {
				continue
			}
			line := lineAt(masked, loc[0])
			if ignoredLine(line) {
				report.noteIgnoredLine()
				continue
			}
			value, start, end := swiftStringCapture(masked, loc)
			interpolated := swiftHasInterpolation(value)
			if !looksLikeUserText(value) || (!interpolated && looksLikeCode(value)) {
				continue
			}
			addSwiftWarning(rel, line, start, end, pat.kind, value,
				"potential hardcoded user-facing text", "ain add "+scantext.ShellQuote(value), add)
		}
	}
	for _, loc := range scanSwiftI18nCall.FindAllStringSubmatchIndex(masked, -1) {
		if swiftLocMatchInsideString(code, loc[0]) {
			continue
		}
		line := lineAt(masked, loc[0])
		if ignoredLine(line) {
			report.noteIgnoredLine()
			continue
		}
		value, start, end := swiftStringCapture(masked, loc)
		interpolated := swiftHasInterpolation(value)
		if (!interpolated && swiftSemanticKeyPattern.MatchString(value)) || !looksLikeUserText(value) || (!interpolated && looksLikeCode(value)) {
			continue
		}
		addSwiftWarning(rel, line, start, end, "swift_i18n_literal", value,
			"literal user-facing text passed to I18n runtime; prefer a generated message constant",
			"use a generated Messages.<PRIMARY>_... constant (ain add "+scantext.ShellQuote(value)+")", add)
	}
	for _, loc := range scanSwiftTitlesArray.FindAllStringSubmatchIndex(masked, -1) {
		if len(loc) < 4 || loc[2] < 0 || swiftLocMatchInsideString(code, loc[0]) {
			continue
		}
		for _, q := range collectSwiftQuotedInRange(masked, loc[2], loc[3]) {
			start, end := q.start, q.end
			line := lineAt(masked, start)
			if ignoredLine(line) {
				report.noteIgnoredLine()
				continue
			}
			value := q.value
			interpolated := swiftHasInterpolation(value)
			if !looksLikeUserText(value) || (!interpolated && looksLikeCode(value)) {
				continue
			}
			addSwiftWarning(rel, line, start, end, "swift_ui_string", value,
				"potential hardcoded user-facing text", "ain add "+scantext.ShellQuote(value), add)
		}
	}
	// Ternary UI property assignments such as
	// `label.stringValue = en ? "Data" : "数据"` (including multi-line
	// `= en\n ? ...\n : ...` forms). Direct `prop = "..."` assignments are
	// already handled above; those starting with a quote are skipped here.
	for _, loc := range scanSwiftPropertyAssignAny.FindAllStringIndex(code, -1) {
		rhsStart := loc[1]
		rhsEnd, isTernary := swiftAssignmentTernaryRHS(masked, rhsStart)
		if !isTernary || rhsEnd <= rhsStart {
			continue
		}
		for _, lit := range collectSwiftQuotedInRange(masked, rhsStart, rhsEnd) {
			line := lineAt(masked, lit.start)
			if ignoredLine(line) {
				report.noteIgnoredLine()
				continue
			}
			interpolated := swiftHasInterpolation(lit.value)
			if !looksLikeUserText(lit.value) || (!interpolated && looksLikeCode(lit.value)) {
				continue
			}
			addSwiftWarning(rel, line, lit.start, lit.end, "swift_ui_property", lit.value,
				"potential hardcoded user-facing text", "ain add "+scantext.ShellQuote(lit.value), add)
		}
	}
	// Same-file localized helper calls: String-returning functions with at
	// least one String parameter (for example showSetupStatus("...", color:)
	// or wizardText(_ zh: String, _ en: String) -> String). Their string-literal
	// arguments are user-facing copy. Clearly non-localized helper names (log,
	// debug, print, trace, NSLog, dump, debugPrint, assert, precondition,
	// fatalError, write, append, query, exec) are skipped so logging/query
	// utilities are not noisy. A one-parameter helper whose sole parameter is
	// String and whose body contains no string literal (a pass-through such as
	// helperSingle(_ text: String) -> String { return text }) is also skipped,
	// since it does not itself carry localized copy.
	helperNames := map[string]bool{}
	for _, decl := range scanSwiftLocalizedHelperDecl.FindAllStringSubmatchIndex(code, -1) {
		if len(decl) < 6 {
			continue
		}
		name := code[decl[2]:decl[3]]
		if swiftSkippedHelperName(name) {
			continue
		}
		params := code[decl[4]:decl[5]]
		if strings.Count(params, "String") < 1 {
			continue
		}
		if strings.Count(params, "String") == 1 && swiftParamCount(params) == 1 && !swiftDeclBodyHasStringLiteral(masked, decl[1]-1) {
			continue
		}
		helperNames[name] = true
	}
	for name := range helperNames {
		callRe := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\s*\(`)
		for _, loc := range callRe.FindAllStringIndex(code, -1) {
			if precedingSwiftWord(code, loc[0]) == "func" {
				continue
			}
			openParen := loc[1] - 1
			closeParen := matchingSwiftParen(masked, openParen)
			if closeParen < 0 {
				continue
			}
			for _, lit := range collectSwiftTopLevelQuotedInRange(masked, openParen+1, closeParen) {
				line := lineAt(masked, lit.start)
				if ignoredLine(line) {
					report.noteIgnoredLine()
					continue
				}
				interpolated := swiftHasInterpolation(lit.value)
				if !looksLikeUserText(lit.value) || (!interpolated && looksLikeCode(lit.value)) {
					continue
				}
				if !interpolated && looksLikeSwiftTokenLiteral(lit.value) {
					continue
				}
				addSwiftWarning(rel, line, lit.start, lit.end, "swift_ui_string", lit.value,
					fmt.Sprintf("potential hardcoded user-facing text passed to localized helper %s", name),
					"ain add "+scantext.ShellQuote(lit.value), add)
			}
		}
	}
	// LocalizedError conformances: collect string literals returned from
	// `var errorDescription: String? { ... }` inside enum/struct/class/extension
	// declarations whose inheritance clause contains LocalizedError.
	for _, typeLoc := range scanSwiftLocalizedErrorType.FindAllStringIndex(code, -1) {
		openType := typeLoc[1] - 1
		closeType := matchingSwiftBrace(masked, openType)
		if closeType < 0 {
			continue
		}
		bodyStart := openType + 1
		bodyCode := code[bodyStart:closeType]
		for _, propLoc := range scanSwiftErrorDescription.FindAllStringIndex(bodyCode, -1) {
			propOpen := bodyStart + propLoc[1] - 1
			propClose := matchingSwiftBrace(masked, propOpen)
			if propClose < 0 {
				continue
			}
			for _, lit := range collectSwiftReturnLiterals(masked, propOpen+1, propClose) {
				emitSwiftErrorLiteral(rel, masked, lit, ignoredLine, add, report)
			}
		}
	}
	// String/String?-returning same-file helpers: error-named helpers (see
	// swiftErrorHelperName) emit swift_localized_error_text; all other helpers
	// emit swift_ui_string for user-facing returned literals, filtering
	// code-like/internal identifier/date-time-format tokens. This covers
	// generic helpers such as tailOfLog or brand/tagline helpers, not only
	// describe*/errorMessage*/failureMessage*/cleanMessage* names.
	seenHelperReturns := map[string]bool{}
	for _, fnLoc := range scanSwiftFuncDecl.FindAllStringSubmatchIndex(code, -1) {
		if len(fnLoc) < 4 {
			continue
		}
		name := code[fnLoc[2]:fnLoc[3]]
		errorHelper := swiftErrorHelperName(name)
		if !errorHelper && swiftGenericHelperSkipped(name) {
			continue
		}
		openParen := fnLoc[1] - 1
		closeParen := matchingSwiftParen(masked, openParen)
		if closeParen < 0 {
			continue
		}
		tail := code[closeParen+1:]
		rt := scanSwiftStringReturnType.FindStringIndex(tail)
		if rt == nil {
			continue
		}
		openBrace := closeParen + 1 + rt[1] - 1
		closeBrace := matchingSwiftBrace(masked, openBrace)
		if closeBrace < 0 {
			continue
		}
		for _, lit := range collectSwiftReturnLiterals(masked, openBrace+1, closeBrace) {
			if errorHelper {
				emitSwiftErrorLiteral(rel, masked, lit, ignoredLine, add, report)
				continue
			}
			value := lit.value
			if !looksLikeUserText(value) || looksLikeCode(value) || looksLikeDateTimeFormatToken(value) || looksLikeInternalIdentifierToken(value) || looksLikeSwiftTokenLiteral(value) {
				continue
			}
			line := lineAt(masked, lit.start)
			if ignoredLine(line) {
				report.noteIgnoredLine()
				continue
			}
			kind := "swift_ui_string"
			if swiftHasInterpolation(value) {
				kind = "swift_interpolated_string"
			}
			key := fmt.Sprintf("%d:%d:%d:%s", line, lit.start, lit.end, kind)
			if seenHelperReturns[key] {
				continue
			}
			seenHelperReturns[key] = true
			addSwiftWarning(rel, line, lit.start, lit.end, "swift_ui_string", value,
				fmt.Sprintf("potential hardcoded user-facing text returned from String helper %s", name),
				"ain add "+scantext.ShellQuote(value), add)
		}
	}
	if scanMultiline {
		scanSwiftMultilineStrings(rel, masked, ignoredLine, add, report)
	}
}

// swiftParamCount approximates the number of parameters in a Swift parameter
// list, ignoring commas nested inside tuples/generics/closures.
func swiftParamCount(params string) int {
	trimmed := strings.TrimSpace(params)
	if trimmed == "" {
		return 0
	}
	depth := 0
	count := 1
	for i := 0; i < len(trimmed); i++ {
		switch trimmed[i] {
		case '(', '[', '<':
			depth++
		case ')', ']', '>':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				count++
			}
		}
	}
	return count
}

// swiftDeclBodyHasStringLiteral reports whether the declaration body opening at
// openBrace contains a string literal (quotes surviving comment masking).
func swiftDeclBodyHasStringLiteral(masked string, openBrace int) bool {
	closeBrace := matchingSwiftBrace(masked, openBrace)
	if closeBrace < 0 {
		closeBrace = len(masked)
	}
	if openBrace < 0 || closeBrace <= openBrace {
		return false
	}
	return strings.Contains(masked[openBrace+1:closeBrace], `"`)
}

type swiftDelimitedLiteral struct {
	content    string
	start, end int
	open       int
}

// collectSwiftMultilineRawLiterals walks comment-masked Swift source and
// collects triple-quoted ("""...""") and raw (#"..."#, including #"""..."""#)
// string literals. Nested quotes/interpolations are skipped with
// skipSwiftStringLiteral, and ordinary single-line strings are skipped so
// their contents are not rescanned.
func collectSwiftMultilineRawLiterals(text string) []swiftDelimitedLiteral {
	var out []swiftDelimitedLiteral
	n := len(text)
	for i := 0; i < n; {
		c := text[i]
		if c != '#' && c != '"' {
			i++
			continue
		}
		if c == '#' {
			hashes := 0
			j := i
			for j < n && text[j] == '#' {
				hashes++
				j++
			}
			if j >= n || text[j] != '"' {
				i = j
				if i == 0 {
					i = 1
				}
				continue
			}
			triple := j+2 < n && text[j+1] == '"' && text[j+2] == '"'
			end := skipSwiftStringLiteral(text, i)
			openLen := hashes + 1
			if triple {
				openLen = hashes + 3
			}
			closeLen := openLen
			if end > i+openLen && end <= n {
				closeStart := end - closeLen
				valid := false
				if triple {
					valid = closeStart >= i+openLen && closeStart+3 <= n &&
						text[closeStart:closeStart+3] == `"""` && swiftHashesAt(text, closeStart+3, hashes)
				} else {
					valid = closeStart >= i+openLen && closeStart < n &&
						text[closeStart] == '"' && swiftHashesAt(text, closeStart+1, hashes)
				}
				if valid {
					out = append(out, swiftDelimitedLiteral{
						content: text[i+openLen : closeStart],
						start:   i + openLen,
						end:     closeStart,
						open:    i,
					})
				}
			}
			if end > i {
				i = end
			} else {
				i = j + 1
			}
			continue
		}
		// c == '"': triple-quoted or ordinary single-line string.
		if i+2 < n && text[i+1] == '"' && text[i+2] == '"' {
			end := skipSwiftStringLiteral(text, i)
			if end > i+3 && end <= n {
				closeStart := end - 3
				if closeStart >= i+3 && closeStart+3 <= n && text[closeStart:closeStart+3] == `"""` {
					out = append(out, swiftDelimitedLiteral{
						content: text[i+3 : closeStart],
						start:   i + 3,
						end:     closeStart,
						open:    i,
					})
				}
			}
			if end > i {
				i = end
			} else {
				i++
			}
			continue
		}
		end := skipSwiftStringLiteral(text, i)
		if end > i {
			i = end
		} else {
			i++
		}
	}
	return out
}

// swiftMultilineLooksLikeCodeOrCSS reports whether a non-HTML multiline/raw
// string is clearly CSS/JS/SQL-like rather than user-facing copy.
func swiftMultilineLooksLikeCodeOrCSS(content string) bool {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return true
	}
	if strings.Contains(trimmed, "{") && strings.Contains(trimmed, "}") {
		// CSS/JS-like blocks use braces with property/statement syntax;
		// plain user copy with a {placeholder} must not be skipped.
		if strings.Contains(trimmed, ":") || strings.Contains(trimmed, ";") {
			return true
		}
	}
	for _, line := range strings.Split(trimmed, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasSuffix(line, ";") || strings.HasSuffix(line, "{") || strings.HasPrefix(line, "}") {
			return true
		}
		for _, prefix := range []string{
			"const ", "let ", "var ", "function ", "import ", "export ", "class ", "struct ",
			"func ", "return ", "console.", "document.", "window.", "if (", "for (", "while (",
			"SELECT ", "INSERT INTO ", "UPDATE ", "DELETE FROM ", "CREATE TABLE ",
		} {
			if strings.HasPrefix(line, prefix) {
				return true
			}
		}
	}
	return false
}

// swiftMultilineHasUserCopy classifies Swift multiline/raw string content.
// HTML templates are stripped and reported only when visible text remains;
// plain text passes looksLikeUserText && !looksLikeCode. CSS/JS-only or
// placeholder-only blocks are skipped.
func swiftMultilineHasUserCopy(content string) bool {
	hasMarkup := scanGoHTMLTag.MatchString(content) || strings.Contains(content, "<")
	if hasMarkup {
		visible := htmlVisibleUserText(content)
		return looksLikeUserText(visible) && !looksLikeCode(visible)
	}
	if goHTMLLooksLikePattern(content) || swiftMultilineLooksLikeCodeOrCSS(content) {
		return false
	}
	visible := htmlVisibleUserText(content)
	return looksLikeUserText(visible) && !looksLikeCode(visible)
}

// scanSwiftMultilineStrings is the opt-in scanner for Swift multiline and raw
// string literals (scan_swift_multiline). It emits swift_multiline_string with
// no ain add suggestion, respecting ai18n-ignore line markers.
func scanSwiftMultilineStrings(rel, masked string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	seen := map[string]bool{}
	for _, lit := range collectSwiftMultilineRawLiterals(masked) {
		if !swiftMultilineHasUserCopy(lit.content) {
			continue
		}
		line := lineAt(masked, lit.open)
		if ignoredLine(line) {
			report.noteIgnoredLine()
			continue
		}
		key := fmt.Sprintf("%d\x00%s", line, lit.content)
		if seen[key] {
			continue
		}
		seen[key] = true
		add(ScanFinding{
			Severity:   "warning",
			File:       rel,
			Line:       line,
			StartByte:  lit.start,
			EndByte:    lit.end,
			Kind:       "swift_multiline_string",
			Text:       lit.content,
			Message:    "potential hardcoded user-facing copy in Swift multiline/raw string (scan_swift_multiline enabled)",
			Suggestion: "migrate user-facing text to a catalog message and render with I18n.t(Messages.…)",
		})
	}
}
