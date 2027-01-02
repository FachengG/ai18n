package text

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

var simplePlaceholderIdent = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// TemplateInterpolationRanges returns the content ranges [start, end) of real
// (unescaped) ${...} interpolations inside a template literal's raw content
// (the text between the backticks). Brace scanning is aware of strings,
// comments, regex literals and nested template literals.
func TemplateInterpolationRanges(value string) [][2]int {
	var out [][2]int
	for i := 0; i < len(value); {
		if value[i] == '\\' {
			if i+1 < len(value) {
				i += 2
			} else {
				i++
			}
			continue
		}
		if value[i] == '$' && i+1 < len(value) && value[i+1] == '{' {
			closePos := skipBraceExpression(value, i+1)
			if closePos > i+2 && closePos <= len(value) && value[closePos-1] == '}' {
				out = append(out, [2]int{i + 2, closePos - 1})
				i = closePos
				continue
			}
		}
		i++
	}
	return out
}

// UnescapeTemplateText resolves JavaScript string/template escape sequences
// (including \xHH, \uHHHH, \u{...} and surrogate pairs) for catalog samples
// and suggestion text.
func UnescapeTemplateText(raw string) string {
	return DecodeTemplateText(raw)
}

// TemplateStaticTextDecoded returns decoded template static text with real
// ${...} interpolations replaced by spaces and whitespace collapsed, matching
// TemplateStaticText but decoding escape sequences first. Escaped dollar signs
// (\${...}, \x24{...}) are treated as literal copy: their $ is omitted from
// the classification view so literal interpolation-like text remains copy.
func TemplateStaticTextDecoded(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] == '\\' {
			decoded, next := decodeJSEscape(raw, i)
			if decoded == "$" && next < len(raw) && raw[next] == '{' {
				end := skipBraceExpression(raw, next)
				if end > next+1 && end <= len(raw) && raw[end-1] == '}' {
					b.WriteString(" value ")
					i = end
					continue
				}
				b.WriteByte(' ')
				i = next
				continue
			}
			if decoded == "\x00" {
				b.WriteByte(' ')
			} else {
				b.WriteString(decoded)
			}
			i = next
			continue
		}
		if raw[i] == '$' && i+1 < len(raw) && raw[i+1] == '{' {
			end := skipBraceExpression(raw, i+1)
			if end > i+2 && end <= len(raw) && raw[end-1] == '}' {
				b.WriteByte(' ')
				i = end
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(raw[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteByte(raw[i])
			i++
			continue
		}
		b.WriteRune(r)
		i += size
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// DecodeTemplateText decodes JavaScript string escape sequences while keeping
// unescaped ${...} template interpolations verbatim. Escaped interpolations
// such as \${name} become literal ${name} text.
func DecodeTemplateText(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] == '\\' {
			decoded, next := decodeJSEscape(raw, i)
			b.WriteString(decoded)
			i = next
			continue
		}
		if raw[i] == '$' && i+1 < len(raw) && raw[i+1] == '{' {
			end := skipBraceExpression(raw, i+1)
			if end > i+2 && end <= len(raw) && raw[end-1] == '}' {
				b.WriteString(raw[i:end])
				i = end
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(raw[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteByte(raw[i])
			i++
			continue
		}
		b.WriteRune(r)
		i += size
	}
	return b.String()
}

// decodeJSEscape decodes one JavaScript escape sequence starting at s[i] == '\\'.
func decodeJSEscape(s string, i int) (string, int) {
	if i+1 >= len(s) {
		return "\\", i + 1
	}
	c := s[i+1]
	if c >= '0' && c <= '7' {
		// ECMAScript legacy octal: first digit 4-7 allows only one more
		// digit; 0-3 allows up to three octal digits total.
		maxDigits := 3
		if c >= '4' {
			maxDigits = 2
		}
		start := i + 1
		end := start
		for end < len(s) && end < start+maxDigits && s[end] >= '0' && s[end] <= '7' {
			end++
		}
		v := 0
		for j := start; j < end; j++ {
			v = v*8 + int(s[j]-'0')
		}
		return string(rune(v)), end
	}
	switch c {
	case 'n':
		return "\n", i + 2
	case 'r':
		return "\r", i + 2
	case 't':
		return "\t", i + 2
	case 'b':
		return "\b", i + 2
	case 'f':
		return "\f", i + 2
	case 'v':
		return "\v", i + 2
	case '\n':
		return "", i + 2
	case '\r':
		if i+2 < len(s) && s[i+2] == '\n' {
			return "", i + 3
		}
		return "", i + 2
	case 'x':
		if i+3 < len(s) {
			if v, ok := parseHex(s[i+2 : i+4]); ok {
				return string(rune(v)), i + 4
			}
		}
		return "x", i + 2
	case 'u':
		if v, next, ok := parseUnicodeEscapeAt(s, i); ok {
			if v >= 0xD800 && v <= 0xDBFF {
				if lo, next2, ok2 := parseUnicodeEscapeAt(s, next); ok2 && lo >= 0xDC00 && lo <= 0xDFFF {
					return string(utf16.DecodeRune(rune(v), rune(lo))), next2
				}
			}
			return string(rune(v)), next
		}
		return "u", i + 2
	default:
		// Simple escape (\', \", \\, \`, \$, \{ ...) -> the escaped char.
		// Preserve multi-byte UTF-8 characters after a backslash.
		r, size := utf8.DecodeRuneInString(s[i+1:])
		if r == utf8.RuneError && size == 1 {
			return string(c), i + 2
		}
		return string(r), i + 1 + size
	}
}

// parseUnicodeEscapeAt parses \uXXXX or \u{...} starting at s[i] == '\\'.
func parseUnicodeEscapeAt(s string, i int) (int, int, bool) {
	if i+1 >= len(s) || s[i] != '\\' || s[i+1] != 'u' {
		return 0, i, false
	}
	if i+2 < len(s) && s[i+2] == '{' {
		end := strings.IndexByte(s[i+3:], '}')
		if end < 0 {
			return 0, i, false
		}
		hex := strings.TrimLeft(s[i+3:i+3+end], "0")
		if hex == "" {
			hex = "0"
		}
		if v, ok := parseHex(hex); ok && v <= utf8.MaxRune {
			return v, i + 3 + end + 1, true
		}
		return 0, i, false
	}
	if i+5 < len(s) {
		if v, ok := parseHex(s[i+2 : i+6]); ok {
			return v, i + 6, true
		}
	}
	return 0, i, false
}

func parseHex(s string) (int, bool) {
	if s == "" || len(s) > 6 {
		return 0, false
	}
	v := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		var d int
		switch {
		case c >= '0' && c <= '9':
			d = int(c - '0')
		case c >= 'a' && c <= 'f':
			d = int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			d = int(c-'A') + 10
		default:
			return 0, false
		}
		v = v*16 + d
	}
	return v, true
}

// TemplateStaticTextRaw removes ${...} interpolations from raw template
// content without collapsing whitespace; escape sequences resolve to the
// escaped character.
func TemplateStaticTextRaw(value string) string {
	var b strings.Builder
	for i := 0; i < len(value); {
		if value[i] == '\\' {
			if i+1 < len(value) {
				b.WriteByte(value[i+1])
				i += 2
				continue
			}
			i++
			continue
		}
		if value[i] == '$' && i+1 < len(value) && value[i+1] == '{' {
			closePos := skipBraceExpression(value, i+1)
			if closePos > i+2 && closePos <= len(value) && value[closePos-1] == '}' {
				i = closePos
				continue
			}
		}
		b.WriteByte(value[i])
		i++
	}
	return b.String()
}

// TemplateStaticText returns raw template content with escapes and ${...}
// interpolations replaced by spaces and whitespace collapsed, so callers can
// judge whether static user copy remains.
func TemplateStaticText(value string) string {
	var b strings.Builder
	for i := 0; i < len(value); {
		if value[i] == '\\' {
			if i+1 < len(value) {
				b.WriteByte(' ')
				i += 2
				continue
			}
			i++
			continue
		}
		if value[i] == '$' && i+1 < len(value) && value[i+1] == '{' {
			closePos := skipBraceExpression(value, i+1)
			if closePos > i+2 && closePos <= len(value) && value[closePos-1] == '}' {
				b.WriteByte(' ')
				i = closePos
				continue
			}
		}
		b.WriteByte(value[i])
		i++
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

type placeholderPlan struct {
	names        []string // placeholder name per expression, in input order
	placeholders []string // unique names in first-use order
	params       []string // "<name>: <expr>" pairs in first-use order
}

// planPlaceholders assigns placeholder names: simple identifier expressions
// keep their own name and reserve it up front; complex expressions become
// value, value2, ... (skipping reserved or used names); duplicate expressions
// reuse the same placeholder.
func planPlaceholders(exprs []string) placeholderPlan {
	trimmed := make([]string, len(exprs))
	reserved := map[string]bool{}
	for i, raw := range exprs {
		expr := strings.TrimSpace(raw)
		trimmed[i] = expr
		if simplePlaceholderIdent.MatchString(expr) {
			reserved[expr] = true
		}
	}
	used := make(map[string]bool, len(reserved))
	for name := range reserved {
		used[name] = true
	}
	exprName := map[string]string{}
	seenName := map[string]bool{}
	plan := placeholderPlan{names: make([]string, len(exprs))}
	fallbackIdx := 1
	for i, expr := range trimmed {
		name, ok := exprName[expr]
		if !ok {
			if simplePlaceholderIdent.MatchString(expr) {
				name = expr
			} else {
				for {
					candidate := "value"
					if fallbackIdx > 1 {
						candidate = fmt.Sprintf("value%d", fallbackIdx)
					}
					fallbackIdx++
					if !used[candidate] {
						name = candidate
						break
					}
				}
			}
			exprName[expr] = name
			used[name] = true
		}
		plan.names[i] = name
		if !seenName[name] {
			seenName[name] = true
			plan.placeholders = append(plan.placeholders, name)
			plan.params = append(plan.params, fmt.Sprintf("%s: %s", name, expr))
		}
	}
	return plan
}

// TemplateSample builds a catalog source sample from parser-provided template
// parts. quasis holds the raw static text segments between interpolations
// (len(quasis) == len(exprs)+1, escapes unresolved as in source); exprs holds
// the source text of each interpolation expression. Missing quasis are treated
// as empty.
//
// The returned sourceSample replaces each interpolation with "{name}"; the
// placeholders and params follow planPlaceholders. A parser that already
// decoded static text (cooked values) can pass escapes resolved.
func TemplateSample(quasis, exprs []string) (sourceSample string, placeholders []string, params []string) {
	plan := planPlaceholders(exprs)
	var b strings.Builder
	for i, name := range plan.names {
		if i < len(quasis) {
			b.WriteString(UnescapeTemplateText(quasis[i]))
		}
		b.WriteString("{" + name + "}")
	}
	if len(quasis) > len(exprs) {
		b.WriteString(UnescapeTemplateText(quasis[len(exprs)]))
	}
	return b.String(), plan.placeholders, plan.params
}

// InterpolatedCatalogTemplate converts raw template literal content (the text
// between the backticks) into a catalog source sample with {placeholder} tokens
// and matching `name: expr` parameter pairs.
func InterpolatedCatalogTemplate(value string) (sourceSample string, placeholders []string, params []string) {
	ranges := TemplateInterpolationRanges(value)
	exprs := make([]string, 0, len(ranges))
	quasis := make([]string, 0, len(ranges)+1)
	prev := 0
	for _, r := range ranges {
		quasis = append(quasis, value[prev:r[0]-2])
		exprs = append(exprs, value[r[0]:r[1]])
		prev = r[1] + 1
	}
	quasis = append(quasis, value[prev:])
	return TemplateSample(quasis, exprs)
}

// ---- Interpolation brace scanner ----

func isJSIdentifierStart(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isJSIdentifierByte(c byte) bool {
	return isJSIdentifierStart(c) || (c >= '0' && c <= '9')
}

// SkipBraceExpression returns the offset just after the '}' matching the '{'
// at openPos, or len(source) when unmatched. It is the shared JS content
// scanner used by the parser adapter for template interpolation braces.
func SkipBraceExpression(source string, openPos int) int {
	return skipBraceExpression(source, openPos)
}

// skipBraceExpression returns the offset just after the '}' matching the '{'
// at openPos, or len(source) when unmatched. It skips line/block comments,
// regex literals, string literals and nested template literals.
func skipBraceExpression(source string, openPos int) int {
	n := len(source)
	depth := 1
	for i := openPos + 1; i < n; {
		c := source[i]
		if c == '/' && i+1 < n {
			if source[i+1] == '/' {
				i += 2
				for i < n && source[i] != '\n' && source[i] != '\r' {
					i++
				}
				continue
			}
			if source[i+1] == '*' {
				i += 2
				for i+1 < n && (source[i] != '*' || source[i+1] != '/') {
					i++
				}
				if i+1 < n {
					i += 2
				}
				continue
			}
		}
		if c == '/' && looksLikeRegexStart(source, i) {
			if next := skipRegexLiteral(source, i); next > i {
				i = next
				continue
			}
		}
		if c == '`' {
			if next, ok := skipTemplateLiteral(source, i); ok && next > i {
				i = next
				continue
			}
		}
		if c == '\'' || c == '"' {
			if next := skipStringLiteral(source, i); next > i {
				i = next
				continue
			}
		}
		switch c {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
		i++
	}
	return n
}

// skipTemplateLiteral returns the offset just after the closing backtick of
// the template literal starting at start. Unclosed templates return ok=false.
func skipTemplateLiteral(source string, start int) (next int, ok bool) {
	n := len(source)
	if start < 0 || start >= n || source[start] != '`' {
		return start, false
	}
	i := start + 1
	for i < n {
		c := source[i]
		if c == '\\' {
			i += 2
			continue
		}
		if c == '`' {
			return i + 1, true
		}
		if c == '$' && i+1 < n && source[i+1] == '{' {
			closePos := skipBraceExpression(source, i+1)
			if closePos > i+1 && closePos <= n && closePos-1 > i+1 && source[closePos-1] == '}' {
				i = closePos
				continue
			}
			i += 2
			continue
		}
		i++
	}
	return n, false
}

// skipStringLiteral returns the offset after the closing quote of the
// single- or double-quoted string starting at start. Unterminated strings stop
// at the line break or end of input.
func skipStringLiteral(source string, start int) int {
	n := len(source)
	if start < 0 || start >= n || (source[start] != '\'' && source[start] != '"') {
		return start
	}
	quote := source[start]
	j := start + 1
	for j < n {
		if source[j] == '\\' {
			j += 2
			continue
		}
		if source[j] == quote {
			return j + 1
		}
		if source[j] == '\n' || source[j] == '\r' {
			return j
		}
		j++
	}
	return n
}

func looksLikeRegexStart(source string, i int) bool {
	if i < 0 || i >= len(source) || source[i] != '/' {
		return false
	}
	for j := i - 1; j >= 0; j-- {
		c := source[j]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			continue
		}
		switch c {
		case '+', '-':
			if j > 0 && source[j-1] == c {
				return false
			}
			return true
		case '=', '(', ',', ':', '!', '&', '|', '?', ';', '{', '[', '~', '*', '%', '^':
			return true
		case ')':
			return regexFollowsControlParenText(source, j)
		case '}':
			return regexFollowsBlockBraceText(source, j)
		case '>':
			// Arrow function `=> /regex/`.
			k := j - 1
			for k >= 0 && (source[k] == ' ' || source[k] == '\t' || source[k] == '\r' || source[k] == '\n') {
				k--
			}
			return k >= 0 && source[k] == '='
		}
		// Check keyword contexts such as return /regex/, case /regex/.
		if isJSIdentifierByte(c) {
			end := j + 1
			start := j
			for start > 0 && isJSIdentifierByte(source[start-1]) {
				start--
			}
			switch source[start:end] {
			case "return", "case", "throw", "else", "yield", "await", "typeof", "void", "delete", "in", "of", "do", "new", "instanceof":
				return true
			}
		}
		return false
	}
	return true
}

func regexFollowsControlParenText(source string, pos int) bool {
	depth := 0
	for j := pos; j >= 0; {
		c := source[j]
		if c == '\'' || c == '"' || c == '`' {
			if next := regexSkipQuotedBackwardText(source, j); next < j {
				j = next
				continue
			}
			j--
			continue
		}
		switch c {
		case ')':
			depth++
		case '(':
			depth--
			if depth == 0 {
				k := j - 1
				for k >= 0 && isJSSpaceByte(source[k]) {
					k--
				}
				end := k + 1
				for k >= 0 && isJSIdentifierByte(source[k]) {
					k--
				}
				word := source[k+1 : end]
				if k >= 0 && source[k] == '.' {
					return false
				}
				switch word {
				case "if", "while", "for", "with", "switch", "catch":
					return true
				}
				return false
			}
		}
		j--
	}
	return false
}

func regexSkipQuotedBackwardText(source string, pos int) int {
	quote := source[pos]
	for j := pos - 1; j >= 0; j-- {
		if source[j] == '\\' {
			j--
			continue
		}
		if source[j] == quote {
			return j - 1
		}
		if quote != '`' && (source[j] == '\n' || source[j] == '\r') {
			break
		}
	}
	return pos - 1
}

func regexFollowsBlockBraceText(source string, pos int) bool {
	depth := 0
	for j := pos; j >= 0; {
		c := source[j]
		if c == '\'' || c == '"' || c == '`' {
			if next := regexSkipQuotedBackwardText(source, j); next < j {
				j = next
				continue
			}
			j--
			continue
		}
		if c == '}' {
			depth++
		} else if c == '{' {
			depth--
			if depth == 0 {
				return regexBraceOpensBlockText(source, j)
			}
		}
		j--
	}
	return false
}

func regexBraceOpensBlockText(source string, open int) bool {
	k := open - 1
	for k >= 0 && isJSSpaceByte(source[k]) {
		k--
	}
	if k < 0 {
		return true
	}
	c := source[k]
	switch c {
	case ')', ';', '}':
		return true
	case '{':
		if k > 0 && (source[k-1] == '{' || source[k-1] == '$') {
			return false
		}
		return true
	case '>':
		return k > 0 && source[k-1] == '='
	case '=', ':', ',', '(', '[', '?', '&', '|', '+', '-', '*', '/', '%', '!', '~', '^', '<':
		return false
	}
	if isJSIdentifierByte(c) {
		end := k + 1
		start := k
		for start > 0 && isJSIdentifierByte(source[start-1]) {
			start--
		}
		switch source[start:end] {
		case "else", "try", "finally", "do":
			return true
		case "return", "yield", "case", "throw", "typeof", "void", "delete", "new", "in", "of":
			return false
		default:
			return true
		}
	}
	return false
}

func isJSSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f'
}

func skipRegexLiteral(source string, i int) int {
	n := len(source)
	j := i + 1
	inClass := false
	for j < n {
		c := source[j]
		if c == '\\' {
			j += 2
			continue
		}
		if c == '\n' || c == '\r' {
			return i
		}
		if c == '[' {
			inClass = true
		} else if c == ']' {
			inClass = false
		} else if c == '/' && !inClass {
			return j + 1
		}
		j++
	}
	return i
}
