package core

import (
	"fmt"
	"regexp"
	"strings"
)

// maskVueBlocks replaces <script>/<style> blocks with spaces while preserving
// byte offsets and line numbers, so JSX text/attribute matching in .vue files
// never spans executable code or styles.
func maskVueBlocks(text string) string {
	if !scanVueBlock.MatchString(text) {
		return text
	}
	b := []byte(text)
	for _, loc := range scanVueBlock.FindAllStringIndex(text, -1) {
		for i := loc[0]; i < loc[1]; i++ {
			if b[i] != '\n' && b[i] != '\r' {
				b[i] = ' '
			}
		}
	}
	return string(b)
}

// jsAssignmentBefore reports whether the match at offset is the identifier in
// a const/let/var declaration, so jsx_attribute matching does not double-report
// it (scanJSStringAssign extracts the initializer string instead).
func jsLooksInJSXTag(text string, offset int) bool {
	if offset > len(text) {
		offset = len(text)
	}
	depthBrace := 0
	for i := offset - 1; i >= 0; i-- {
		c := text[i]
		if c == '}' {
			depthBrace++
			continue
		}
		if c == '{' {
			if depthBrace > 0 {
				depthBrace--
				continue
			}
			return false
		}
		if depthBrace > 0 {
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			q := c
			j := i - 1
			for j >= 0 && text[j] != q {
				if text[j] == '\\' {
					j--
				}
				j--
			}
			if j >= 0 {
				i = j
				continue
			}
			return false
		}
		if c == '>' {
			if i > 0 && text[i-1] == '=' {
				continue // arrow function in a JSX expression
			}
			return false
		}
		if c == '<' {
			lineStart := strings.LastIndex(text[:i], "\n") + 1
			prefix := strings.TrimSpace(text[lineStart:i])
			if strings.Contains(prefix, "//") || strings.Contains(prefix, "/*") || strings.HasPrefix(prefix, "*") {
				continue
			}
			if i > 0 {
				j := i - 1
				for j >= 0 && (text[j] == ' ' || text[j] == '\t') {
					j--
				}
				if j >= 0 {
					pc := text[j]
					if isJSIdentifierByte(pc) {
						wordEnd := j + 1
						wordStart := j
						for wordStart > 0 && isJSIdentifierByte(text[wordStart-1]) {
							wordStart--
						}
						switch text[wordStart:wordEnd] {
						case "return", "yield", "await", "case", "else", "do", "default", "in", "of":
						default:
							return false
						}
					} else if pc == '>' {
						if !(j > 0 && text[j-1] == '=') {
							return false
						}
					} else if pc == ')' || pc == ']' || pc == '"' || pc == '\'' || pc == '`' {
						return false
					}
				}
			}
			if i+1 < len(text) && (isJSXNameStart(text[i+1]) || text[i+1] == '/') {
				return true
			}
			return false
		}
		if c == ';' {
			return false
		}
	}
	return false
}

func jsAssignmentBefore(text string, offset int) bool {
	if offset < 0 || offset > len(text) {
		return false
	}
	lineStart := strings.LastIndex(text[:offset], "\n") + 1
	prefix := strings.TrimSpace(text[lineStart:offset])
	for _, kw := range []string{"const", "let", "var"} {
		if prefix == kw {
			return true
		}
	}
	return false
}

func maskVueBoundAttributes(text string) string {
	if !scanVueBoundAttr.MatchString(text) {
		return text
	}
	b := []byte(text)
	for _, loc := range scanVueBoundAttr.FindAllStringIndex(text, -1) {
		for i := loc[0]; i < loc[1]; i++ {
			if b[i] != '\n' && b[i] != '\r' {
				b[i] = ' '
			}
		}
	}
	return string(b)
}

// jsxTextOpeningTag reports whether the `>` at gt (the start of a
// scanJSXText match) ends a plausible JSX opening tag, closing tag, or
// fragment rather than a TypeScript generic/type-argument list. The opening
// `<` is found by scanning backward across bracketed attribute expressions and
// quoted attribute values, so `<` operators inside attributes do not confuse
// it. TypeScript generics such as `apiCall<T>` or `useState<...>` are rejected
// because the `<` follows an identifier or `.`.

// jsQuoteOpeningBackward returns the index of the matching opening quote for
// the quote at quoteIdx, or ok=false when no same-line partner exists (for
// example a quote character inside a regex literal such as /["']/ or /"/g),
// in which case the caller treats the character as ordinary expression text.
func jsQuoteOpeningBackward(markup string, quoteIdx int) (int, bool) {
	if quoteIdx < 0 || quoteIdx >= len(markup) {
		return 0, false
	}
	quote := markup[quoteIdx]
	for j := quoteIdx - 1; j >= 0; j-- {
		if quote != '`' && (markup[j] == '\n' || markup[j] == '\r') {
			return 0, false
		}
		if markup[j] == quote {
			backslashes := 0
			for k := j - 1; k >= 0 && markup[k] == '\\'; k-- {
				backslashes++
			}
			if backslashes%2 == 0 {
				return j, true
			}
		}
	}
	return 0, false
}

func jsxTextOpeningTag(markup string, gt int) bool {
	if gt < 0 || gt >= len(markup) || markup[gt] != '>' {
		return false
	}
	lt := -1
	braceDepth := 0
	for i := gt - 1; i >= 0; i-- {
		c := markup[i]
		switch c {
		case '"', '\'', '`':
			if open, ok := jsQuoteOpeningBackward(markup, i); ok {
				i = open
			}
		case '}':
			braceDepth++
		case '{':
			if braceDepth > 0 {
				braceDepth--
			}
		case '<':
			if braceDepth == 0 {
				lt = i
				i = -1
			}
		}
		if lt >= 0 {
			break
		}
	}
	if lt < 0 {
		return false
	}
	closing := lt+1 < len(markup) && markup[lt+1] == '/'
	if !closing && lt > 0 {
		prev := markup[lt-1]
		if prev == '.' || isJSXNameByte(prev) {
			return false
		}
	}
	return jsxTagShape(markup, lt, gt)
}

func jsxTagShape(markup string, lt, gt int) bool {
	if lt < 0 || gt >= len(markup) || markup[gt] != '>' || markup[lt] != '<' {
		return false
	}
	i := lt + 1
	if i >= len(markup) {
		return false
	}
	if markup[i] == '/' {
		i++
		if i == gt {
			return true // </>
		}
		if i > gt || !isJSXNameStart(markup[i]) {
			return false
		}
		for i < gt && (isJSXNameByte(markup[i]) || markup[i] == '.') {
			i++
		}
		for i < gt {
			switch markup[i] {
			case ' ', '\t', '\n', '\r':
				i++
			default:
				return false
			}
		}
		return i == gt
	}
	if i == gt {
		return true // <>
	}
	if !isJSXNameStart(markup[i]) {
		return false
	}
	for i < gt && (isJSXNameByte(markup[i]) || markup[i] == '.') {
		i++
	}
	if i < gt {
		switch markup[i] {
		case ' ', '\t', '\n', '\r', '/':
		default:
			return false
		}
	}
	return true
}

func isJSXNameStart(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isJSXNameByte(c byte) bool {
	return isJSXNameStart(c) || (c >= '0' && c <= '9') || c == '-' || c == ':'
}

// maskCodePreContent spaces out the inner text of HTML/JSX <code> and <pre>
// elements (preserving newlines and string offsets) so code samples and
// literal snippets such as <code>POST</code> are not reported as hardcoded
// user-facing copy.
func maskCodePreContent(text string) string {
	lower := strings.ToLower(text)
	out := []byte(text)
	for i := 0; i < len(lower); {
		next := -1
		tag := ""
		for _, candidate := range []string{"<code", "<pre"} {
			if idx := strings.Index(lower[i:], candidate); idx >= 0 {
				idx += i
				after := idx + len(candidate)
				if after < len(lower) && lower[after] != '>' && lower[after] != '/' && !isSpaceByte(lower[after]) {
					continue
				}
				if next == -1 || idx < next {
					next = idx
					tag = candidate[1:]
				}
			}
		}
		if next < 0 {
			break
		}
		openEnd := strings.IndexByte(lower[next:], '>')
		if openEnd < 0 {
			break
		}
		openEnd += next
		// Self-closing <code/> or <pre/> has no content.
		if openEnd > next && lower[openEnd-1] == '/' {
			i = openEnd + 1
			continue
		}
		closeTag := "</" + tag + ">"
		closeIdx := strings.Index(lower[openEnd+1:], closeTag)
		if closeIdx < 0 {
			// Unclosed tag: ignore the rest of the element content.
			closeIdx = len(lower)
		} else {
			closeIdx += openEnd + 1
		}
		for j := openEnd + 1; j < closeIdx; j++ {
			if out[j] != '\n' && out[j] != '\r' {
				out[j] = ' '
			}
		}
		if closeIdx >= len(lower) {
			break
		}
		i = closeIdx + len(closeTag)
	}
	return string(out)
}

func isSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func isJSLanguageScanKind(kind string) bool {
	switch kind {
	case "js_language_ternary", "js_language_map", "js_language_branch":
		return true
	}
	return false
}

func scanJSFile(rel, ext, text string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	markup := text
	if ext == ".vue" {
		markup = maskVueBoundAttributes(maskVueBlocks(text))
	}
	if ext == ".jsx" || ext == ".tsx" || ext == ".vue" {
		markup = maskCodePreContent(markup)
		for _, loc := range scanJSXText.FindAllStringSubmatchIndex(markup, -1) {
			// Only treat `>text<` as JSX text when the opening `>` closes a
			// plausible JSX tag or fragment. This filters TypeScript generic
			// and type-argument pairs such as `apiCall<T>(...)` or
			// `useState<"a" | "b">("a")` (where the `<` is preceded by an
			// identifier) while still recognizing text before nested tags and
			// closing tags.
			if !jsxTextOpeningTag(markup, loc[0]) {
				continue
			}
			value := strings.Join(strings.Fields(markup[loc[2]:loc[3]]), " ")
			if !looksLikeUserText(value) || looksLikeCode(value) {
				continue
			}
			line := lineAt(markup, loc[0])
			if ignoredLine(line) {
				report.noteIgnoredLine()
				continue
			}
			add(ScanFinding{
				Severity: "warning", File: rel, Line: line, StartByte: loc[2], EndByte: loc[3], Kind: "jsx_text", Text: value,
				Message:    "potential hardcoded user-facing text",
				Suggestion: fmt.Sprintf("ain add %q", value),
			})
		}
	}
	for _, loc := range scanJSStringAssign.FindAllStringSubmatchIndex(text, -1) {
		line := lineAt(text, loc[0])
		if ignoredLine(line) {
			report.noteIgnoredLine()
			continue
		}
		value, start, end := firstCapture(text, loc)
		if !looksLikeUserText(value) || looksLikeCode(value) {
			continue
		}
		add(ScanFinding{
			Severity: "warning", File: rel, Line: line, StartByte: start, EndByte: end, Kind: "js_string_assignment", Text: value,
			Message:    "potential hardcoded user-facing text",
			Suggestion: fmt.Sprintf("ain add %q", value),
		})
	}
	attrAllowed := ext == ".jsx" || ext == ".tsx" || ext == ".vue" || ext == ".js"
	if attrAllowed {
		for _, loc := range scanJSXAttr.FindAllStringSubmatchIndex(markup, -1) {
			if ext != ".vue" && jsAssignmentBefore(markup, loc[0]) {
				continue
			}
			if ext == ".js" && !jsLooksInJSXTag(markup, loc[0]) {
				continue
			}
			line := lineAt(markup, loc[0])
			if ignoredLine(line) {
				report.noteIgnoredLine()
				continue
			}
			value, start, end := firstCapture(markup, loc)
			if !looksLikeUserText(value) || looksLikeCode(value) {
				continue
			}
			add(ScanFinding{
				Severity: "warning", File: rel, Line: line, StartByte: start, EndByte: end, Kind: "jsx_attribute", Text: value,
				Message:    "potential hardcoded user-facing text",
				Suggestion: fmt.Sprintf("ain add %q", value),
			})
		}
	}
	patterns := []struct {
		re   *regexp.Regexp
		kind string
	}{
		{scanJSAlert, "js_dialog"},
		{scanJSToast, "js_toast_message"},
	}
	for _, pat := range patterns {
		for _, loc := range pat.re.FindAllStringSubmatchIndex(text, -1) {
			line := lineAt(text, loc[0])
			if ignoredLine(line) {
				report.noteIgnoredLine()
				continue
			}
			value, start, end := firstCapture(text, loc)
			if !looksLikeUserText(value) || looksLikeCode(value) {
				continue
			}
			add(ScanFinding{
				Severity: "warning", File: rel, Line: line, StartByte: start, EndByte: end, Kind: pat.kind, Text: value,
				Message:    "potential hardcoded user-facing text",
				Suggestion: fmt.Sprintf("ain add %q", value),
			})
		}
	}
	scanJSLanguageTernaries(rel, text, ext, ignoredLine, add, report)
	scanJSLanguageBranches(rel, text, ext, ignoredLine, add, report)
}
