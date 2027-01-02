package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/FachengG/ai18n/internal/codegen"
	"github.com/FachengG/ai18n/internal/scan/jsparse"
	scantext "github.com/FachengG/ai18n/internal/scan/text"
)

var (
	frontendIdentPattern   = regexp.MustCompile(`\b[A-Z][A-Z0-9]*_[A-Za-z0-9]{4,16}_[\p{L}0-9_]+\b`)
	frontendUnknownPattern = regexp.MustCompile(`\b[A-Z][A-Z0-9]{0,3}_[A-Za-z0-9]{4,16}_[a-z][\p{L}0-9_]*\b`)
	frontendKeyPattern     = regexp.MustCompile(`\bmessageKeys\s*\[\s*["']([^"']+)["']\s*\]`)
	frontendCallKeyPattern = regexp.MustCompile(`\b(?:t|te|\w+\.t)\s*\(\s*["']([^"']+)["']\s*(?:,|\))`)
	frontendTestFile       = regexp.MustCompile(`\.(test|spec)\.[a-z]+$`)
)

// frontendCallKeyPattern returns the static t("key")/te("key")/i18n.t("key")
// matcher plus any project-configured custom key callers (exact identifier or
// dotted callee names, quoted safely; no regex input).
func (m *Manager) frontendCallKeyPattern() *regexp.Regexp {
	if len(m.FrontendKeyCallersAdd) == 0 {
		return frontendCallKeyPattern
	}
	alts := []string{`t`, `te`, `\w+\.t`}
	seen := map[string]bool{"t": true, "te": true, `\w+\.t`: true}
	for _, raw := range m.FrontendKeyCallersAdd {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		var alt string
		if strings.Contains(name, ".") {
			alt = regexp.QuoteMeta(name)
		} else {
			alt = `(?:[\w$]+\.)*` + regexp.QuoteMeta(name)
		}
		if seen[alt] {
			continue
		}
		seen[alt] = true
		alts = append(alts, alt)
	}
	if len(alts) == 3 {
		return frontendCallKeyPattern
	}
	return regexp.MustCompile(`(?:^|[^\w])(?:` + strings.Join(alts, "|") + `)\s*\(\s*["']([^"']+)["']\s*(?:,|\))`)
}

func frontendIdentifier(doc Manifest, msg ManifestMessage, keyMaxLength int) string {
	slug := messageSlugForMessage(msg, originalIdentifierLanguagesAllows("javascript"), keyMaxLength)
	return buildMessageVarName(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Tag, slug)
}

// messageVisibleToFrontend reports whether frontend runtime/locale targets may
// include this message scope. Explicitly backend-only messages are not
// available to frontend code; unset scope remains visible to both sides
// alongside frontend and shared scopes.
func messageVisibleToFrontend(scope string) bool {
	switch strings.ToLower(strings.TrimSpace(scope)) {
	case "", "frontend", "shared":
		return true
	default:
		return false
	}
}

func frontendSourceFile(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".d.ts") || strings.HasSuffix(lower, "_pb.ts") ||
		strings.HasSuffix(lower, "_pb.js") ||
		strings.HasSuffix(lower, "_connect.ts") || strings.HasSuffix(lower, "_connect.js") ||
		strings.HasSuffix(lower, "_connect.mjs") || strings.HasSuffix(lower, "_connect.cjs") ||
		frontendTestFile.MatchString(lower) {
		return false
	}
	if strings.ToLower(name) == "package.swift" {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".vue", ".swift":
		return true
	}
	return false
}

// frontendSkipDir reports whether name is a built-in frontend skip directory.
// It intentionally excludes Go-oriented names such as rpc, db, i18n and
// locales so application folders like web/src/rpc are scanned by frontend
// usage discovery. Configure additional names with frontend_skip_dirs.
func frontendSkipDir(name string) bool {
	switch name {
	case "tests", "test", "Tests", "__tests__", "e2e", "dist", "build", "node_modules", "vendor", "coverage", "testdata", "__pycache__":
		return true
	}
	return false
}

// skipFrontendDir reports whether a directory base name is skipped while
// scanning frontend_source_dirs, honoring built-in frontend defaults plus
// configured FrontendSkipDirs.
func (m *Manager) skipFrontendDir(name string) bool {
	if strings.HasPrefix(name, ".") || frontendSkipDir(name) {
		return true
	}
	for _, extra := range m.FrontendSkipDirs {
		if strings.TrimSpace(extra) == name {
			return true
		}
	}
	return false
}

// maskFrontendSource returns two same-length views of JS/TS/Vue source:
//   - codeMask: comments and string/template literals replaced with spaces
//     (newlines preserved) so identifiers inside ordinary strings/comments are
//     never treated as generated variable references;
//   - noComments: comments replaced with spaces but string literals kept, so
//     semantic-key lookups t("key") / messageKeys["key"] can be matched.
func maskFrontendSource(text string) (string, string) {
	code := []byte(text)
	noComments := []byte(text)
	n := len(text)
	blankCode := func(from, to int) {
		for i := from; i < to && i < n; i++ {
			if code[i] != '\n' && code[i] != '\r' {
				code[i] = ' '
			}
		}
	}
	blankBoth := func(from, to int) {
		for i := from; i < to && i < n; i++ {
			if code[i] != '\n' && code[i] != '\r' {
				code[i] = ' '
			}
			if noComments[i] != '\n' && noComments[i] != '\r' {
				noComments[i] = ' '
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
			blankBoth(start, i)
			continue
		}
		if c == '/' && i+1 < n && text[i+1] == '*' {
			start := i
			i += 2
			for i+1 < n && (text[i] != '*' || text[i+1] != '/') {
				i++
			}
			if i+1 < n {
				i += 2
			}
			blankBoth(start, i)
			continue
		}
		if c == '<' && strings.HasPrefix(text[i:], "<!--") {
			start := i
			i += 4
			for i+3 < n && !strings.HasPrefix(text[i:], "-->") {
				i++
			}
			if i+3 <= n {
				i += 3
			}
			blankBoth(start, i)
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			if c != '`' && !frontendQuoteCanStartLiteral(text, i) {
				i++
				continue
			}
			quote := c
			start := i
			i++
			for i < n {
				if text[i] == '\\' {
					i += 2
					continue
				}
				if text[i] == quote {
					i++
					break
				}
				if quote != '`' && (text[i] == '\n' || text[i] == '\r') {
					break
				}
				i++
			}
			blankCode(start, i)
			continue
		}
		i++
	}
	return string(code), string(noComments)
}

type frontendScanResult struct {
	used             map[string]bool
	usedByLanguage   map[string]map[string]bool
	usages           int
	usagesByLanguage map[string]int
	dynamicUsages    int
	violations       []string
}

// frontendLanguage maps a frontend source file extension to the language key
// used in CheckReport.UsageByLanguage and UsedByLanguage.
func frontendLanguage(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".ts":
		return "ts"
	case ".tsx":
		return "tsx"
	case ".js":
		return "js"
	case ".jsx":
		return "jsx"
	case ".mjs":
		return "mjs"
	case ".cjs":
		return "cjs"
	case ".vue":
		return "vue"
	case ".swift":
		return "swift"
	case ".py":
		return "python"
	}
	return strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
}

type frontendLiteral struct {
	start int
	end   int
	value string
}

// frontendStringLiterals returns single-, double-, and non-interpolated
// template string literal spans in source, ignoring comments. It is used for
// dynamic-key recognition: any exact semantic key appearing as a string literal
// (for example view metadata such as key: "admin.backup.kicker") marks that
// message as referenced even when t(variable) cannot be resolved statically.
func frontendStringLiterals(text string) []frontendLiteral {
	return frontendStringLiteralsContext(text, false, 0)
}

// frontendStringLiteralsExpr scans JS expression text (template interpolation
// contents or Vue bound-attribute expressions) where regex literals are valid
// JS, not raw template text.
func frontendStringLiteralsExpr(text string) []frontendLiteral {
	return frontendStringLiteralsContext(text, true, 0)
}

func frontendStringLiteralsContext(text string, exprContext bool, regexMode frontendRegexMode) []frontendLiteral {
	var out []frontendLiteral
	n := len(text)
	for i := 0; i < n; {
		c := text[i]
		if c == '/' && i+1 < n && text[i+1] == '/' {
			i += 2
			for i < n && text[i] != '\n' && text[i] != '\r' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < n && text[i+1] == '*' {
			i += 2
			for i+1 < n && (text[i] != '*' || text[i+1] != '/') {
				i++
			}
			if i+1 < n {
				i += 2
			}
			continue
		}
		if c == '<' && strings.HasPrefix(text[i:], "<!--") {
			i += 4
			for i+3 < n && !strings.HasPrefix(text[i:], "-->") {
				i++
			}
			if i+3 <= n {
				i += 3
			}
			continue
		}
		if exprContext && c == '/' && i+1 < n && text[i+1] != '/' && text[i+1] != '*' && frontendRegexStartsAtMode(text, i, regexMode) {
			if next := frontendSkipRegexSource(text, i); next > i+1 {
				i = next
				continue
			}
		}
		if c == '\'' || c == '"' || c == '`' {
			if c != '`' && !frontendQuoteCanStartLiteral(text, i) {
				i++
				continue
			}
			quote := c
			start := i
			i++
			var b strings.Builder
			escaped := false
			interpolated := false
			closed := false
			for i < n {
				if text[i] == '\\' {
					escaped = true
					if i+1 < n {
						b.WriteByte(text[i])
						b.WriteByte(text[i+1])
						if text[i+1] == '\r' && i+2 < n && text[i+2] == '\n' {
							b.WriteByte(text[i+2])
							i += 3
							continue
						}
						i += 2
						continue
					}
					i++
					continue
				}
				if quote == '`' && text[i] == '$' && i+1 < n && text[i+1] == '{' {
					interpolated = true
					closePos := scantext.SkipBraceExpression(text, i+1)
					if closePos > i+2 && closePos <= n && text[closePos-1] == '}' {
						for _, inner := range frontendStringLiteralsContext(text[i+2:closePos-1], true, 0) {
							inner.start += i + 2
							inner.end += i + 2
							out = append(out, inner)
						}
						i = closePos
						continue
					}
				}
				if text[i] == quote {
					i++
					closed = true
					break
				}
				if quote != '`' && (text[i] == '\n' || text[i] == '\r') {
					break
				}
				b.WriteByte(text[i])
				i++
			}
			if closed && !interpolated {
				value := b.String()
				if escaped {
					value = scantext.UnescapeTemplateText(value)
				}
				out = append(out, frontendLiteral{start: start, end: i, value: value})
			}
			continue
		}
		i++
	}
	return out
}

// frontendDynamicKeyMatcher describes a dynamic semantic-key construction such as
// `sync.lifecycle.${state}` or "views.report." + period. Matching catalog keys
// are counted as dynamic usages and protected from unused/prune.
type frontendDynamicKeyMatcher struct {
	pattern string
	start   int
	regex   *regexp.Regexp
}

// frontendPatternLiteralStar encodes a literal "*" in a static key segment so
// splitFrontendKeyPatternParts cannot mistake it for the dynamic "*" wildcard.
// Control bytes cannot appear in catalog keys, so NUL is collision-free.
const frontendPatternLiteralStar = "\x00"

func frontendEncodePatternLiteral(s string) string {
	return strings.ReplaceAll(s, "*", frontendPatternLiteralStar)
}

func frontendDecodePatternLiteral(s string) string {
	return strings.ReplaceAll(s, frontendPatternLiteralStar, "*")
}

func newFrontendDynamicKeyMatcher(parts []string, start int) (frontendDynamicKeyMatcher, bool) {
	if len(parts) == 0 || parts[0] == "*" {
		// Reject unbounded leading wildcards such as `${x}.title` to avoid
		// protecting every key with a matching suffix.
		return frontendDynamicKeyMatcher{}, false
	}
	hasDot := false
	for _, part := range parts {
		if part == "*" {
			continue
		}
		if strings.Contains(part, ".") {
			hasDot = true
		}
	}
	if !hasDot {
		return frontendDynamicKeyMatcher{}, false
	}
	var b strings.Builder
	b.WriteString("^")
	for _, part := range parts {
		if part == "*" {
			b.WriteString(".*")
			continue
		}
		b.WriteString(regexp.QuoteMeta(frontendDecodePatternLiteral(part)))
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return frontendDynamicKeyMatcher{}, false
	}
	var pattern strings.Builder
	for _, part := range parts {
		if part == "*" {
			pattern.WriteString("*")
			continue
		}
		pattern.WriteString(frontendDecodePatternLiteral(part))
	}
	return frontendDynamicKeyMatcher{pattern: pattern.String(), start: start, regex: re}, true
}

func splitFrontendKeyPatternParts(pattern string) []string {
	segs := strings.Split(pattern, "*")
	parts := make([]string, 0, len(segs)*2)
	for i, seg := range segs {
		if seg != "" {
			parts = append(parts, seg)
		}
		if i < len(segs)-1 {
			parts = append(parts, "*")
		}
	}
	return parts
}

// frontendTemplateKeyPatterns finds interpolated template literals and turns
// their static segments into key match patterns (`prefix.${x}.suffix` ->
// `prefix.*.suffix`). Non-key-related templates without dot/static text are
// ignored. scan is a substring of the analyzer context starting at base; all
// reported offsets and narrowing use positions in the full context.
func (a *frontendDynamicAnalyzer) templateKeyPatterns(scan string, base int, exprContext bool, regexMode frontendRegexMode) []frontendDynamicKeyMatcher {
	var out []frontendDynamicKeyMatcher
	n := len(scan)
	for i := 0; i < n; {
		c := scan[i]
		if c == '/' && i+1 < n && scan[i+1] == '/' {
			i += 2
			for i < n && scan[i] != '\n' && scan[i] != '\r' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < n && scan[i+1] == '*' {
			i += 2
			for i+1 < n && (scan[i] != '*' || scan[i+1] != '/') {
				i++
			}
			if i+1 < n {
				i += 2
			}
			continue
		}
		if c == '<' && strings.HasPrefix(scan[i:], "<!--") {
			i += 4
			for i+3 < n && !strings.HasPrefix(scan[i:], "-->") {
				i++
			}
			if i+3 <= n {
				i += 3
			}
			continue
		}
		if exprContext && c == '/' && i+1 < n && scan[i+1] != '/' && scan[i+1] != '*' && frontendRegexStartsAtMode(scan, i, regexMode) {
			if next := frontendSkipRegexSource(scan, i); next > i+1 {
				i = next
				continue
			}
		}
		if c == '\'' || c == '"' {
			if !frontendQuoteCanStartLiteral(scan, i) {
				i++
				continue
			}
			quote := c
			i++
			for i < n {
				if scan[i] == '\\' {
					i += 2
					continue
				}
				if scan[i] == quote {
					i++
					break
				}
				if scan[i] == '\n' || scan[i] == '\r' {
					break
				}
				i++
			}
			continue
		}
		if c != '`' {
			i++
			continue
		}
		start := i
		i++
		patterns := []string{""}
		var cur strings.Builder
		flushStatic := func() {
			if cur.Len() == 0 {
				return
			}
			seg := frontendEncodePatternLiteral(scantext.UnescapeTemplateText(cur.String()))
			cur.Reset()
			if seg == "" {
				return
			}
			for j := range patterns {
				patterns[j] += seg
			}
		}
		interpolated := false
		for i < n {
			if scan[i] == '\\' {
				// Keep escape sequences intact in the raw static segment and
				// decode them once flushed, matching JS string/template
				// semantics (\x2e, \u002e, \u{2e}, line continuations).
				if i+1 < n {
					cur.WriteByte(scan[i])
					cur.WriteByte(scan[i+1])
					i += 2
					continue
				}
				cur.WriteByte(scan[i])
				i++
				break
			}
			if scan[i] == '$' && i+1 < n && scan[i+1] == '{' {
				closePos := scantext.SkipBraceExpression(scan, i+1)
				if closePos > i+2 && closePos <= n && scan[closePos-1] == '}' {
					interpolated = true
					flushStatic()
					exprPos := base + i + 2
					choices := a.narrowedChoices(scan[i+2:closePos-1], exprPos)
					if len(choices) > 0 && len(patterns)*len(choices) <= 32 {
						expanded := make([]string, 0, len(patterns)*len(choices))
						for _, prefix := range patterns {
							for _, choice := range choices {
								expanded = append(expanded, prefix+frontendEncodePatternLiteral(choice))
							}
						}
						patterns = expanded
					} else {
						for j := range patterns {
							patterns[j] += "*"
						}
					}
					out = append(out, a.templateKeyPatterns(scan[i+2:closePos-1], exprPos, true, 0)...)
					i = closePos
					continue
				}
			}
			if scan[i] == '`' {
				i++
				break
			}
			cur.WriteByte(scan[i])
			i++
		}
		if interpolated {
			flushStatic()
			for _, rawPattern := range patterns {
				if pat, ok := newFrontendDynamicKeyMatcher(splitFrontendKeyPatternParts(rawPattern), base+start); ok {
					out = append(out, pat)
				}
			}
		}
	}
	return out
}

// frontendLiteralValueAt parses a simple string literal starting at pos and
// returns its value and end offset.
func frontendLiteralValueAt(text string, pos int) (string, int, bool) {
	n := len(text)
	if pos >= n || (text[pos] != '\'' && text[pos] != '"') {
		return "", pos, false
	}
	quote := text[pos]
	i := pos + 1
	var b strings.Builder
	for i < n {
		if text[i] == '\\' {
			if i+1 < n {
				if text[i+1] == '\r' && i+2 < n && text[i+2] == '\n' {
					i += 3
					continue
				}
				b.WriteByte(text[i+1])
				i += 2
				continue
			}
			i++
			break
		}
		if text[i] == quote {
			return b.String(), i + 1, true
		}
		if text[i] == '\n' || text[i] == '\r' {
			return "", pos, false
		}
		b.WriteByte(text[i])
		i++
	}
	return "", pos, false
}

func frontendPlusSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

func frontendSkipPlusSpace(scan string, i, limit int) int {
	for i < limit && frontendPlusSpace(scan[i]) {
		i++
	}
	return i
}

// frontendSkipPlusTrivia skips whitespace and line/block comments.
func frontendSkipPlusTrivia(scan string, i, limit int) int {
	for {
		i = frontendSkipPlusSpace(scan, i, limit)
		if i+1 >= limit || scan[i] != '/' {
			return i
		}
		if scan[i+1] == '/' {
			i += 2
			for i < limit && scan[i] != '\n' && scan[i] != '\r' {
				i++
			}
			continue
		}
		if scan[i+1] == '*' {
			i += 2
			for i+1 < limit && (scan[i] != '*' || scan[i+1] != '/') {
				i++
			}
			if i+1 < limit {
				i += 2
			} else {
				return limit
			}
			continue
		}
		return i
	}
}

// frontendSkipPlusTriviaBackward returns the index of the previous significant
// non-whitespace/non-comment byte before i, or -1.
func frontendLineCommentIndex(line string) int {
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '\'' || c == '"' || c == '`' {
			q := c
			i++
			for i < len(line) && line[i] != q {
				if line[i] == '\\' {
					i++
				}
				i++
			}
			continue
		}
		if c == '/' && i+1 < len(line) && line[i+1] == '/' {
			return i
		}
		if c == '/' && i+1 < len(line) && line[i+1] == '*' {
			end := i + 2
			for end+1 < len(line) && !(line[end] == '*' && line[end+1] == '/') {
				end++
			}
			if end+1 < len(line) {
				i = end + 1
			}
		}
	}
	return -1
}

func frontendSkipPlusTriviaBackward(scan string, i int) int {
	for i >= 0 {
		for i >= 0 && frontendPlusSpace(scan[i]) {
			i--
		}
		if i < 0 {
			return -1
		}
		lineStart := i
		for lineStart > 0 && scan[lineStart-1] != '\n' && scan[lineStart-1] != '\r' {
			lineStart--
		}
		if comment := frontendLineCommentIndex(scan[lineStart : i+1]); comment >= 0 {
			i = lineStart + comment - 1
			continue
		}
		if i <= 0 || scan[i] != '/' || scan[i-1] != '*' {
			return i
		}
		// Skip a block comment ending at i (`*/`).
		end := i - 2
		for end > 0 && !(scan[end-1] == '/' && scan[end] == '*') {
			end--
		}
		if end <= 0 {
			return -1
		}
		i = end - 2
	}
	return -1
}

// frontendDecodedQuotedLiteralAt parses a single/double quoted string literal
// at pos and returns its decoded value and end offset.
func frontendDecodedQuotedLiteralAt(scan string, pos int) (string, int, bool) {
	n := len(scan)
	if pos >= n || (scan[pos] != '\'' && scan[pos] != '"') {
		return "", pos, false
	}
	quote := scan[pos]
	i := pos + 1
	for i < n {
		if scan[i] == '\\' {
			if i+1 < n {
				if scan[i+1] == '\r' && i+2 < n && scan[i+2] == '\n' {
					i += 3
					continue
				}
				i += 2
				continue
			}
			return "", pos, false
		}
		if scan[i] == quote {
			raw := scan[pos+1 : i]
			if strings.ContainsRune(raw, '\\') {
				raw = scantext.UnescapeTemplateText(raw)
			}
			return raw, i + 1, true
		}
		if scan[i] == '\n' || scan[i] == '\r' {
			return "", pos, false
		}
		i++
	}
	return "", pos, false
}

// frontendParenIsGrouping reports whether the '(' at openPos is an expression
// grouping paren (as opposed to a call, method, control-condition, parameter
// list or function call parenthesis). It is used only to decide whether a
// parenthesized static operand/group can join an enclosing '+' key chain.
func frontendParenIsGrouping(scan string, openPos int) bool {
	if openPos < 0 || openPos >= len(scan) || scan[openPos] != '(' {
		return false
	}
	p := frontendSkipPlusTriviaBackward(scan, openPos-1)
	if p < 0 {
		return true
	}
	c := scan[p]
	if c == '\'' || c == '"' || c == '`' || c == ']' || c == '}' {
		return false
	}
	if c == ')' {
		// Grouping expression statements may follow a control-statement
		// condition (`if (x) (expr) + suffix`), but not a call result
		// (`f() (expr)` / `f()(...)`).
		return frontendParenFollowsControlKeyword(scan, p)
	}
	if !frontendIsIdentByte(c) {
		return true
	}
	start := p
	for start > 0 && frontendIsIdentByte(scan[start-1]) {
		start--
	}
	switch scan[start : p+1] {
	case "return", "throw", "yield", "await", "typeof", "void", "delete", "new",
		"case", "else", "do", "in", "of", "instanceof", "as", "satisfies", "extends":
		return true
	}
	return false
}

// frontendFindMatchingParen returns the index of the ')' matching the '(' at
// open, skipping strings, template literals, comments and common regex
// literals. It returns -1 for an unbalanced group.
func frontendFindMatchingParen(scan string, open int) int {
	n := len(scan)
	depth := 0
	for i := open; i < n; {
		c := scan[i]
		if c == '\'' || c == '"' {
			if frontendQuoteCanStartLiteral(scan, i) {
				if _, next, ok := frontendLiteralValueAt(scan, i); ok {
					i = next
					continue
				}
			}
			i++
			continue
		}
		if c == '`' {
			if next := frontendSkipTemplateSource(scan, i); next > i {
				i = next
				continue
			}
		}
		if c == '/' && i+1 < n {
			if scan[i+1] == '/' {
				i += 2
				for i < n && scan[i] != '\n' && scan[i] != '\r' {
					i++
				}
				continue
			}
			if scan[i+1] == '*' {
				i += 2
				for i+1 < n && (scan[i] != '*' || scan[i+1] != '/') {
					i++
				}
				if i+1 < n {
					i += 2
				}
				continue
			}
			if frontendRegexStartsAt(scan, i) {
				if next := frontendSkipRegexSource(scan, i); next > i+1 {
					i = next
					continue
				}
			}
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

// frontendPlusCandidateStart ascends through directly wrapping grouping
// parentheses around a static literal operand so `("views." + "grouped.") +
// period` and `("views.report.") + period` participate in the outer key chain.
func frontendPlusCandidateStart(scan string, litStart int) int {
	pos := litStart
	start := litStart
	for {
		prev := frontendSkipPlusTriviaBackward(scan, pos-1)
		if prev < 0 || scan[prev] != '(' || !frontendParenIsGrouping(scan, prev) {
			break
		}
		closePos := frontendFindMatchingParen(scan, prev)
		if closePos <= pos {
			break
		}
		start = prev
		pos = prev
	}
	return start
}

func frontendPlusStripTypeAssertion(scan string, start, end int) (int, bool) {
	if end <= start {
		return 0, false
	}
	toks := frontendTokenize(scan[start:end])
	if len(toks) == 0 {
		return 0, false
	}
	openMap, _ := frontendBracketMaps(toks)
	cut, ok := frontendTopLevelAssertionCut(toks, openMap, 0, len(toks)-1)
	if !ok || cut <= 0 {
		return 0, false
	}
	return start + toks[cut].start, true
}

// frontendSkipPlusOperandAssertions skips chained top-level `as`/`satisfies`
// assertions attached to a static literal operand (for example
// `"views." as const + period` or `"views." as const satisfies string + period`
// in a concatenation chain). It returns the offset of the next top-level
// concatenation boundary/terminator and whether at least one valid assertion
// was skipped.
func frontendSkipPlusOperandAssertions(scan string, pos, limit int) (int, bool) {
	start := frontendSkipPlusTrivia(scan, pos, limit)
	if start >= limit {
		return pos, false
	}
	// Cheap keyword lookahead avoids tokenizing the remaining file for every
	// ordinary string literal in large JS/TS files.
	assertionStart := false
	for _, kw := range []string{"as", "satisfies"} {
		if start+len(kw) <= limit && scan[start:start+len(kw)] == kw &&
			(start+len(kw) == limit || !frontendIsIdentByte(scan[start+len(kw)])) {
			assertionStart = true
			break
		}
	}
	if !assertionStart {
		return pos, false
	}
	toks := frontendTokenize(scan[start:limit])
	if len(toks) == 0 || toks[0].kind != frontendTokIdent || (toks[0].text != "as" && toks[0].text != "satisfies") {
		return pos, false
	}
	openMap, _ := frontendBracketMaps(toks)
	boundary := len(toks)
	angleDepth := 0
scanBoundary:
	for i := 0; i < len(toks); {
		if c, ok := openMap[i]; ok && c < len(toks) {
			i = c + 1
			continue
		}
		t := toks[i]
		if t.kind == frontendTokPunct {
			switch t.text {
			case "<":
				if i > 0 {
					prev := toks[i-1]
					if prev.kind == frontendTokIdent || prev.text == ">" || prev.text == ")" || prev.text == "]" {
						angleDepth++
						i++
						continue
					}
				}
			case ">":
				if angleDepth > 0 {
					angleDepth--
					i++
					continue
				}
			case ">>>":
				if angleDepth >= 3 {
					angleDepth -= 3
					i++
					continue
				}
			case "+", ",", ";", ")", "]", "}":
				if angleDepth == 0 {
					boundary = i
					break scanBoundary
				}
			}
		}
		i++
	}
	if boundary <= 1 {
		return pos, false
	}
	var assertions []int
	for i := 0; i < boundary; {
		if c, ok := openMap[i]; ok && c < boundary {
			i = c + 1
			continue
		}
		if toks[i].kind == frontendTokIdent && (toks[i].text == "as" || toks[i].text == "satisfies") {
			assertions = append(assertions, i)
		}
		i++
	}
	if len(assertions) == 0 || assertions[0] != 0 {
		return pos, false
	}
	for k, idx := range assertions {
		end := boundary - 1
		if k+1 < len(assertions) {
			end = assertions[k+1] - 1
		}
		if !frontendValidTypeAssertionSuffix(toks, openMap, idx+1, end) {
			return pos, false
		}
	}
	if boundary < len(toks) {
		return start + toks[boundary].start, true
	}
	return limit, true
}

type frontendPlusParseResult struct {
	patterns []string
	end      int
	plus     int
	ok       bool
}

func frontendConcatPlusPatterns(left, right []string) []string {
	if len(left) == 0 {
		return right
	}
	if len(right) == 0 {
		return left
	}
	if len(left)*len(right) > 32 {
		out := make([]string, len(left))
		for i, l := range left {
			out[i] = l + "*"
		}
		return out
	}
	out := make([]string, 0, len(left)*len(right))
	for _, l := range left {
		for _, r := range right {
			out = append(out, l+r)
		}
	}
	return out
}

func (a *frontendDynamicAnalyzer) frontendPlusOperandPatterns(raw string, usePos int) []string {
	choices := a.narrowedChoices(raw, usePos)
	if len(choices) > 0 {
		out := make([]string, 0, len(choices))
		for _, choice := range choices {
			out = append(out, frontendEncodePatternLiteral(choice))
		}
		return out
	}
	return []string{"*"}
}

func (a *frontendDynamicAnalyzer) frontendParsePlusOperand(scan string, base, pos, limit int) ([]string, int, int, bool) {
	i := frontendSkipPlusTrivia(scan, pos, limit)
	if i >= limit {
		return nil, pos, 0, false
	}
	c := scan[i]
	if c == '\'' || c == '"' {
		if frontendQuoteCanStartLiteral(scan, i) {
			val, next, ok := frontendDecodedQuotedLiteralAt(scan, i)
			if ok && next <= limit {
				if assertedEnd, ok := frontendSkipPlusOperandAssertions(scan, next, limit); ok {
					next = assertedEnd
				}
				return []string{frontendEncodePatternLiteral(val)}, next, 0, true
			}
		}
		return nil, pos, 0, false
	}
	if c == '`' {
		next := frontendSkipTemplateSource(scan, i)
		if next <= i || next > limit {
			return nil, pos, 0, false
		}
		raw := scan[i+1 : next-1]
		if len(scantext.TemplateInterpolationRanges(raw)) == 0 {
			if assertedEnd, ok := frontendSkipPlusOperandAssertions(scan, next, limit); ok {
				next = assertedEnd
			}
			return []string{frontendEncodePatternLiteral(scantext.DecodeTemplateText(raw))}, next, 0, true
		}
		return []string{"*"}, next, 0, true
	}
	if c == '(' {
		closePos := frontendFindMatchingParen(scan, i)
		if closePos < 0 || closePos >= limit {
			return nil, pos, 0, false
		}
		innerLimit := closePos
		if typeEnd, ok := frontendPlusStripTypeAssertion(scan, i+1, closePos); ok {
			innerLimit = typeEnd
		}
		inner := a.frontendParsePlusChain(scan, base, i+1, innerLimit)
		if inner.ok && frontendSkipPlusTrivia(scan, inner.end, innerLimit) == innerLimit {
			return inner.patterns, closePos + 1, inner.plus, true
		}
		raw := strings.TrimSpace(scan[i : closePos+1])
		if raw == "" {
			return nil, pos, 0, false
		}
		return a.frontendPlusOperandPatterns(raw, base+i), closePos + 1, 0, true
	}
	operandStart := i
	depth := 0
	for i < limit {
		ch := scan[i]
		if ch == '\'' || ch == '"' {
			if frontendQuoteCanStartLiteral(scan, i) {
				if _, next, ok := frontendLiteralValueAt(scan, i); ok {
					i = next
					continue
				}
			}
			i++
			continue
		}
		if ch == '`' {
			if next := frontendSkipTemplateSource(scan, i); next > i {
				i = next
				continue
			}
		}
		if ch == '/' && i+1 < limit {
			if scan[i+1] == '/' {
				i += 2
				for i < limit && scan[i] != '\n' && scan[i] != '\r' {
					i++
				}
				continue
			}
			if scan[i+1] == '*' {
				i += 2
				for i+1 < limit && (scan[i] != '*' || scan[i+1] != '/') {
					i++
				}
				if i+1 < limit {
					i += 2
				}
				continue
			}
			if frontendRegexStartsAt(scan, i) {
				if next := frontendSkipRegexSource(scan, i); next > i+1 && next <= limit {
					i = next
					continue
				}
			}
		}
		switch ch {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth == 0 {
				goto operandDone
			}
			depth--
		case '?':
			if depth == 0 {
				if i+1 < limit && (scan[i+1] == '.' || scan[i+1] == '?') {
					i += 2
					continue
				}
				// A top-level conditional has lower precedence than `+`:
				// the concatenation chain ends here.
				goto operandDone
			}
		case ':':
			if depth == 0 {
				goto operandDone
			}
		case '+':
			if depth == 0 {
				if i+1 < limit && (scan[i+1] == '+' || scan[i+1] == '=') {
					i++
					continue
				}
				if i > operandStart && scan[i-1] == '+' {
					i++
					continue
				}
				goto operandDone
			}
		case ',', ';', '\n', '\r':
			if depth == 0 {
				goto operandDone
			}
		}
		i++
	}
operandDone:
	raw := strings.TrimSpace(scan[operandStart:i])
	if raw == "" {
		return nil, pos, 0, false
	}
	return a.frontendPlusOperandPatterns(raw, base+operandStart), i, 0, true
}

func (a *frontendDynamicAnalyzer) frontendParsePlusChain(scan string, base, start, limit int) frontendPlusParseResult {
	pos := frontendSkipPlusTrivia(scan, start, limit)
	if pos >= limit {
		return frontendPlusParseResult{}
	}
	patterns, end, plus, ok := a.frontendParsePlusOperand(scan, base, pos, limit)
	if !ok {
		return frontendPlusParseResult{}
	}
	for {
		p := frontendSkipPlusTrivia(scan, end, limit)
		if p >= limit || scan[p] != '+' {
			break
		}
		if p+1 < limit && (scan[p+1] == '+' || scan[p+1] == '=') {
			break
		}
		if p > 0 && scan[p-1] == '+' {
			break
		}
		nextPatterns, nextEnd, nextPlus, ok := a.frontendParsePlusOperand(scan, base, p+1, limit)
		if !ok {
			break
		}
		patterns = frontendConcatPlusPatterns(patterns, nextPatterns)
		plus += 1 + nextPlus
		end = nextEnd
	}
	if next := frontendSkipPlusTrivia(scan, end, limit); next < limit && scan[next] == '?' &&
		!(next+1 < limit && (scan[next+1] == '.' || scan[next+1] == '?')) {
		// `"prefix." + value ? "a" : "b"` is a conditional whose branches
		// are the call result; the concatenation only builds the condition.
		return frontendPlusParseResult{}
	}
	return frontendPlusParseResult{patterns: patterns, end: end, plus: plus, ok: true}
}

// plusKeyPatterns recognizes bounded additive key expressions such as
// "views.report." + period, (("views." + "grouped.") + period), or
// "views." + section + ".title". Each static string literal part is kept;
// dynamic operands become `*`. Parenthesized static operands/groupings and
// parenthesized dynamic operands participate in the same additive chain. Fully
// static concat results are emitted as exact dynamic patterns; chains must
// include at least one `+`.
func (a *frontendDynamicAnalyzer) plusKeyPatterns(scan string, base int, literals []frontendLiteral) []frontendDynamicKeyMatcher {
	var out []frontendDynamicKeyMatcher
	for _, lit := range literals {
		start := frontendPlusCandidateStart(scan, lit.start)
		res := a.frontendParsePlusChain(scan, base, start, len(scan))
		if !res.ok || res.plus == 0 {
			continue
		}
		for _, rawPattern := range res.patterns {
			if rawPattern == "" {
				continue
			}
			if !strings.Contains(rawPattern, "*") {
				// Fully static concat result: still a dynamic reference pattern.
				if pat, ok := newFrontendDynamicKeyMatcher([]string{rawPattern}, base+start); ok {
					out = append(out, pat)
				}
				continue
			}
			if pat, ok := newFrontendDynamicKeyMatcher(splitFrontendKeyPatternParts(rawPattern), base+start); ok {
				out = append(out, pat)
			}
		}
	}
	return out
}

// frontendVueStartsWithBlockTag reports whether the first significant SFC
// content (after optional BOM/whitespace/HTML comments) is a top-level block
// tag such as <template>, <script>, <style>, or a custom block. It avoids
// treating JS lines containing comparisons/JSX/template-like strings in bare
// .vue compatibility snippets as SFC blocks.
func frontendVueStartsWithBlockTag(text string) bool {
	s := strings.TrimPrefix(text, "\ufeff")
	i := 0
	for {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\r' || s[i] == '\n') {
			i++
		}
		if i+3 < len(s) && strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				return false
			}
			i = i + 4 + end + 3
			continue
		}
		break
	}
	if i+1 >= len(s) || s[i] != '<' {
		return false
	}
	c := s[i+1]
	if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
		return false
	}
	j := i + 2
	for j < len(s) {
		c = s[j]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' {
			j++
			continue
		}
		break
	}
	if j >= len(s) {
		return false
	}
	switch s[j] {
	case ' ', '\t', '\r', '\n', '>', '/':
		return true
	}
	return false
}

type frontendVueExprRange struct {
	start      int
	end        int
	directive  string
	scopeStart int
	scopeEnd   int
}

// frontendVueSourceParts uses the parser-backed Vue splitter to separate
// executable script contents and template expression ranges (bound attributes
// and mustaches) from template prose, HTML comments, <pre>/<code> samples and
// v-pre subtrees. It returns:
//   - exprRanges: template expression byte ranges sorted by start;
//   - scripts: script content ranges with setup flags;
//   - attrs: static template attribute values (for exact known-key metadata
//     such as I18nT keypath="..."/data-key="...", never prose);
//   - analyzerText: scripts only (other bytes blanked, offsets preserved);
//   - usageText: scripts + template expressions only (for static identifier /
//     key-call matching without treating prose or code samples as code).
func frontendVueSourceParts(text string) (exprs []frontendVueExprRange, scripts []frontendVueScriptRange, attrs []frontendLiteral, analyzerText, usageText string) {
	if !frontendVueStartsWithBlockTag(text) {
		// Compatibility for script-only/plain .vue snippets that omit SFC
		// block wrappers: treat the whole file as script code. Checked before
		// SplitVue so JS strings/comparisons/JSX containing tag-like text
		// cannot make a bare snippet look like an SFC.
		return nil, []frontendVueScriptRange{{start: 0, end: len(text)}}, nil, text, text
	}
	sfc := jsparse.SplitVue(text)
	if !sfc.HasTemplate && len(sfc.Scripts) == 0 {
		// Top-level SFC block tag(s) present but none executable (style/i18n/
		// custom-block-only files): no script/template usage to scan.
		return nil, nil, nil, "", ""
	}
	var keepScripts [][2]int
	for _, sc := range sfc.Scripts {
		start, end := sc.Start, sc.Start+len(sc.Content)
		if start < 0 || end < start || end > len(text) {
			continue
		}
		scripts = append(scripts, frontendVueScriptRange{
			start: start, end: end, setup: sc.Setup,
			jsx: sc.Lang == jsparse.LangJSX || sc.Lang == jsparse.LangTSX,
		})
		keepScripts = append(keepScripts, [2]int{start, end})
	}
	for _, ex := range sfc.Exprs {
		start, end := ex.Start, ex.Start+len(ex.Expr)
		if start < 0 || end <= start || end > len(text) {
			continue
		}
		exprs = append(exprs, frontendVueExprRange{
			start: start, end: end, directive: ex.Directive,
			scopeStart: ex.ScopeStart, scopeEnd: ex.ScopeEnd,
		})
	}
	for _, a := range sfc.Attrs {
		if a.Start < 0 || a.End <= a.Start || a.End > len(text) || a.Value == "" {
			continue
		}
		attrs = append(attrs, frontendLiteral{start: a.Start, end: a.End, value: a.Value})
	}
	sort.Slice(exprs, func(i, j int) bool {
		if exprs[i].start == exprs[j].start {
			return exprs[i].end < exprs[j].end
		}
		return exprs[i].start < exprs[j].start
	})
	filteredExprs := exprs[:0]
	for _, r := range exprs {
		if len(filteredExprs) > 0 && r.start < filteredExprs[len(filteredExprs)-1].end {
			if r.end > filteredExprs[len(filteredExprs)-1].end {
				filteredExprs[len(filteredExprs)-1].end = r.end
			}
			if filteredExprs[len(filteredExprs)-1].directive == "" {
				filteredExprs[len(filteredExprs)-1].directive = r.directive
			}
			if r.scopeEnd > 0 {
				prev := &filteredExprs[len(filteredExprs)-1]
				if prev.scopeStart == 0 || (r.scopeStart > 0 && r.scopeStart < prev.scopeStart) {
					prev.scopeStart = r.scopeStart
				}
				if r.scopeEnd > prev.scopeEnd {
					prev.scopeEnd = r.scopeEnd
				}
			}
			continue
		}
		filteredExprs = append(filteredExprs, r)
	}
	exprs = filteredExprs
	analysisOut := []byte(text)
	for k := range analysisOut {
		if analysisOut[k] != '\n' && analysisOut[k] != '\r' {
			analysisOut[k] = ' '
		}
	}
	for _, r := range keepScripts {
		copy(analysisOut[r[0]:r[1]], text[r[0]:r[1]])
	}
	usageOut := []byte(text)
	for k := range usageOut {
		if usageOut[k] != '\n' && usageOut[k] != '\r' {
			// Use ';' rather than spaces in the static-scan view so tokens in
			// separate template expressions/scripts cannot be joined across
			// masked template prose into a false t("key")/messageKeys["key"].
			usageOut[k] = ';'
		}
	}
	for _, r := range keepScripts {
		copy(usageOut[r[0]:r[1]], text[r[0]:r[1]])
	}
	for _, r := range exprs {
		copy(usageOut[r.start:r.end], text[r.start:r.end])
	}
	return exprs, scripts, attrs, string(analysisOut), string(usageOut)
}

type frontendTargetScope struct {
	summary  string
	included map[string]bool
}

// frontendTargetCategory classifies codegen targets that back frontend source
// languages: web targets for TS/JS/Vue sources and swift targets for Swift
// sources. Other targets (go, python, apple_strings resources, ...) do not
// validate frontend scanner references.
func frontendTargetCategory(language string) string {
	return codegen.FrontendCategory(language)
}

// describeFrontendTarget renders a concise target label including its message
// filters for exclusion violations.
func describeFrontendTarget(target CodegenTarget, opts CodegenOptions) string {
	lang := strings.ToLower(strings.TrimSpace(target.Language))
	parts := make([]string, 0, 5)
	if scope := strings.TrimSpace(opts.MessageScope); scope != "" {
		parts = append(parts, "message_scope="+scope)
	}
	if opts.ExcludeShared {
		parts = append(parts, "exclude_shared=true")
	}
	if ns := strings.TrimSpace(opts.MessageNamespace); ns != "" {
		parts = append(parts, "message_namespace="+ns)
	}
	if keys := strings.TrimSpace(opts.MessageKeys); keys != "" {
		parts = append(parts, "message_keys="+keys)
	}
	label := lang
	if out := strings.TrimSpace(target.Output); out != "" {
		label += " " + out
	}
	if len(parts) > 0 {
		label += " [" + strings.Join(parts, ", ") + "]"
	}
	return label
}

// frontendTargetScopes computes the message tags included by each configured
// web/swift codegen target. When a category has configured targets, frontend
// references to visible messages not included by any target in that category
// are reported as violations (for example a shared-scope message excluded by
// every web target via exclude_shared).
func (m *Manager) frontendTargetScopes(doc Manifest) (web, swift []frontendTargetScope, violations []string) {
	for _, target := range m.CodegenTargets {
		category := frontendTargetCategory(target.Language)
		if category == "" {
			continue
		}
		opts := codegenOptionsFromTarget(target)
		resolvedKeys, err := m.effectiveMessageKeys(opts)
		if err != nil {
			// Codegen freshness in Check reports this invalid target filter;
			// skip the target here to avoid a duplicate violation.
			continue
		}
		opts.MessageKeys = resolvedKeys
		filtered, err := filterMessagesForOptions(doc.Messages, opts)
		if err != nil {
			continue
		}
		included := make(map[string]bool, len(filtered))
		for _, msg := range filtered {
			included[msg.Tag] = true
		}
		scope := frontendTargetScope{
			summary:  describeFrontendTarget(target, opts),
			included: included,
		}
		if category == "swift" {
			swift = append(swift, scope)
		} else {
			web = append(web, scope)
		}
	}
	return web, swift, violations
}

func unavailableFrontendMessage(doc Manifest, tag, reference, refKind, category string, targets []frontendTargetScope) string {
	var msg ManifestMessage
	for _, candidate := range doc.Messages {
		if candidate.Tag == tag {
			msg = candidate
			break
		}
	}
	targetLabels := make([]string, 0, len(targets))
	for _, target := range targets {
		targetLabels = append(targetLabels, target.summary)
	}
	prefix := "frontend"
	if category == "swift" {
		prefix = "swift"
	}
	detail := ""
	if msg.Key != "" {
		detail += fmt.Sprintf(", key %q", msg.Key)
	}
	scope := msg.Scope
	if scope == "" {
		scope = "unset"
	}
	return fmt.Sprintf("%s message %s %q (tag %s%s, scope %s) is not included in any configured %s target (%s); adjust target filters (message_scope/message_namespace/message_keys/exclude_shared) or stop referencing it",
		prefix, refKind, reference, tag, detail, scope, category, strings.Join(targetLabels, "; "))
}

// scanFrontendUsages scans configured frontend source directories (TS/JS/TSX/
// Vue) for generated frontend identifiers (`EN_<UNID>_<slug>`) and semantic
// key lookups (`messageKeys["key"]`, `t("key")`, `te("key")`, `i18n.t("key")`).
// Comments and ordinary string literals are masked before identifier matching
// so constant names such as UI_MOCK_SCENARIOS or text in comments do not cause
// false positives. Matching identifiers/keys mark tags used for unused_entries;
// unknown ones are fail-closed violations. In addition, exact known semantic
// keys appearing as ordinary string literals (view/prop metadata resolved
// dynamically through t(variable)) are counted as dynamic usages and mark the
// tag used without generating violations for unknown dotted strings. Missing
// configured source directories are violations. Ignore markers (`ai18n-ignore`
// line, `ai18n-ignore-file` file) and ignore rules are honored.
func (m *Manager) scanFrontendUsages(doc Manifest) (frontendScanResult, error) {
	result := frontendScanResult{
		used:             map[string]bool{},
		usedByLanguage:   map[string]map[string]bool{},
		usagesByLanguage: map[string]int{},
	}
	used := result.used
	var violations []string
	webScopes, swiftScopes, scopeViolations := m.frontendTargetScopes(doc)
	violations = append(violations, scopeViolations...)
	usages := 0
	dynamicUsages := 0
	markUsed := func(lang, tag string) {
		used[tag] = true
		if lang == "" {
			return
		}
		if result.usedByLanguage[lang] == nil {
			result.usedByLanguage[lang] = map[string]bool{}
		}
		result.usedByLanguage[lang][tag] = true
	}
	countUsage := func(lang string) {
		usages++
		if lang != "" {
			result.usagesByLanguage[lang]++
		}
	}
	if len(m.FrontendSourceDirs) == 0 {
		return result, nil
	}
	identToTag := map[string]string{}
	keyToTag := map[string]string{}
	visibleTags := map[string]bool{}
	for _, msg := range doc.Messages {
		if !messageVisibleToFrontend(msg.Scope) {
			continue
		}
		identToTag[frontendIdentifier(doc, msg, m.KeyMaxLength)] = msg.Tag
		if msg.Key != "" {
			keyToTag[msg.Key] = msg.Tag
		}
		visibleTags[msg.Tag] = true
	}
	allowedForCategory := func(scopes []frontendTargetScope) (map[string]bool, bool) {
		if len(scopes) == 0 {
			return visibleTags, false
		}
		allowed := make(map[string]bool, len(visibleTags))
		for tag := range visibleTags {
			for _, scope := range scopes {
				if scope.included[tag] {
					allowed[tag] = true
					break
				}
			}
		}
		return allowed, true
	}
	webAllowed, webScoped := allowedForCategory(webScopes)
	swiftAllowed, swiftScoped := allowedForCategory(swiftScopes)
	skipOutputs := m.generatedOutputPaths()
	ignore := newIgnoreMatcher(m.Root, m.Ignore)
	seenFiles := map[string]bool{}
	var files []string
	for _, rawDir := range m.FrontendSourceDirs {
		base := strings.TrimSpace(rawDir)
		if base == "" {
			continue
		}
		dir := m.resolve(base)
		info, err := os.Stat(dir)
		if err != nil {
			violations = append(violations, fmt.Sprintf("frontend_source_dirs entry %q: %v", base, err))
			continue
		}
		if !info.IsDir() {
			violations = append(violations, fmt.Sprintf("frontend_source_dirs entry %q is not a directory", base))
			continue
		}
		if err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry == nil {
				return nil
			}
			if entry.IsDir() {
				if path != dir && (m.skipFrontendDir(entry.Name()) || ignore.ignored(path, true)) {
					return filepath.SkipDir
				}
				return nil
			}
			if !frontendSourceFile(path) || skipOutputs[filepath.Clean(path)] || m.matchesGeneratedFilePattern(path) || ignore.ignored(path, false) {
				return nil
			}
			if !seenFiles[path] {
				seenFiles[path] = true
				files = append(files, path)
			}
			return nil
		}); err != nil {
			violations = append(violations, fmt.Sprintf("frontend_source_dirs entry %q: %v", base, err))
		}
	}
	sort.Strings(files)
	callKeyPattern := m.frontendCallKeyPattern()
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			result.violations = violations
			result.usages = usages
			result.dynamicUsages = dynamicUsages
			return result, err
		}
		text := string(raw)
		if strings.Contains(text, "ai18n-ignore-file") {
			continue
		}
		rel, err := filepath.Rel(m.Root, path)
		if err != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)
		lines := strings.Split(text, "\n")
		ignoreNext := false
		ignoredLine := map[int]bool{}
		for i, line := range lines {
			hasMarker := strings.Contains(line, "ai18n-ignore")
			if ignoreNext || hasMarker {
				ignoredLine[i+1] = true
				ignoreNext = hasMarker
				continue
			}
			ignoreNext = false
		}
		lineAtOffset := func(text string, offset int) int {
			if offset < 0 {
				return 1
			}
			if offset > len(text) {
				offset = len(text)
			}
			return strings.Count(text[:offset], "\n") + 1
		}
		seenViolation := map[string]bool{}
		addViolation := func(line int, msg string) {
			key := fmt.Sprintf("%d:%s", line, msg)
			if !seenViolation[key] {
				seenViolation[key] = true
				violations = append(violations, fmt.Sprintf("%s:%d %s", rel, line, msg))
			}
		}
		pathLower := strings.ToLower(path)
		isVue := strings.HasSuffix(pathLower, ".vue")
		ext := filepath.Ext(pathLower)
		isJSLike := ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" || ext == ".mjs" || ext == ".cjs"
		regexMode := frontendRegexAllowStatement
		if ext == ".ts" {
			regexMode |= frontendRegexAllowLoose
		}
		var analyzerText string
		var vueScripts []frontendVueScriptRange
		var exprRanges []frontendVueExprRange
		var templateAttrs []frontendLiteral
		var rawTemplateLiterals []frontendLiteral
		var literals []frontendLiteral
		usageText := text
		if isVue {
			exprRanges, vueScripts, templateAttrs, analyzerText, usageText = frontendVueSourceParts(text)
			literals = append(literals, templateAttrs...)
			for _, expr := range exprRanges {
				for _, lit := range frontendStringLiteralsExpr(text[expr.start:expr.end]) {
					lit.start += expr.start
					lit.end += expr.start
					literals = append(literals, lit)
				}
			}
			for _, sc := range vueScripts {
				for _, lit := range frontendStringLiteralsExpr(text[sc.start:sc.end]) {
					lit.start += sc.start
					lit.end += sc.start
					literals = append(literals, lit)
				}
			}
		} else {
			analyzerText = text
			if isJSLike {
				literals = frontendStringLiteralsContext(text, true, regexMode)
			} else {
				literals = frontendStringLiterals(text)
			}
			rawTemplateLiterals = literals
		}
		codeMask, noComments := maskFrontendSource(usageText)
		lang := frontendLanguage(path)
		allowed := webAllowed
		scopedTargets := webScopes
		category := "web"
		if lang == "swift" {
			allowed = swiftAllowed
			scopedTargets = swiftScopes
			category = "swift"
		}
		_ = webScoped
		_ = swiftScoped
		var staticSpans [][2]int
		for _, loc := range frontendIdentPattern.FindAllStringIndex(codeMask, -1) {
			ident := codeMask[loc[0]:loc[1]]
			line := lineAtOffset(codeMask, loc[0])
			if ignoredLine[line] {
				continue
			}
			if tag, ok := identToTag[ident]; ok {
				countUsage(lang)
				if allowed[tag] {
					markUsed(lang, tag)
				} else {
					addViolation(line, unavailableFrontendMessage(doc, tag, ident, "variable", category, scopedTargets))
				}
				continue
			}
			if frontendUnknownPattern.MatchString(ident) {
				countUsage(lang)
				addViolation(line, unknownFrontendMessageVariableMessage(doc, ident, m.KeyMaxLength))
			}
		}
		for _, pattern := range []*regexp.Regexp{frontendKeyPattern, callKeyPattern} {
			for _, match := range pattern.FindAllStringSubmatchIndex(noComments, -1) {
				if len(match) < 4 || match[2] < 0 {
					continue
				}
				key := noComments[match[2]:match[3]]
				lineOffset := match[0]
				if pattern == callKeyPattern && callKeyPattern != frontendCallKeyPattern {
					// Custom caller patterns consume a leading boundary byte (which
					// may be a newline); report the line of the key literal itself.
					lineOffset = match[2]
				}
				line := lineAtOffset(noComments, lineOffset)
				if ignoredLine[line] {
					continue
				}
				staticSpans = append(staticSpans, [2]int{match[0], match[1]})
				if tag, ok := keyToTag[key]; ok {
					countUsage(lang)
					if allowed[tag] {
						markUsed(lang, tag)
					} else {
						addViolation(line, unavailableFrontendMessage(doc, tag, key, "key", category, scopedTargets))
					}
					continue
				}
				if pattern == frontendKeyPattern || strings.Contains(key, ".") {
					countUsage(lang)
					addViolation(line, fmt.Sprintf("unknown frontend message key %q", key))
				}
			}
		}
		// Dynamic-key recognition: known semantic keys appearing as exact
		// ordinary string literals (view metadata, component props, route
		// tables, etc.) are marked used. Literals already covered by a static
		// t("key")/messageKeys["key"] match are skipped so counts are not doubled.
		for _, lit := range literals {
			if lit.value == "" {
				continue
			}
			tag, ok := keyToTag[lit.value]
			if !ok {
				continue
			}
			// Catalog definitions such as { "nav.access": "Access" } use
			// semantic keys as object property names; do not treat every
			// property key as a dynamic runtime reference. Ternary branches
			// (cond ? 'a.b' : 'c.d') also have a following colon, so only skip
			// when the previous significant character is an object-literal
			// opening/comma/statement boundary.
			rest := strings.TrimLeft(text[lit.end:], " \t\r\n")
			if strings.HasPrefix(rest, ":") {
				prev := byte(0)
				for i := lit.start - 1; i >= 0; i-- {
					if c := text[i]; c != ' ' && c != '\t' && c != '\r' && c != '\n' {
						prev = c
						break
					}
				}
				if prev == 0 || prev == '{' || prev == ',' || prev == ';' {
					continue
				}
			}
			line := lineAtOffset(text, lit.start)
			if ignoredLine[line] {
				continue
			}
			covered := false
			for _, span := range staticSpans {
				if lit.start >= span[0] && lit.end <= span[1] {
					covered = true
					break
				}
			}
			if covered {
				continue
			}
			if !allowed[tag] {
				continue
			}
			dynamicUsages++
			markUsed(lang, tag)
		}
		dyn := newFrontendDynamicAnalyzer(analyzerText, vueScripts...)
		if isVue {
			for _, sc := range vueScripts {
				if sc.jsx {
					dyn.jsxRanges = append(dyn.jsxRanges, [2]int{sc.start, sc.end})
				}
			}
			dyn.templateDirectiveScopes = frontendVueTemplateDirectiveScopes(text, exprRanges)
			for _, r := range exprRanges {
				exprText := text[r.start:r.end]
				dyn.templateExprs = append(dyn.templateExprs, frontendVueTemplateExprScan{
					start: r.start, end: r.end,
					analyzer: newFrontendDynamicAnalyzer(exprText),
				})
			}
		} else if ext == ".js" || ext == ".jsx" || ext == ".mjs" || ext == ".cjs" || ext == ".tsx" || ext == ".ts" {
			dyn.jsx = true
		}
		var patterns []frontendDynamicKeyMatcher
		if isVue {
			for _, expr := range exprRanges {
				exprText := text[expr.start:expr.end]
				patterns = append(patterns, dyn.templateKeyPatterns(exprText, expr.start, true, 0)...)
				exprLiterals := frontendStringLiteralsExpr(exprText)
				patterns = append(patterns, dyn.plusKeyPatterns(exprText, expr.start, exprLiterals)...)
			}
			for _, sc := range vueScripts {
				scriptText := text[sc.start:sc.end]
				patterns = append(patterns, dyn.templateKeyPatterns(scriptText, sc.start, true, frontendRegexAllowStatement)...)
				scriptLiterals := frontendStringLiteralsExpr(scriptText)
				patterns = append(patterns, dyn.plusKeyPatterns(scriptText, sc.start, scriptLiterals)...)
			}
		} else {
			patterns = append(patterns, dyn.templateKeyPatterns(text, 0, isJSLike, regexMode)...)
			patterns = append(patterns, dyn.plusKeyPatterns(text, 0, rawTemplateLiterals)...)
		}
		seenPatterns := map[string]bool{}
		for _, pat := range patterns {
			patternKey := pat.regex.String()
			if seenPatterns[patternKey] {
				continue
			}
			seenPatterns[patternKey] = true
			line := lineAtOffset(text, pat.start)
			if ignoredLine[line] {
				continue
			}
			for _, msg := range doc.Messages {
				if msg.Key == "" || !messageVisibleToFrontend(msg.Scope) {
					continue
				}
				if !pat.regex.MatchString(msg.Key) {
					continue
				}
				tag := msg.Tag
				if !allowed[tag] {
					continue
				}
				dynamicUsages++
				markUsed(lang, tag)
			}
		}
	}
	result.violations = violations
	result.usages = usages
	result.dynamicUsages = dynamicUsages
	return result, nil
}
