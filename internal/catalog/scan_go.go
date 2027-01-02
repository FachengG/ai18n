package catalog

import (
	"fmt"
	"regexp"
	"strings"

	scantext "github.com/FachengG/ai18n/internal/scan/text"
)

func scanGoFile(rel, text string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	for _, loc := range scanGoRawM.FindAllStringIndex(text, -1) {
		line := lineAt(text, loc[0])
		if ignoredLine(line) {
			report.noteIgnoredLine()
			continue
		}
		snippet := strings.TrimSpace(text[loc[0]:loc[1]])
		add(ScanFinding{
			Severity: "error", File: rel, Line: line, StartByte: loc[0], EndByte: loc[1], Kind: "raw_i18n_literal", Text: snippet,
			Message:    `raw i18n.M("literal") call; use a generated MessageKey variable`,
			Suggestion: "use a generated message variable such as i18n.M(i18n.EN_...)",
		})
	}
	patterns := []struct {
		re   *regexp.Regexp
		kind string
	}{
		{scanGoErrorsNew, "go_error_text"},
		{scanGoErrorf, "go_error_text"},
		{scanGoHTTPError, "go_http_error"},
		{scanGoGinMessage, "go_response_message"},
	}
	for _, pat := range patterns {
		for _, loc := range pat.re.FindAllStringSubmatchIndex(text, -1) {
			line := lineAt(text, loc[0])
			if ignoredLine(line) {
				report.noteIgnoredLine()
				continue
			}
			value, start, end := firstCapture(text, loc)
			if !looksLikeUserText(value) {
				continue
			}
			add(ScanFinding{
				Severity: "warning", File: rel, Line: line, StartByte: start, EndByte: end, Kind: pat.kind, Text: value,
				Message:    "potential hardcoded user-facing text",
				Suggestion: "ain add " + scantext.ShellQuote(value),
			})
		}
	}
	scanGoHTMLStrings(rel, text, ignoredLine, add, report)
}

var (
	scanHTMLComment        = regexp.MustCompile(`(?s)<!--.*?-->`)
	scanHTMLDeclaration    = regexp.MustCompile(`(?is)<![^>]*>`)
	scanHTMLStyleBlock     = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	scanHTMLScriptBlock    = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
	scanHTMLAnyTag         = regexp.MustCompile(`(?s)</?[A-Za-z][^>]*>`)
	scanHTMLTemplateAction = regexp.MustCompile(`(?s)\{\{.*?\}\}`)
	scanHTMLInterpolation  = regexp.MustCompile(`\\#*\([^)]*\)`)
	scanHTMLCatalogSlot    = regexp.MustCompile(`\{[A-Za-z_][A-Za-z0-9_]*\}`)
	scanHTMLPercentVerb    = regexp.MustCompile(`%[-+#0]*\d*(?:\.\d+)?[a-zA-Z]`)
	scanHTMLEntity         = regexp.MustCompile(`&(?:[A-Za-z][A-Za-z0-9]+|#[0-9]+|#x[0-9A-Fa-f]+);`)
	scanHTMLURL            = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)
	scanGoHTMLTag          = regexp.MustCompile(`(?i)</?(?:html|head|body|title|h[1-6]|p|div|span|button|label|a|li|ul|ol|td|th|table|section|header|footer|main|nav|form|input|select|option|textarea|img|pre|code|strong|em|br|meta|link)(?:\s[^<>]*)?\s*/?>`)
	scanHTMLUserAttr       = regexp.MustCompile(`(?i)(?:placeholder|title|alt|aria-label)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	scanHTMLTagAttr        = regexp.MustCompile(`(?i)<[a-z][a-z0-9-]*(?:\s+[^<>]*\b(?:placeholder|title|alt|aria-label|href|src|value|class|id)\s*=\s*["'][^"']*["'][^<>]*)>`)
	scanHTMLCloseTag       = regexp.MustCompile(`(?i)</[a-z][a-z0-9-]*\s*>`)
)

// htmlVisibleUserText strips HTML comments, style/script blocks, tags,
// template actions, interpolation syntax, format verbs, entities and URLs so
// only the visible text between markup remains, whitespace-normalized.
func htmlVisibleUserText(raw string) string {
	attrText := ""
	for _, m := range scanHTMLUserAttr.FindAllStringSubmatch(raw, -1) {
		if len(m) > 1 {
			if m[1] != "" {
				attrText += " " + m[1]
			} else if len(m) > 2 {
				attrText += " " + m[2]
			}
		}
	}
	s := scanHTMLComment.ReplaceAllString(raw, " ")
	s = scanHTMLDeclaration.ReplaceAllString(s, " ")
	s = scanHTMLStyleBlock.ReplaceAllString(s, " ")
	s = scanHTMLScriptBlock.ReplaceAllString(s, " ")
	s += attrText
	s = scanHTMLTemplateAction.ReplaceAllString(s, " ")
	s = scanHTMLInterpolation.ReplaceAllString(s, " ")
	s = scanHTMLCatalogSlot.ReplaceAllString(s, " ")
	s = scanHTMLPercentVerb.ReplaceAllString(s, " ")
	s = scanHTMLEntity.ReplaceAllString(s, " ")
	s = scanHTMLURL.ReplaceAllString(s, " ")
	s = scanHTMLAnyTag.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

// htmlHasVisibleCopy reports whether stripped markup still contains
// user-facing text that does not look like code or placeholders.
func htmlHasVisibleCopy(raw string) bool {
	visible := htmlVisibleUserText(raw)
	return looksLikeUserText(visible) && !looksLikeCode(visible)
}

// goHTMLLooksLikePattern filters regex-like strings that happen to contain an
// HTML-looking token (for example `(?i)<p>` or `<div>.*</div>`), keeping the
// HTML heuristic conservative for regexp/SQL sources.
func goHTMLLooksLikePattern(content string) bool {
	// Scripts/styles inside an HTML page may legitimately contain regex or
	// template syntax; inspect only markup/visible content outside them.
	trimmed := strings.TrimSpace(content)
	trimmed = scanHTMLComment.ReplaceAllString(trimmed, " ")
	trimmed = scanHTMLStyleBlock.ReplaceAllString(trimmed, " ")
	trimmed = scanHTMLScriptBlock.ReplaceAllString(trimmed, " ")
	trimmed = strings.TrimSpace(trimmed)
	if trimmed == "" || strings.Contains(trimmed, "(?") {
		return true
	}
	for _, marker := range []string{`\b`, `\d`, `\s`, `\w`, `[^`, `.*`, `.+`} {
		if strings.Contains(trimmed, marker) {
			return true
		}
	}
	return false
}

// looksLikeHTMLMarkup distinguishes real HTML markup from error/info text that
// merely mentions a tag (for example "unexpected tag <div> in response").
// Markup needs a closing tag or a tag with attributes.
func looksLikeHTMLMarkup(content string) bool {
	return scanHTMLCloseTag.MatchString(content) || scanHTMLTagAttr.MatchString(content)
}

type goStringLiteralSpan struct {
	content    string
	start, end int
}

// collectGoStringLiterals returns raw (backtick) and interpreted
// (double-quoted) Go string literal contents with their content byte spans,
// skipping comments and rune literals.
func collectGoStringLiterals(text string) []goStringLiteralSpan {
	var out []goStringLiteralSpan
	n := len(text)
	for i := 0; i < n; {
		c := text[i]
		switch {
		case c == '/' && i+1 < n && text[i+1] == '/':
			i += 2
			for i < n && text[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < n && text[i+1] == '*':
			i += 2
			for i+1 < n && (text[i] != '*' || text[i+1] != '/') {
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
		case c == '`':
			j := i + 1
			for j < n && text[j] != '`' {
				j++
			}
			if j < n {
				out = append(out, goStringLiteralSpan{content: text[i+1 : j], start: i + 1, end: j})
				i = j + 1
			} else {
				i = n
			}
		case c == '"':
			j := i + 1
			for j < n {
				if text[j] == '\\' {
					j += 2
					continue
				}
				if text[j] == '"' || text[j] == '\n' {
					break
				}
				j++
			}
			if j < n && text[j] == '"' {
				out = append(out, goStringLiteralSpan{content: text[i+1 : j], start: i + 1, end: j})
				i = j + 1
			} else if j < n {
				i = j + 1
			} else {
				i = n
			}
		case c == '\'':
			j := i + 1
			for j < n {
				if text[j] == '\\' {
					j += 2
					continue
				}
				if text[j] == '\'' || text[j] == '\n' {
					break
				}
				j++
			}
			if j < n {
				i = j + 1
			} else {
				i = n
			}
		default:
			i++
		}
	}
	return out
}

// scanGoHTMLStrings reports Go raw/interpreted string literals containing HTML
// markup with visible user-facing copy (for example an embedded 503 error
// page). Strings whose visible text is only placeholders, URLs or CSS are
// skipped.
func scanGoHTMLStrings(rel, text string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	seen := map[string]bool{}
	for _, lit := range collectGoStringLiterals(text) {
		content := lit.content
		if !scanGoHTMLTag.MatchString(content) || !looksLikeHTMLMarkup(content) || goHTMLLooksLikePattern(content) || !htmlHasVisibleCopy(content) {
			continue
		}
		line := lineAt(text, lit.start)
		if ignoredLine(line) {
			report.noteIgnoredLine()
			continue
		}
		key := fmt.Sprintf("%d\x00%s", line, content)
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
			Kind:       "go_html_template",
			Text:       content,
			Message:    "potential hardcoded user-facing HTML/template copy",
			Suggestion: "extract user-facing text into catalog messages and render HTML with a template using translated strings",
		})
	}
}
