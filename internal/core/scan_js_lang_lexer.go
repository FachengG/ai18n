package core

import (
	"fmt"
	"regexp"
	"strings"
)

func jsSkipJSSpace(source string, i int) int {
	for i < len(source) {
		switch source[i] {
		case ' ', '\t', '\n', '\r':
			i++
		default:
			return i
		}
	}
	return i
}

func jsIsLocaleCodeValue(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return false
	}
	parts := strings.FieldsFunc(v, func(r rune) bool { return r == '-' || r == '_' })
	if len(parts) == 0 || strings.ContainsAny(v, " \t\r\n") {
		return false
	}
	// Reconstruct check so leading/trailing separators or empty segments fail.
	suffixes := strings.Split(strings.ReplaceAll(v, "_", "-"), "-")
	if len(suffixes) != len(parts) {
		return false
	}
	if !jsCommonLocaleCodes[strings.ToLower(suffixes[0])] {
		return false
	}
	for _, seg := range suffixes[1:] {
		if seg == "" {
			return false
		}
		ok := false
		switch {
		case len(seg) == 2 && isASCIILetters(seg):
			ok = true
		case len(seg) == 3 && isASCIIDigits(seg):
			ok = true
		case len(seg) == 4 && isASCIILetters(seg):
			ok = true
		}
		if !ok {
			return false
		}
	}
	return true
}

func isASCIILetters(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return len(s) > 0
}

func isASCIIDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

// jsChainIsLanguageRelated reports whether an identifier chain contains a
// language-ish word token (lang/language/locale, case-insensitive) split by
// dots, optional chaining, underscores, hyphens or camelCase boundaries.
func jsChainIsLanguageRelated(chain string) bool {
	for _, segment := range strings.Split(chain, ".") {
		segment = strings.TrimSpace(segment)
		segment = strings.TrimSuffix(segment, "?")
		if segment == "" {
			continue
		}
		if jsIdentifierHasLanguageToken(segment) {
			return true
		}
	}
	return false
}

func jsIdentifierHasLanguageToken(ident string) bool {
	if len(ident) == 1 && ident[0] >= 'a' && ident[0] <= 'z' {
		return true
	}
	tokens := jsSplitIdentifierTokens(ident)
	for _, token := range tokens {
		switch strings.ToLower(token) {
		case "lang", "language", "languages", "locale", "locales":
			return true
		}
	}
	return false
}

func jsSplitIdentifierTokens(ident string) []string {
	var out []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			out = append(out, b.String())
			b.Reset()
		}
	}
	var prev rune
	for _, r := range ident {
		if r == '_' || r == '-' {
			flush()
			prev = 0
			continue
		}
		if prev != 0 && ((r >= 'A' && r <= 'Z') && (prev >= 'a' && prev <= 'z' || prev >= '0' && prev <= '9')) {
			flush()
		}
		b.WriteRune(r)
		prev = r
	}
	flush()
	return out
}

func looksLikeJSTechnicalLiteral(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return true
	}
	if jsIsLocaleCodeValue(v) {
		return true
	}
	if !strings.ContainsAny(v, " \t\r\n") && jsDottedKeyPattern.MatchString(v) {
		return true
	}
	return false
}

// looksLikeJSCSSStyling reports whether a literal looks like a CSS
// declaration (`font-weight: 600`) or a lowercase kebab/snake class token
// (`btn-primary`, `bg-red`) rather than user-facing copy.
// looksLikeJSInterpolatedCSSClassTemplate reports whether an interpolated
// template literal looks like a lowercase kebab/snake CSS class template such
// as `btn-${size}` rather than user copy with a placeholder.
func looksLikeJSInterpolatedCSSClassTemplate(value string) bool {
	if len(jsTemplateInterpolationRanges(value)) == 0 {
		return false
	}
	static := jsTemplateStaticTextRaw(value)
	tokens := strings.Fields(static)
	if len(tokens) == 0 {
		return false
	}
	hasSeparator := false
	hasCSSAffix := false
	for _, token := range tokens {
		for _, r := range token {
			if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
				return false
			}
		}
		if strings.ContainsAny(token, "-_") {
			hasSeparator = true
		}
		segs := strings.FieldsFunc(token, func(r rune) bool { return r == '-' || r == '_' })
		for _, seg := range segs {
			if jsCSSClassPrefixes[seg] || jsCSSClassSuffixes[seg] || isASCIIDigits(seg) {
				hasCSSAffix = true
			}
		}
	}
	return hasSeparator && hasCSSAffix
}

var jsSimplePlaceholderIdent = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// jsTemplateInterpolationRanges returns the content ranges of real (unescaped)
// ${...} interpolations inside a template literal's raw content, using the
// string/comment/regex/template-aware brace scanner.
func jsTemplateInterpolationRanges(value string) [][2]int {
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
			closePos := jsSkipBraceExpression(value, i+1)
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

// jsUnescapeTemplateText resolves common template-literal escape sequences for
// catalog samples and suggestion text.
func jsUnescapeTemplateText(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] == '\\' && i+1 < len(raw) {
			switch raw[i+1] {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(raw[i+1])
			}
			i += 2
			continue
		}
		b.WriteByte(raw[i])
		i++
	}
	return b.String()
}

// jsInterpolatedCatalogTemplate converts an interpolated template literal's raw
// content into a catalog source sample with {placeholder} tokens and matching
// JS t(key, params) argument pairs. Simple identifier interpolations keep their
// name (for example ${count} -> {count}); complex expressions use value/value2,
// reserving simple identifier names first so they always keep their own name.
// Duplicate expressions reuse the same placeholder.
func jsInterpolatedCatalogTemplate(value string) (sourceSample string, placeholders []string, params []string) {
	ranges := jsTemplateInterpolationRanges(value)
	exprs := make([]string, 0, len(ranges))
	for _, r := range ranges {
		exprs = append(exprs, strings.TrimSpace(value[r[0]:r[1]]))
	}
	reserved := map[string]bool{}
	for _, expr := range exprs {
		if jsSimplePlaceholderIdent.MatchString(expr) {
			reserved[expr] = true
		}
	}
	used := map[string]bool{}
	for name := range reserved {
		used[name] = true
	}
	exprName := map[string]string{}
	seenName := map[string]bool{}
	fallbackIdx := 1
	for _, expr := range exprs {
		name, ok := exprName[expr]
		if !ok {
			if jsSimplePlaceholderIdent.MatchString(expr) {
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
		if !seenName[name] {
			seenName[name] = true
			placeholders = append(placeholders, name)
			params = append(params, fmt.Sprintf("%s: %s", name, expr))
		}
	}
	var b strings.Builder
	prev := 0
	for i, r := range ranges {
		b.WriteString(jsUnescapeTemplateText(value[prev : r[0]-2]))
		b.WriteString("{" + exprName[exprs[i]] + "}")
		prev = r[1] + 1
	}
	b.WriteString(jsUnescapeTemplateText(value[prev:]))
	return b.String(), placeholders, params
}

// jsTemplateStaticTextRaw removes ${...} interpolations from a template
// literal without collapsing whitespace, used by CSS class-template heuristics.
func jsTemplateStaticTextRaw(value string) string {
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
			closePos := jsSkipBraceExpression(value, i+1)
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

var jsCSSPropertyNames = map[string]bool{
	"color": true, "background": true, "margin": true, "padding": true, "border": true,
	"font": true, "width": true, "height": true, "display": true, "position": true,
	"top": true, "left": true, "right": true, "bottom": true, "flex": true, "gap": true,
	"opacity": true, "overflow": true, "cursor": true, "transform": true, "transition": true,
	"content": true, "visibility": true, "direction": true, "filter": true, "outline": true,
	"resize": true, "float": true, "clear": true, "zoom": true, "order": true, "aspect-ratio": true,
}

var jsCSSClassPrefixes = map[string]bool{
	"btn": true, "bg": true, "text": true, "font": true, "border": true, "rounded": true,
	"shadow": true, "flex": true, "grid": true, "gap": true, "p": true, "px": true, "py": true,
	"pt": true, "pb": true, "pl": true, "pr": true, "m": true, "mx": true, "my": true,
	"mt": true, "mb": true, "ml": true, "mr": true, "w": true, "h": true, "min": true, "max": true,
	"inline": true, "block": true, "hidden": true, "absolute": true, "relative": true, "fixed": true,
	"sticky": true, "z": true, "opacity": true, "cursor": true, "overflow": true, "transition": true,
	"transform": true, "scale": true, "rotate": true, "translate": true, "outline": true, "ring": true,
	"divide": true, "space": true, "leading": true, "tracking": true, "whitespace": true, "break": true,
	"truncate": true, "uppercase": true, "lowercase": true, "capitalize": true, "underline": true,
	"line": true, "list": true, "placeholder": true, "caret": true, "accent": true, "fill": true,
	"stroke": true, "object": true, "aspect": true, "columns": true, "order": true, "self": true,
	"justify": true, "items": true, "content": true, "basis": true, "grow": true, "shrink": true,
	"top": true, "right": true, "bottom": true, "left": true, "inset": true, "float": true,
	"clear": true, "visible": true, "invisible": true, "static": true, "table": true, "isolate": true,
	"snap": true, "touch": true, "select": true, "resize": true, "appearance": true, "col": true,
	"row": true, "place": true, "auto": true,
}

var jsCSSClassSuffixes = map[string]bool{
	"primary": true, "secondary": true, "success": true, "danger": true, "warning": true, "info": true,
	"light": true, "dark": true, "hover": true, "focus": true, "active": true, "disabled": true,
	"checked": true, "sm": true, "md": true, "lg": true, "xl": true, "xs": true, "red": true,
	"blue": true, "green": true, "yellow": true, "orange": true, "purple": true, "pink": true,
	"indigo": true, "teal": true, "cyan": true, "lime": true, "amber": true, "emerald": true,
	"rose": true, "fuchsia": true, "violet": true, "sky": true, "gray": true, "slate": true,
	"zinc": true, "neutral": true, "stone": true, "white": true, "black": true, "transparent": true,
	"auto": true, "none": true, "full": true, "screen": true, "center": true, "solid": true,
	"dashed": true, "dotted": true, "double": true, "bold": true, "semibold": true, "medium": true,
	"normal": true, "italic": true, "mono": true, "sans": true, "serif": true, "wrap": true,
	"nowrap": true, "ellipsis": true, "clip": true, "scroll": true, "pointer": true, "default": true,
	"move": true, "wait": true, "help": true, "between": true, "around": true, "evenly": true,
	"stretch": true, "baseline": true, "first": true, "last": true, "reverse": true, "cover": true,
	"contain": true, "repeat": true, "local": true, "middle": true,
}

// looksLikeJSCSSStyling reports whether a literal looks like a CSS declaration
// (`font-weight: 600`, `color: red`) or a CSS-like class token
// (`btn-primary`, `bg-red`, `text-red-500`, `foo_bar`) rather than user-facing
// copy.
func looksLikeJSCSSStyling(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return true
	}
	if jsIsCSSDeclaration(v) {
		return true
	}
	return looksLikeJSCSSClassToken(v)
}

var jsBEMClassPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*(?:__|--)[a-z0-9_-]+$`)

func looksLikeJSCSSClassToken(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" || strings.ContainsAny(v, " \t\r\n") {
		return false
	}
	if strings.Contains(v, "__") || strings.Contains(v, "--") {
		return jsBEMClassPattern.MatchString(v)
	}
	if strings.ContainsAny(v, "_") {
		return jsKebabClassPattern.MatchString(v)
	}
	if !strings.Contains(v, "-") || !jsKebabClassPattern.MatchString(v) {
		return false
	}
	segs := strings.Split(v, "-")
	if len(segs) == 0 {
		return false
	}
	if jsCSSClassPrefixes[segs[0]] || jsCSSClassSuffixes[segs[0]] {
		return true
	}
	last := segs[len(segs)-1]
	return jsCSSClassSuffixes[last] || isASCIIDigits(last)
}

func jsIsCSSDeclaration(value string) bool {
	idx := strings.IndexByte(value, ':')
	if idx <= 0 {
		return false
	}
	property := strings.TrimSpace(value[:idx])
	rest := strings.TrimSpace(value[idx+1:])
	if property == "" || rest == "" || strings.ContainsAny(rest, "{}") {
		return false
	}
	for _, r := range property {
		if !((r >= 'a' && r <= 'z') || r == '-') {
			return false
		}
	}
	if !strings.Contains(property, "-") && !jsCSSPropertyNames[property] && !strings.HasPrefix(property, "webkit-") && !strings.HasPrefix(property, "moz-") && !strings.HasPrefix(property, "ms-") {
		return false
	}
	return true
}

func isJSIdentifierStart(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isJSIdentifierByte(c byte) bool {
	return isJSIdentifierStart(c) || (c >= '0' && c <= '9')
}

// jsReadIdentifierChain reads `ident(.ident|?.ident)*` (ignoring whitespace
// around dots) and returns the end offset.
func jsReadIdentifierChain(source string, start int) int {
	n := len(source)
	i := start
	if i >= n || !isJSIdentifierStart(source[i]) {
		return start
	}
	i++
	for i < n && isJSIdentifierByte(source[i]) {
		i++
	}
	for i < n {
		j := i
		for j < n && (source[j] == ' ' || source[j] == '\t') {
			j++
		}
		if j+1 < n && source[j] == '?' && source[j+1] == '.' {
			j++
		}
		if j >= n || source[j] != '.' {
			break
		}
		k := j + 1
		if k >= n || !isJSIdentifierStart(source[k]) {
			break
		}
		k++
		for k < n && isJSIdentifierByte(source[k]) {
			k++
		}
		i = k
	}
	return i
}

// jsParseTemplateLiteral parses a backtick template literal starting at start.
// It returns content offsets, the offset after the closing backtick, and the
// byte ranges of ${...} interpolation expressions (without the delimiters).
func jsParseTemplateLiteral(source string, start int) (contentStart, contentEnd, next int, interps [][2]int, ok bool) {
	n := len(source)
	if start < 0 || start >= n || source[start] != '`' {
		return start, start, start, nil, false
	}
	contentStart = start + 1
	i := start + 1
	for i < n {
		c := source[i]
		if c == '\\' {
			i += 2
			continue
		}
		if c == '`' {
			return contentStart, i, i + 1, interps, true
		}
		if c == '$' && i+1 < n && source[i+1] == '{' {
			closePos := jsSkipBraceExpression(source, i+1)
			if closePos > i+1 && closePos <= n && closePos-1 > i+1 && source[closePos-1] == '}' {
				interps = append(interps, [2]int{i + 2, closePos - 1})
				i = closePos
				continue
			}
			i += 2
			continue
		}
		i++
	}
	return contentStart, n, n, interps, false
}

// jsTemplateStaticText returns template literal content with ${...}
// interpolations removed, used to decide whether static user copy remains.
func jsTemplateStaticText(value string) string {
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
			closePos := jsSkipBraceExpression(value, i+1)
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

// jsStringLiteralAt parses a single/double/backtick string literal starting at
// i. It returns the raw content between quotes (without unescaping), content
// byte offsets, the next offset after the closing quote, and whether a
// template literal contains ${...} interpolation.
func jsStringLiteralAt(source string, i int) (value string, contentStart, contentEnd, next int, interpolated bool) {
	n := len(source)
	if i < 0 || i >= n || (source[i] != '\'' && source[i] != '"' && source[i] != '`') {
		return "", i, i, i, false
	}
	quote := source[i]
	j := i + 1
	contentStart = j
	for j < n {
		if source[j] == '\\' {
			j += 2
			continue
		}
		if quote == '`' && source[j] == '$' && j+1 < n && source[j+1] == '{' {
			interpolated = true
		}
		if source[j] == quote {
			return source[contentStart:j], contentStart, j, j + 1, interpolated
		}
		if quote != '`' && (source[j] == '\n' || source[j] == '\r') {
			return source[contentStart:j], contentStart, j, j, false
		}
		j++
	}
	return source[contentStart:n], contentStart, n, n, interpolated
}

func jsLooksLikeRegexStart(source string, i int) bool {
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
			case "return", "case", "throw", "else", "yield", "await", "typeof", "void", "delete", "in", "of", "do":
				return true
			}
		}
		return false
	}
	return true
}

func jsSkipRegexLiteral(source string, i int) int {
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

func quoteJSForSuggestion(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)
	return `"` + replacer.Replace(value) + `"`
}

// jsGroupingParenStart reports whether '(' at pos begins a grouping expression
// rather than a call argument list.
func jsGroupingParenStart(source string, pos int) bool {
	for j := pos - 1; j >= 0; j-- {
		c := source[j]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			continue
		}
		if isJSIdentifierByte(c) {
			start := j
			for start > 0 && isJSIdentifierByte(source[start-1]) {
				start--
			}
			switch source[start : j+1] {
			case "return", "await", "yield", "typeof", "void", "delete", "throw", "case", "in", "of", "else", "do", "new", "default", "instanceof":
				return true
			}
			return false
		}
		return !(c == ')' || c == ']' || c == '"' || c == '\'' || c == '`')
	}
	return true
}

func jsSkipBraceExpression(source string, openPos int) int {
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
				for i+1 < n && !(source[i] == '*' && source[i+1] == '/') {
					i++
				}
				if i+1 < n {
					i += 2
				}
				continue
			}
		}
		if c == '/' && jsLooksLikeRegexStart(source, i) {
			if next := jsSkipRegexLiteral(source, i); next > i {
				i = next
				continue
			}
		}
		if c == '`' {
			if _, _, next, _, ok := jsParseTemplateLiteral(source, i); ok && next > i {
				i = next
				continue
			}
		}
		if c == '\'' || c == '"' {
			if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i {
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

func maskHTMLCommentsPreserve(text string) string {
	matches := scanHTMLComment.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return text
	}
	out := []byte(text)
	for _, loc := range matches {
		for i := loc[0]; i < loc[1]; i++ {
			if out[i] != '\n' && out[i] != '\r' {
				out[i] = ' '
			}
		}
	}
	return string(out)
}

// parseVueScripts returns script body ranges and full script element ranges to
// mask in the template. Closing tags inside JS strings/comments/regex are
// ignored.
func parseVueScripts(text string) (contents, mask [][2]int) {
	n := len(text)
	lower := strings.ToLower(text)
	for search := 0; search < n; {
		rel := strings.Index(lower[search:], "<script")
		if rel < 0 {
			break
		}
		idx := search + rel
		after := idx + len("<script")
		if after < n && !isSpaceByte(lower[after]) && lower[after] != '>' && lower[after] != '/' {
			search = idx + 1
			continue
		}
		j := after
		quote := byte(0)
		for j < n {
			c := text[j]
			if quote != 0 {
				if c == '\\' {
					j += 2
					continue
				}
				if c == quote {
					quote = 0
				}
				j++
				continue
			}
			if c == '\'' || c == '"' {
				quote = c
				j++
				continue
			}
			if c == '>' {
				j++
				break
			}
			j++
		}
		if j >= n {
			break
		}
		bodyStart := j
		closeStart := findVueScriptClose(text, bodyStart)
		bodyEnd := closeStart
		if bodyEnd < 0 {
			bodyEnd = n
		}
		contents = append(contents, [2]int{bodyStart, bodyEnd})
		closeEnd := bodyEnd
		if closeStart >= 0 && closeStart < n {
			k := closeStart + len("</script")
			for k < n && text[k] != '>' {
				k++
			}
			if k < n {
				k++
			}
			closeEnd = k
		}
		mask = append(mask, [2]int{idx, closeEnd})
		if closeEnd <= idx {
			break
		}
		search = closeEnd
	}
	return contents, mask
}

func findVueScriptClose(text string, start int) int {
	n := len(text)
	for i := start; i < n; {
		c := text[i]
		if c == '/' && i+1 < n {
			if text[i+1] == '/' {
				i += 2
				for i < n && text[i] != '\n' && text[i] != '\r' {
					i++
				}
				continue
			}
			if text[i+1] == '*' {
				i += 2
				for i+1 < n && !(text[i] == '*' && text[i+1] == '/') {
					i++
				}
				if i+1 < n {
					i += 2
				}
				continue
			}
		}
		if c == '/' && jsLooksLikeRegexStart(text, i) {
			if next := jsSkipRegexLiteral(text, i); next > i {
				i = next
				continue
			}
		}
		if c == '\'' || c == '"' || c == '`' {
			if _, _, _, next, _ := jsStringLiteralAt(text, i); next > i {
				i = next
				continue
			}
		}
		if c == '<' && i+len("</script") <= n && strings.EqualFold(text[i:i+len("</script")], "</script") {
			after := i + len("</script")
			if after >= n || isSpaceByte(text[after]) || text[after] == '>' || text[after] == '/' {
				return i
			}
		}
		i++
	}
	return -1
}

func maskVueTemplate(text string, scriptMask [][2]int) string {
	out := []byte(text)
	blank := func(from, to int) {
		for i := from; i < to && i < len(out); i++ {
			if out[i] != '\n' && out[i] != '\r' {
				out[i] = ' '
			}
		}
	}
	for _, r := range scriptMask {
		blank(r[0], r[1])
	}
	lower := strings.ToLower(text)
	for search := 0; search < len(lower); {
		rel := strings.Index(lower[search:], "<style")
		if rel < 0 {
			break
		}
		start := search + rel
		after := start + len("<style")
		if after < len(lower) && !isSpaceByte(lower[after]) && lower[after] != '>' && lower[after] != '/' {
			search = start + 1
			continue
		}
		openEnd := strings.IndexByte(lower[start:], '>')
		if openEnd < 0 {
			break
		}
		openEnd += start
		closeRel := strings.Index(lower[openEnd+1:], "</style>")
		end := len(lower)
		if closeRel >= 0 {
			end = openEnd + 1 + closeRel + len("</style>")
		}
		blank(start, end)
		search = end
	}
	masked := string(out)
	masked = maskHTMLCommentsPreserve(masked)
	return maskCodePreContent(masked)
}

// maskJSXText blanks JSX text nodes (apostrophes, URLs, slashes) while keeping
// JavaScript expressions, attributes and tags, so ternaries inside JSX remain
// scannable without JSX text confusing the JS tokenizer.
func maskJSXText(source string) string {
	out := []byte(source)
	n := len(source)
	var stack []string
	inText := false
	for i := 0; i < n; {
		c := source[i]
		if inText {
			if c == '\n' || c == '\r' {
				i++
				continue
			}
			if c == '{' {
				next := jsSkipBraceExpression(source, i)
				if next > i {
					i = next
				} else {
					i++
				}
				continue
			}
			if c == '<' {
				if end, closing, self, name, ok := jsParseJSXTag(source, i); ok {
					if closing {
						if len(stack) > 0 {
							stack = stack[:len(stack)-1]
						}
						if len(stack) == 0 {
							inText = false
						}
					} else if !self {
						stack = append(stack, name)
					}
					i = end
					continue
				}
			}
			out[i] = ' '
			i++
			continue
		}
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
				for i+1 < n && !(source[i] == '*' && source[i+1] == '/') {
					i++
				}
				if i+1 < n {
					i += 2
				}
				continue
			}
		}
		if c == '/' && jsLooksLikeRegexStart(source, i) {
			if next := jsSkipRegexLiteral(source, i); next > i {
				i = next
				continue
			}
		}
		if c == '\'' || c == '"' || c == '`' {
			if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i {
				i = next
				continue
			}
		}
		if c == '<' && jsJSXStartAllowed(source, i) {
			if end, closing, self, name, ok := jsParseJSXTag(source, i); ok {
				if !closing && !self {
					stack = append(stack, name)
					inText = true
				}
				i = end
				continue
			}
		}
		i++
	}
	return string(out)
}

func jsJSXStartAllowed(source string, pos int) bool {
	n := len(source)
	j := pos - 1
	for j >= 0 && (source[j] == ' ' || source[j] == '\t' || source[j] == '\r' || source[j] == '\n') {
		j--
	}
	if j < 0 {
		return true
	}
	c := source[j]
	switch c {
	case '(', '[', '{', ',', ';', ':', '?', '=', '>', '&', '|', '!', '+', '~', '^', '*', '-', '%':
		return true
	}
	if isJSIdentifierByte(c) {
		start := j
		for start > 0 && isJSIdentifierByte(source[start-1]) {
			start--
		}
		switch source[start : j+1] {
		case "return", "case", "default", "else", "yield", "await", "throw", "do":
			return true
		}
	}
	_ = n
	return false
}

// jsParseJSXTag parses a JSX opening, closing or fragment tag starting at '<'
// and returns the offset just past '>'. Attribute expression braces, strings
// and comments are skipped without modifying content.
func jsParseJSXTag(source string, pos int) (next int, closing, self bool, name string, ok bool) {
	n := len(source)
	if pos < 0 || pos >= n || source[pos] != '<' {
		return pos, false, false, "", false
	}
	i := pos + 1
	if i < n && source[i] == '/' {
		closing = true
		i++
	}
	nameStart := i
	for i < n && (isJSIdentifierByte(source[i]) || source[i] == '-' || source[i] == '.' || source[i] == ':') {
		i++
	}
	name = source[nameStart:i]
	if name == "" {
		if closing || i >= n || source[i] != '>' {
			return pos, false, false, "", false
		}
		return i + 1, false, false, "", true
	}
	if closing {
		for i < n && isSpaceByte(source[i]) {
			i++
		}
		if i < n && source[i] == '>' {
			return i + 1, true, false, name, true
		}
		return pos, false, false, "", false
	}
	lastSignificant := byte(0)
	for i < n {
		c := source[i]
		if c == '\'' || c == '"' {
			quote := c
			i++
			for i < n {
				if source[i] == '\\' {
					i += 2
					continue
				}
				if source[i] == quote {
					i++
					break
				}
				i++
			}
			lastSignificant = quote
			continue
		}
		if c == '`' {
			if _, _, _, nextStr, _ := jsStringLiteralAt(source, i); nextStr > i {
				i = nextStr
				lastSignificant = '`'
				continue
			}
		}
		if c == '{' {
			i = jsSkipBraceExpression(source, i)
			lastSignificant = '}'
			continue
		}
		if c == '>' {
			self = lastSignificant == '/'
			return i + 1, false, self, name, true
		}
		if !isSpaceByte(c) {
			lastSignificant = c
		}
		i++
	}
	return pos, false, false, "", false
}
