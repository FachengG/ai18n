package jsparse

import (
	"strings"
)

// VueScript is one top-level <script> or <script setup> block of a Vue SFC.
type VueScript struct {
	Lang    Lang
	Setup   bool
	Content string
	// Start is the byte offset of Content[0] in the original SFC text.
	Start int
}

// VueTemplateText is a static text run inside the top-level <template>.
type VueTemplateText struct {
	Raw   string
	Start int
}

// VueTemplateAttr is a non-expression attribute value inside the top-level
// <template> (for example aria-label="Save"). Start/End are byte offsets of
// the attribute value content in the original file.
type VueTemplateAttr struct {
	Name  string
	Value string
	Start int
	End   int
}

// VueTemplateExpr is a JavaScript expression embedded in the template, either
// a {{ ... }} interpolation or the value of a bound/directive attribute.
type VueTemplateExpr struct {
	Expr  string
	Start int
	// Directive is the attribute name for bound attributes (for example
	// ":title" or "v-if"), or "{{ }}" for interpolations.
	Directive string
	// CodeSample is true when the expression appears inside a <pre>/<code>
	// subtree. Copy findings skip these technical samples, while frontend
	// usage scanning still counts executable calls/expressions.
	CodeSample bool
	// ScopeStart/ScopeEnd bound the element subtree for scoped directives
	// (v-for and v-slot/#slot locals). They are absolute byte offsets into the
	// original SFC text, including the opening tag for ScopeStart and excluding
	// the closing tag for ScopeEnd. Zero means no directive scope.
	ScopeStart int
	ScopeEnd   int
}

// VueTemplateError records a malformed or unterminated {{ ... }} interpolation
// found while splitting the template.
type VueTemplateError struct {
	Start      int
	Message    string
	CodeSample bool
}

// VueTemplateBlock is one top-level <template> body range (excluding the
// wrapper tags), with absolute byte offsets into the original SFC text.
type VueTemplateBlock struct {
	Start int
	End   int
}

// VueSFC is the split result for a single-file component.
type VueSFC struct {
	Scripts        []VueScript
	Texts          []VueTemplateText
	Attrs          []VueTemplateAttr
	Exprs          []VueTemplateExpr
	TemplateErrors []VueTemplateError
	TemplateBlocks []VueTemplateBlock
	HasTemplate    bool
}

// SplitVue splits a Vue single-file component into script blocks and template
// text/expression units with byte offsets into the original file.
func SplitVue(text string) VueSFC {
	var out VueSFC
	i := 0
	for i < len(text) {
		if text[i] != '<' {
			i++
			continue
		}
		if strings.HasPrefix(text[i:], "<!--") {
			end := strings.Index(text[i+4:], "-->")
			if end < 0 {
				break
			}
			i += 4 + end + 3
			continue
		}
		name, attrs, tagEnd, ok := parseHTMLTag(text, i)
		if !ok {
			i++
			continue
		}
		lower := strings.ToLower(name)
		selfClosing := strings.HasSuffix(strings.TrimSpace(text[i:tagEnd]), "/>")
		if lower == "script" {
			if selfClosing {
				i = tagEnd
				continue
			}
			closeStart, closeEnd := findScriptClose(text, tagEnd)
			bodyEnd := closeStart
			if bodyEnd < 0 {
				bodyEnd = len(text)
				closeEnd = len(text)
			}
			lang := ""
			setup := false
			for _, a := range attrs {
				switch strings.ToLower(a.name) {
				case "lang":
					lang = a.value
				case "setup":
					setup = true
				}
			}
			out.Scripts = append(out.Scripts, VueScript{
				Lang:    LangForVueScript(lang),
				Setup:   setup,
				Content: text[tagEnd:bodyEnd],
				Start:   tagEnd,
			})
			i = closeEnd
			continue
		}
		if lower == "style" {
			if selfClosing {
				i = tagEnd
				continue
			}
			_, closeEnd := findClosingTag(text, tagEnd, "style")
			if closeEnd <= tagEnd {
				closeEnd = len(text)
			}
			i = closeEnd
			continue
		}
		if lower == "template" {
			if selfClosing {
				i = tagEnd
				continue
			}
			bodyStart := tagEnd
			bodyEnd, closeEnd := findTemplateBodyEnd(text, bodyStart)
			if bodyEnd < bodyStart {
				bodyEnd = len(text)
				closeEnd = len(text)
			}
			out.HasTemplate = true
			if !htmlAttrsHaveVPre(attrs) {
				if bodyEnd > bodyStart {
					out.TemplateBlocks = append(out.TemplateBlocks, VueTemplateBlock{Start: bodyStart, End: bodyEnd})
				}
				parseVueTemplate(text[bodyStart:bodyEnd], bodyStart, &out)
			}
			i = closeEnd
			continue
		}
		i = tagEnd
	}
	return out
}

type htmlAttr struct {
	name     string
	value    string
	valStart int
	valEnd   int
}

// parseHTMLTag parses a start/end/self-closing tag at pos (which must point at
// '<') and returns its name, attributes and the offset just after '>'.
func parseHTMLTag(text string, pos int) (name string, attrs []htmlAttr, end int, ok bool) {
	if pos < 0 || pos >= len(text) || text[pos] != '<' {
		return "", nil, pos, false
	}
	i := pos + 1
	if i < len(text) && (text[i] == '/' || text[i] == '!' || text[i] == '?') {
		i++
	}
	if i >= len(text) || !isTagNameStart(text[i]) {
		return "", nil, pos, false
	}
	start := i
	for i < len(text) && isTagNameByte(text[i]) {
		i++
	}
	name = text[start:i]
	// Advance to the closing '>' respecting quotes.
	for i < len(text) {
		c := text[i]
		if c == '"' || c == '\'' {
			q := c
			i++
			for i < len(text) && text[i] != q {
				i++
			}
			if i < len(text) {
				i++
			}
			continue
		}
		if c == '>' {
			tagEnd := i
			attrs = parseHTMLAttrs(text[start+len(name) : tagEnd])
			// Fix offsets relative to text.
			base := start + len(name)
			for k := range attrs {
				attrs[k].valStart += base
				attrs[k].valEnd += base
			}
			return name, attrs, tagEnd + 1, true
		}
		i++
	}
	return "", nil, pos, false
}

func parseHTMLAttrs(fragment string) []htmlAttr {
	var attrs []htmlAttr
	i := 0
	for i < len(fragment) {
		for i < len(fragment) && isSpaceByte(fragment[i]) {
			i++
		}
		if i >= len(fragment) || fragment[i] == '/' {
			break
		}
		start := i
		for i < len(fragment) && !isSpaceByte(fragment[i]) && fragment[i] != '=' && fragment[i] != '/' {
			i++
		}
		if i == start {
			i++
			continue
		}
		name := fragment[start:i]
		for i < len(fragment) && isSpaceByte(fragment[i]) {
			i++
		}
		attr := htmlAttr{name: name}
		if i < len(fragment) && fragment[i] == '=' {
			i++
			for i < len(fragment) && isSpaceByte(fragment[i]) {
				i++
			}
			if i < len(fragment) && (fragment[i] == '"' || fragment[i] == '\'') {
				q := fragment[i]
				i++
				valStart := i
				for i < len(fragment) && fragment[i] != q {
					i++
				}
				attr.value = fragment[valStart:i]
				attr.valStart = valStart
				attr.valEnd = i
				if i < len(fragment) {
					i++
				}
			} else {
				valStart := i
				for i < len(fragment) && !isSpaceByte(fragment[i]) {
					i++
				}
				attr.value = fragment[valStart:i]
				attr.valStart = valStart
				attr.valEnd = i
			}
		}
		attrs = append(attrs, attr)
	}
	return attrs
}

func htmlAttrsHaveVPre(attrs []htmlAttr) bool {
	for _, a := range attrs {
		if strings.EqualFold(a.name, "v-pre") {
			return true
		}
	}
	return false
}

// isHTMLVoidElement reports whether an HTML tag is a void element with no
// closing tag (area/base/br/col/embed/hr/img/input/link/meta/param/source/
// track/wbr). A v-pre attribute on a void element skips only that start tag,
// never the rest of the template.
func isHTMLVoidElement(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "area", "base", "br", "col", "embed", "hr", "img", "input",
		"link", "meta", "param", "source", "track", "wbr":
		return true
	}
	return false
}

// findElementEnd returns the offset just after the closing tag matching the
// element opened at from (tagEnd after its start tag), honoring nested
// same-name elements, comments and self-closing tags. It is used to skip
// v-pre subtrees verbatim.
func findElementEnd(text string, from int, tag string) int {
	depth := 1
	i := from
	for i < len(text) {
		idx := strings.IndexByte(text[i:], '<')
		if idx < 0 {
			return len(text)
		}
		pos := i + idx
		if strings.HasPrefix(text[pos:], "<!--") {
			end := strings.Index(text[pos+4:], "-->")
			if end < 0 {
				return len(text)
			}
			i = pos + 4 + end + 3
			continue
		}
		name, _, tagEnd, ok := parseHTMLTag(text, pos)
		if !ok {
			i = pos + 1
			continue
		}
		if strings.EqualFold(name, tag) {
			closing := pos+1 < len(text) && text[pos+1] == '/'
			selfClose := strings.HasSuffix(strings.TrimSpace(text[pos:tagEnd]), "/>")
			if closing {
				depth--
				if depth == 0 {
					return tagEnd
				}
			} else if !selfClose {
				depth++
			}
		}
		i = tagEnd
	}
	return len(text)
}

type vueTemplateElement struct {
	name           string
	directiveExprs []int
}

func vueDirectiveIsScoped(name string) bool {
	d := strings.ToLower(strings.TrimSpace(name))
	if d == "v-for" || strings.HasPrefix(d, "v-for:") || strings.HasPrefix(d, "v-for.") {
		return true
	}
	return strings.HasPrefix(d, "#") || d == "v-slot" ||
		strings.HasPrefix(d, "v-slot:") || strings.HasPrefix(d, "v-slot.")
}

func parseVueTemplate(content string, base int, out *VueSFC) {
	i := 0
	textStart := 0
	sampleDepth := 0
	var elements []vueTemplateElement
	closeElement := func(name string, closeStart int) {
		if len(elements) == 0 {
			return
		}
		match := -1
		if name == "" {
			match = len(elements) - 1
		} else {
			for k := len(elements) - 1; k >= 0; k-- {
				if elements[k].name == name {
					match = k
					break
				}
			}
		}
		if match < 0 {
			return
		}
		for k := len(elements) - 1; k >= match; k-- {
			for _, idx := range elements[k].directiveExprs {
				if idx >= 0 && idx < len(out.Exprs) {
					out.Exprs[idx].ScopeEnd = closeStart
				}
			}
		}
		elements = elements[:match]
	}
	flushText := func(end int) {
		if sampleDepth > 0 {
			return
		}
		if end > textStart {
			raw := content[textStart:end]
			if strings.TrimSpace(raw) != "" {
				out.Texts = append(out.Texts, VueTemplateText{Raw: raw, Start: base + textStart})
			}
		}
	}
	for i < len(content) {
		if content[i] == '<' {
			if strings.HasPrefix(content[i:], "<!--") {
				flushText(i)
				end := strings.Index(content[i+4:], "-->")
				if end < 0 {
					i = len(content)
				} else {
					i += 4 + end + 3
				}
				textStart = i
				continue
			}
			next := i + 1
			closing := false
			if next < len(content) && content[next] == '/' {
				closing = true
				next++
			} else if next < len(content) && (content[next] == '!' || content[next] == '?') {
				next++
			}
			if next < len(content) && isTagNameStart(content[next]) {
				flushText(i)
				name, attrs, tagEnd, ok := parseHTMLTag(content, i)
				if !ok {
					i++
					textStart = i
					continue
				}
				lower := strings.ToLower(name)
				selfClosing := strings.HasSuffix(strings.TrimSpace(content[i:tagEnd]), "/>")
				if closing {
					if (lower == "pre" || lower == "code") && sampleDepth > 0 {
						sampleDepth--
					}
					closeElement(lower, base+i)
					i = tagEnd
					textStart = i
					continue
				}
				if htmlAttrsHaveVPre(attrs) {
					if selfClosing || isHTMLVoidElement(name) {
						i = tagEnd
					} else {
						i = findElementEnd(content, tagEnd, lower)
					}
					textStart = i
					continue
				}
				inSample := sampleDepth > 0
				tagStartAbs := base + i
				tagEndAbs := base + tagEnd
				elementEndsAtTag := selfClosing || isHTMLVoidElement(name)
				var scopedExprs []int
				for _, a := range attrs {
					if !isVueExpressionAttr(a.name) {
						if !inSample && a.valEnd > a.valStart {
							out.Attrs = append(out.Attrs, VueTemplateAttr{
								Name:  a.name,
								Value: content[a.valStart:a.valEnd],
								Start: base + a.valStart,
								End:   base + a.valEnd,
							})
						}
						continue
					}
					if a.valEnd <= a.valStart {
						continue
					}
					ex := VueTemplateExpr{
						Expr:       content[a.valStart:a.valEnd],
						Start:      base + a.valStart,
						Directive:  a.name,
						CodeSample: inSample,
					}
					if vueDirectiveIsScoped(a.name) {
						ex.ScopeStart = tagStartAbs
						if elementEndsAtTag {
							ex.ScopeEnd = tagEndAbs
						} else {
							ex.ScopeEnd = base + len(content)
							scopedExprs = append(scopedExprs, len(out.Exprs))
						}
					}
					out.Exprs = append(out.Exprs, ex)
				}
				if !elementEndsAtTag {
					elements = append(elements, vueTemplateElement{name: lower, directiveExprs: scopedExprs})
				}
				// Skip <script>/<style> island content inside a template; parse
				// <pre>/<code> content structurally so executable mustaches and
				// bound attributes are visible to usage scanning while static
				// prose/attrs remain code-sample material.
				if (lower == "script" || lower == "style") && !selfClosing {
					closeStart, closeEnd := findClosingTag(content, tagEnd, lower)
					if closeStart >= tagEnd {
						i = closeEnd
						textStart = i
						continue
					}
				}
				if (lower == "pre" || lower == "code") && !selfClosing && !isHTMLVoidElement(name) {
					sampleDepth++
				}
				i = tagEnd
				textStart = i
				continue
			}
			i++
			continue
		}
		if strings.HasPrefix(content[i:], "{{") {
			flushText(i)
			mustacheEnd, closed := scanVueMustache(content, i)
			if !closed || mustacheEnd <= i+2 {
				out.TemplateErrors = append(out.TemplateErrors, VueTemplateError{
					Start:      base + i,
					Message:    "malformed or unterminated template interpolation",
					CodeSample: sampleDepth > 0,
				})
				i += 2
				textStart = i
				continue
			}
			exprStart := i + 2
			exprEnd := mustacheEnd - 2
			if strings.TrimSpace(content[exprStart:exprEnd]) != "" {
				out.Exprs = append(out.Exprs, VueTemplateExpr{
					Expr:       content[exprStart:exprEnd],
					Start:      base + exprStart,
					Directive:  "{{ }}",
					CodeSample: sampleDepth > 0,
				})
			}
			i = mustacheEnd
			textStart = i
			continue
		}
		i++
	}
	flushText(len(content))
	for k := range elements {
		for _, idx := range elements[k].directiveExprs {
			if idx >= 0 && idx < len(out.Exprs) {
				out.Exprs[idx].ScopeEnd = base + len(content)
			}
		}
	}
}

func isVueExpressionAttr(name string) bool {
	if name == "" {
		return false
	}
	switch name[0] {
	case ':', '@', '#', '.':
		return true
	}
	lower := strings.ToLower(name)
	return strings.HasPrefix(lower, "v-")
}

func findClosingTag(text string, from int, tag string) (closeStart, closeEnd int) {
	needle := "</" + asciiLower(tag)
	lower := asciiLower(text)
	i := from
	for {
		idx := strings.Index(lower[i:], needle)
		if idx < 0 {
			return -1, -1
		}
		start := i + idx
		after := start + len(needle)
		if after < len(text) && !isSpaceByte(text[after]) && text[after] != '>' {
			i = after
			continue
		}
		gt := strings.IndexByte(text[after:], '>')
		if gt < 0 {
			return start, len(text)
		}
		return start, after + gt + 1
	}
}

// findScriptClose finds the closing </script> tag while skipping JavaScript
// strings, template literals, comments and regex literals that may contain
// the literal text "</script>".
func findScriptClose(text string, from int) (closeStart, closeEnd int) {
	n := len(text)
	for i := from; i < n; {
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
				for i+1 < n && (text[i] != '*' || text[i+1] != '/') {
					i++
				}
				if i+1 < n {
					i += 2
				} else {
					i = n
				}
				continue
			}
			if looksLikeRegexStart(text, i) {
				if next := skipRegexLiteral(text, i); next > i {
					i = next
					continue
				}
			}
		}
		if c == '\'' || c == '"' {
			if next := skipQuotedIn(text, i); next > i {
				i = next
				continue
			}
		}
		if c == '`' {
			if _, end, ok := LiteralContentSpan(text, i); ok {
				i = end + 1
				continue
			}
			if next := skipQuotedIn(text, i); next > i {
				i = next
				continue
			}
		}
		if c == '<' && i+len("</script") <= n && strings.EqualFold(text[i:i+len("</script")], "</script") {
			after := i + len("</script")
			if after >= n || isSpaceByte(text[after]) || text[after] == '>' || text[after] == '/' {
				gt := strings.IndexByte(text[after:], '>')
				if gt < 0 {
					return i, n
				}
				return i, after + gt + 1
			}
		}
		i++
	}
	return -1, -1
}

func looksLikeRegexStart(text string, i int) bool {
	if i < 0 || i >= len(text) || text[i] != '/' {
		return false
	}
	if i+1 < len(text) && (text[i+1] == '/' || text[i+1] == '*') {
		return false
	}
	j := i - 1
	for j >= 0 && isSpaceByte(text[j]) {
		j--
	}
	if j < 0 {
		return true
	}
	if text[j] == '+' || text[j] == '-' {
		if j > 0 && text[j-1] == text[j] {
			// Postfix ++/-- followed by division, not a regex.
			return false
		}
		return true
	}
	switch text[j] {
	case '(', '[', '{', ',', ';', ':', '=', '!', '?', '&', '|', '*', '%', '~', '^', '>':
		return true
	case ')':
		return regexFollowsControlParen(text, j)
	case '}':
		return regexFollowsBlockBrace(text, j)
	}
	for _, kw := range []string{"return", "case", "typeof", "void", "delete", "in", "of", "new", "else", "do", "yield", "await", "throw", "instanceof"} {
		if j-len(kw)+1 >= 0 && strings.HasSuffix(text[:j+1], kw) {
			before := j - len(kw)
			if before < 0 || !isIdentByte(text[before]) {
				return true
			}
		}
	}
	return false
}

// regexFollowsControlParen reports whether the ')' at pos closes a control
// statement condition such as if (...), while (...), for (...), etc., where a
// following slash starts a regex literal rather than division.
func regexFollowsControlParen(text string, pos int) bool {
	depth := 0
	for j := pos; j >= 0; {
		c := text[j]
		if c == '\'' || c == '"' || c == '`' {
			if next := regexSkipQuotedBackward(text, j); next < j {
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
				for k >= 0 && isSpaceByte(text[k]) {
					k--
				}
				end := k + 1
				for k >= 0 && isIdentByte(text[k]) {
					k--
				}
				word := text[k+1 : end]
				if k >= 0 && text[k] == '.' {
					return false // method call such as obj.if(...)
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

// regexSkipQuotedBackward returns the index just before the opening quote
// matching the closing quote at pos, or pos-1 when no match is found.
func regexSkipQuotedBackward(text string, pos int) int {
	quote := text[pos]
	for j := pos - 1; j >= 0; j-- {
		if text[j] == '\\' {
			j--
			continue
		}
		if text[j] == quote {
			return j - 1
		}
		if quote != '`' && (text[j] == '\n' || text[j] == '\r') {
			break
		}
	}
	return pos - 1
}

// regexFollowsBlockBrace reports whether the '}' at pos closes a statement
// block (regex can follow) rather than an object literal (division follows).
func regexFollowsBlockBrace(text string, pos int) bool {
	depth := 0
	for j := pos; j >= 0; {
		c := text[j]
		if c == '\'' || c == '"' || c == '`' {
			if next := regexSkipQuotedBackward(text, j); next < j {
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
				return regexBraceOpensBlock(text, j)
			}
		}
		j--
	}
	return false
}

func regexBraceOpensBlock(text string, open int) bool {
	k := open - 1
	for k >= 0 && isSpaceByte(text[k]) {
		k--
	}
	if k < 0 {
		return true
	}
	c := text[k]
	switch c {
	case ')', ';', '}':
		return true
	case '{':
		// `{{ ... }}` or nested mustache opener is an expression/interpolation,
		// not a statement block.
		if k > 0 && (text[k-1] == '{' || text[k-1] == '$') {
			return false
		}
		return true
	case '>':
		return k > 0 && text[k-1] == '='
	case '=', ':', ',', '(', '[', '?', '&', '|', '+', '-', '*', '/', '%', '!', '~', '^', '<':
		return false
	}
	if isIdentByte(c) {
		end := k + 1
		start := k
		for start > 0 && isIdentByte(text[start-1]) {
			start--
		}
		switch text[start:end] {
		case "else", "try", "finally", "do":
			return true
		case "return", "yield", "case", "throw", "typeof", "void", "delete", "new", "in", "of":
			return false
		default:
			return true // class/function/declaration body
		}
	}
	return false
}

func isIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '$'
}

func skipRegexLiteral(text string, start int) int {
	i := start + 1
	inClass := false
	for i < len(text) {
		c := text[i]
		if c == '\\' {
			i += 2
			continue
		}
		if c == '\n' || c == '\r' {
			return 0
		}
		if c == '[' {
			inClass = true
		} else if c == ']' {
			inClass = false
		} else if c == '/' && !inClass {
			i++
			for i < len(text) && ((text[i] >= 'a' && text[i] <= 'z') || (text[i] >= 'A' && text[i] <= 'Z')) {
				i++
			}
			return i
		}
		i++
	}
	return 0
}

// findTemplateBodyEnd finds the matching </template> for a template whose
// content starts at from, honoring nested <template> elements and skipping
// comments, mustache interpolations and raw <script>/<style> bodies.
func findTemplateBodyEnd(text string, from int) (bodyEnd, closeEnd int) {
	lower := asciiLower(text)
	depth := 1
	i := from
	for i < len(text) {
		// Skip interpolations so tag-like text inside {{ ... }} is ignored.
		// Process whichever comes first: the next '<' or the next '{{'.
		nextTagRel := strings.IndexByte(text[i:], '<')
		nextTag := len(text)
		if nextTagRel >= 0 {
			nextTag = i + nextTagRel
		}
		nextMustacheRel := strings.Index(text[i:], "{{")
		nextMustache := len(text)
		if nextMustacheRel >= 0 {
			nextMustache = i + nextMustacheRel
		}
		if nextMustache < nextTag {
			next, closed := scanVueMustache(text, nextMustache)
			if !closed || next <= nextMustache+2 {
				i = nextMustache + 2
				continue
			}
			i = next
			continue
		}
		if nextTag == len(text) {
			break
		}
		pos := nextTag
		if strings.HasPrefix(lower[pos:], "<!--") {
			end := strings.Index(text[pos+4:], "-->")
			if end < 0 {
				break
			}
			i = pos + 4 + end + 3
			continue
		}
		name, _, tagEnd, ok := parseHTMLTag(text, pos)
		if !ok {
			i = pos + 1
			continue
		}
		closing := pos+1 < len(text) && text[pos+1] == '/'
		lowerName := asciiLower(name)
		if lowerName == "template" {
			if closing {
				depth--
				if depth == 0 {
					return pos, tagEnd
				}
			} else if !strings.HasSuffix(strings.TrimSpace(text[pos:tagEnd]), "/>") {
				depth++
			}
		} else if !closing && (lowerName == "script" || lowerName == "style" || lowerName == "pre" || lowerName == "code") {
			if !strings.HasSuffix(strings.TrimSpace(text[pos:tagEnd]), "/>") {
				if closeStart, closeEnd := findClosingTag(text, tagEnd, lowerName); closeStart >= tagEnd {
					i = closeEnd
					continue
				}
			}
		}
		i = tagEnd
	}
	return -1, -1
}

// skipVueMustache returns the offset just after the "}}" closing the
// interpolation that starts with "{{" at pos, or pos+2 when unterminated.
func skipVueMustache(text string, pos int) int {
	end, _ := scanVueMustache(text, pos)
	return end
}

// scanVueMustache scans a {{ ... }} interpolation and reports whether a
// closing delimiter was found. Strings, template literals, comments, regex
// literals and nested brackets are respected. Malformed expressions with
// unbalanced brackets still close at the first plausible "}}" so the parser
// can report them instead of silently dropping the interpolation.
func scanVueMustache(text string, pos int) (int, bool) {
	n := len(text)
	if pos+2 > n || text[pos] != '{' || text[pos+1] != '{' {
		return pos, false
	}
	depthParen, depthBracket, depthBrace := 0, 0, 0
	i := pos + 2
	for i < n {
		c := text[i]
		switch c {
		case '\'':
			next := skipQuotedIn(text, i)
			if next <= i {
				return pos + 2, false
			}
			i = next
			continue
		case '"':
			next := skipQuotedIn(text, i)
			if next <= i {
				return pos + 2, false
			}
			i = next
			continue
		case '`':
			if _, end, ok := LiteralContentSpan(text, i); ok {
				i = end + 1
				continue
			}
			next := skipQuotedIn(text, i)
			if next <= i {
				return pos + 2, false
			}
			i = next
			continue
		case '/':
			if i+1 < n && text[i+1] == '/' {
				i += 2
				for i < n && text[i] != '\n' && text[i] != '\r' {
					i++
				}
				continue
			}
			if i+1 < n && text[i+1] == '*' {
				i += 2
				for i+1 < n && (text[i] != '*' || text[i+1] != '/') {
					i++
				}
				if i+1 < n {
					i += 2
				} else {
					i = n
				}
				continue
			}
			if looksLikeRegexStart(text, i) {
				if next := skipRegexLiteral(text, i); next > i {
					i = next
					continue
				}
			}
		case '(':
			depthParen++
		case ')':
			if depthParen > 0 {
				depthParen--
			}
		case '[':
			depthBracket++
		case ']':
			if depthBracket > 0 {
				depthBracket--
			}
		case '{':
			depthBrace++
		case '}':
			if i+1 < n && text[i+1] == '}' {
				if depthParen == 0 && depthBracket == 0 && depthBrace == 0 {
					return i + 2, true
				}
				// Unbalanced paren/bracket before "}}" -> delimiter; close here
				// so the malformed expression is parsed and reported.
				if depthBrace == 0 && (depthParen > 0 || depthBracket > 0) {
					return i + 2, true
				}
				// One open brace plus a double "}}" is malformed unless a third
				// brace follows (valid compact object literal such as {{ {a:1}}}
				// has three closing braces).
				if depthBrace == 1 && (depthParen > 0 || depthBracket > 0 || i+2 >= n || text[i+2] != '}') {
					return i + 2, true
				}
			}
			if depthBrace > 0 {
				depthBrace--
			}
		}
		i++
	}
	return pos + 2, false
}

func skipQuotedIn(text string, start int) int {
	n := len(text)
	quote := text[start]
	i := start + 1
	for i < n {
		if text[i] == '\\' {
			i += 2
			continue
		}
		if text[i] == quote {
			return i + 1
		}
		// Single- and double-quoted JS strings cannot span raw newlines.
		// Treat an unterminated quote (for example an apostrophe in JSX text)
		// as ordinary source so it never swallows a following </script>.
		if quote != '`' && (text[i] == '\n' || text[i] == '\r') {
			return 0
		}
		i++
	}
	return 0
}

func isTagNameStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isTagNameByte(b byte) bool {
	return isTagNameStart(b) || (b >= '0' && b <= '9') || b == '-' || b == '_' || b == ':'
}

// asciiLower lowercases ASCII letters only. Unlike strings.ToLower it never
// changes the byte length of the input, so byte offsets stay valid.
func asciiLower(s string) string {
	needs := false
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			needs = true
			break
		}
	}
	if !needs {
		return s
	}
	b := []byte(s)
	for i := 0; i < len(b); i++ {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

func isSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}
