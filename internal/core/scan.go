package core

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// ScanFinding is one result from Manager.Scan. StartByte and EndByte are
// 0-based byte offsets of the matched text/source snippet in the file.
type ScanFinding struct {
	Severity   string `json:"severity"` // "error" or "warning"
	File       string `json:"file"`
	Line       int    `json:"line"`
	StartByte  int    `json:"start_byte"`
	EndByte    int    `json:"end_byte"`
	Kind       string `json:"kind"`
	Text       string `json:"text"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
}

// ScanReport summarizes a hardcoded-copy scan. Errors are definite raw
// i18n.M("literal") violations; Warnings are suspected hardcoded user-facing
// strings for human or AI-agent triage.
type ScanReport struct {
	Root     string        `json:"root"`
	Files    int           `json:"files"`
	Errors   []ScanFinding `json:"errors"`
	Warnings []ScanFinding `json:"warnings"`
	Ignored  int           `json:"ignored"`
}

var (
	scanGoRawM         = regexp.MustCompile(`\b(?:[A-Za-z_]\w*)?i18n\.M\(\s*(?:"[^"]*"|` + "`[^`]*`" + `)\s*\)`)
	scanGoErrorsNew    = regexp.MustCompile(`errors\.New\(\s*(?:"([^"]+)"|` + "`([^`]+)`" + `)`)
	scanGoErrorf       = regexp.MustCompile(`fmt\.Errorf\(\s*(?:"([^"]+)"|` + "`([^`]+)`" + `)`)
	scanGoHTTPError    = regexp.MustCompile(`http\.Error\(\s*[^,]+,\s*"([^"]+)"`)
	scanGoGinMessage   = regexp.MustCompile(`gin\.H\{\s*"(?:message|error|msg)":\s*"([^"]+)"`)
	scanJSXText        = regexp.MustCompile(`>([^<>{}]+)<`)
	scanJSXAttr        = regexp.MustCompile(`\b(?:title|placeholder|alt|aria-label|label|tooltip|helperText|description|message|errorMessage|heading|subheading|subtitle)\s*=\s*["']([^"']*[A-Za-z][^"']*)["']`)
	scanJSStringAssign = regexp.MustCompile(`\b(?:const|let|var)\s+(?:title|placeholder|alt|ariaLabel|label|tooltip|helperText|description|message|errorMessage|heading|subheading|subtitle)\s*(?::\s*[A-Za-z_$][\w$<>,\s|]*)?=\s*["']([^"']*[A-Za-z][^"']*)["']`)
	scanVueBlock       = regexp.MustCompile(`(?is)<(?:script|style)\b[^>]*>.*?</(?:script|style)>`)
	scanVueBoundAttr   = regexp.MustCompile(`(?i)(?::|v-bind:|v-|@|#|\.)[\w.:\-\[\]]+\s*=\s*(?:"[^"]*"|'[^']*')`)
	scanJSAlert        = regexp.MustCompile(`\b(?:alert|confirm|prompt)\(\s*["'` + "`" + `]([^"'` + "`" + `]+)["'` + "`" + `]`)
	scanJSToast        = regexp.MustCompile(`\b(?:message|toast|notification|notify)\.(?:show|success|error|warning|info|warn|open)\(\s*(?:"([^"]+)"|'([^']+)')`)
	scanTestFile       = regexp.MustCompile(`\.(test|spec)\.[a-z]+$`)
	scanPythonRaise    = regexp.MustCompile(`\braise\s+[A-Za-z_]\w*(?:Error|Exception)\(\s*f?["']([^"']+)["']`)
	scanPythonMessage  = regexp.MustCompile(`\b(?:flash|jsonify)\(\s*(?:(?:[^,]+,\s*)?(?:message\s*=\s*)?|message\s*=\s*)["']([^"']+)["']`)
	scanPythonAbort    = regexp.MustCompile(`\babort\(\s*\d+\s*,\s*description\s*=\s*["']([^"']+)["']`)
)

// scanWarningKinds is the set of scanner warning kinds that may be
// suppressed via scan_ignore_kinds. raw_i18n_literal errors are never
// suppressible.
var scanWarningKinds = map[string]bool{
	"jsx_text":                true,
	"jsx_attribute":           true,
	"js_string_assignment":    true,
	"js_dialog":               true,
	"js_toast_message":        true,
	"go_error_text":           true,
	"go_http_error":           true,
	"go_response_message":     true,
	"python_error_text":       true,
	"python_http_error":       true,
	"python_response_message": true,
}

var scanSkipDirs = map[string]bool{
	".git": true, ".github": true, ".idea": true, ".vscode": true,
	"node_modules": true, "vendor": true, "dist": true, "build": true,
	"bin": true, "tmp": true, "testdata": true, "tests": true, "test": true,
	"__tests__": true, "fixtures": true, "coverage": true, "i18n": true,
	"locales": true, "__pycache__": true, ".next": true, ".nuxt": true,
}

// Scan walks the configured source directories (default: the project root)
// and reports suspected hardcoded user-facing text as warnings plus definite
// raw i18n.M("literal") calls as errors. Lines containing "ai18n-ignore"
// (or preceded by a line containing "ai18n-ignore") are skipped; files with
// "ai18n-ignore-file" and paths matching ScanIgnore are skipped.
func (m *Manager) Scan() (ScanReport, error) {
	report := ScanReport{Root: m.Root, Errors: []ScanFinding{}, Warnings: []ScanFinding{}}
	bases := m.ScanDirs
	if len(bases) == 0 {
		bases = []string{"."}
	}
	seen := map[string]bool{}
	var files []string
	ignore := newIgnoreMatcher(m.Root, m.Ignore)
	generatedOutputs := m.generatedOutputPaths()
	for _, raw := range bases {
		base := strings.TrimSpace(raw)
		if base == "" {
			continue
		}
		dir := m.resolve(base)
		walkErr := filepath.WalkDir(dir, func(p string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry == nil {
				return nil
			}
			if entry.IsDir() {
				if p != dir && (strings.HasPrefix(entry.Name(), ".") || scanSkipDirs[entry.Name()]) {
					return filepath.SkipDir
				}
				if p != dir && ignore.ignored(p, true) {
					return filepath.SkipDir
				}
				return nil
			}
			if !scanSourceFile(entry.Name()) || seen[p] || generatedOutputs[filepath.Clean(p)] || m.matchesGeneratedFilePattern(p) {
				return nil
			}
			if ignore.ignored(p, false) {
				return nil
			}
			seen[p] = true
			files = append(files, p)
			return nil
		})
		if walkErr != nil {
			continue
		}
	}
	sort.Strings(files)

	findings := map[string]ScanFinding{}
	allowlist := map[string]bool{}
	for _, value := range m.ScanAllowlist {
		if text := strings.TrimSpace(value); text != "" {
			allowlist[text] = true
		}
	}
	ignoredKinds := map[string]bool{}
	for _, kind := range m.ScanIgnoreKinds {
		if k := strings.ToLower(strings.TrimSpace(kind)); k != "" {
			ignoredKinds[k] = true
		}
	}
	add := func(f ScanFinding) {
		if f.Severity == "warning" && ignoredKinds[f.Kind] {
			report.Ignored++
			return
		}
		if f.Severity == "warning" && allowlist[strings.TrimSpace(f.Text)] {
			report.Ignored++
			return
		}
		key := fmt.Sprintf("%s\x00%s\x00%d\x00%d\x00%d\x00%s", f.Severity, f.File, f.Line, f.StartByte, f.EndByte, f.Text)
		if _, ok := findings[key]; !ok {
			findings[key] = f
		}
	}
	for _, abs := range files {
		rel, err := filepath.Rel(m.Root, abs)
		if err != nil {
			rel = abs
		}
		rel = filepath.ToSlash(rel)
		if m.scanIgnored(rel) {
			report.Ignored++
			continue
		}
		raw, err := os.ReadFile(abs)
		if err != nil {
			continue
		}
		if bytes.Contains(raw[:min(len(raw), 2048)], []byte("ai18n-ignore-file")) {
			report.Ignored++
			continue
		}
		if bytes.Contains(raw[:min(len(raw), 2048)], []byte("Code generated by ai18n")) {
			continue
		}
		if strings.EqualFold(filepath.Ext(abs), ".go") && isStandardGeneratedGoFile(raw) {
			continue
		}
		lines := splitLines(raw)
		ignoredLine := func(line int) bool {
			if line < 1 || line > len(lines) {
				return false
			}
			if strings.Contains(strings.ToLower(lines[line-1]), "ai18n-ignore") {
				return true
			}
			if line >= 2 && strings.Contains(strings.ToLower(lines[line-2]), "ai18n-ignore") {
				return true
			}
			return false
		}
		report.Files++
		ext := strings.ToLower(filepath.Ext(abs))
		text := string(raw)
		switch ext {
		case ".go":
			scanGoFile(rel, text, lines, ignoredLine, add, &report)
		case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".vue":
			scanJSFile(rel, ext, text, ignoredLine, add, &report)
		case ".py":
			scanPythonFile(rel, text, ignoredLine, add, &report)
		}
	}
	for _, f := range findings {
		if f.Severity == "error" {
			report.Errors = append(report.Errors, f)
		} else {
			report.Warnings = append(report.Warnings, f)
		}
	}
	sortFindings(report.Errors)
	sortFindings(report.Warnings)
	return report, nil
}

// matchesGeneratedFilePattern reports whether absPath matches any configured
// generated_file_patterns glob (matched against the base name and the
// project-root-relative slash path). Built-in generated suffixes are always
// skipped separately.
func (m *Manager) matchesGeneratedFilePattern(absPath string) bool {
	if len(m.GeneratedFilePatterns) == 0 {
		return false
	}
	base := filepath.Base(absPath)
	rel := absPath
	if r, err := filepath.Rel(m.Root, absPath); err == nil {
		rel = filepath.ToSlash(r)
	}
	for _, raw := range m.GeneratedFilePatterns {
		pattern := strings.TrimSpace(raw)
		if pattern == "" {
			continue
		}
		if ok, _ := path.Match(pattern, base); ok {
			return true
		}
		if ok, _ := path.Match(pattern, rel); ok {
			return true
		}
	}
	return false
}

func scanSourceFile(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, "_test.go") || strings.HasSuffix(lower, ".min.js") ||
		strings.HasSuffix(lower, ".min.css") || strings.HasSuffix(lower, ".d.ts") ||
		strings.HasSuffix(lower, "_pb.ts") || strings.HasSuffix(lower, "_pb.js") {
		return false
	}
	if scanTestFile.MatchString(lower) {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".go", ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".vue", ".py":
		return true
	}
	return false
}

// isStandardGeneratedGoFile recognizes the Go convention header
// "// Code generated ... DO NOT EDIT." before the package clause. Generated
// protocol, ORM and Connect files routinely contain error strings and must not
// be reported as hardcoded copy by ain scan.
func isStandardGeneratedGoFile(raw []byte) bool {
	head := raw
	if len(head) > 4096 {
		head = head[:4096]
	}
	for _, line := range strings.Split(string(head), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "package ") {
			return false
		}
		if strings.HasPrefix(trimmed, "// Code generated ") && strings.HasSuffix(trimmed, " DO NOT EDIT.") {
			return true
		}
	}
	return false
}

func splitLines(raw []byte) []string {
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func firstCapture(text string, loc []int) (string, int, int) {
	for i := 2; i+1 < len(loc); i += 2 {
		if loc[i] >= 0 {
			return text[loc[i]:loc[i+1]], loc[i], loc[i+1]
		}
	}
	return "", loc[0], loc[1]
}

func scanGoFile(rel, text string, lines []string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	for _, loc := range scanGoRawM.FindAllStringIndex(text, -1) {
		line := lineAt(text, loc[0])
		if ignoredLine(line) {
			report.Ignored++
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
				report.Ignored++
				continue
			}
			value, start, end := firstCapture(text, loc)
			if !looksLikeUserText(value) {
				continue
			}
			add(ScanFinding{
				Severity: "warning", File: rel, Line: line, StartByte: start, EndByte: end, Kind: pat.kind, Text: value,
				Message:    "potential hardcoded user-facing text",
				Suggestion: fmt.Sprintf("ain add %q", value),
			})
		}
	}
	_ = lines
}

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
				report.Ignored++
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
			report.Ignored++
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
			line := lineAt(markup, loc[0])
			if ignoredLine(line) {
				report.Ignored++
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
				report.Ignored++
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
}

func scanPythonFile(rel, text string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	patterns := []struct {
		re   *regexp.Regexp
		kind string
	}{
		{scanPythonRaise, "python_error_text"},
		{scanPythonMessage, "python_response_message"},
		{scanPythonAbort, "python_http_error"},
	}
	for _, pat := range patterns {
		for _, loc := range pat.re.FindAllStringSubmatchIndex(text, -1) {
			line := lineAt(text, loc[0])
			if ignoredLine(line) {
				report.Ignored++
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
}

func lineAt(text string, offset int) int {
	if offset < 0 {
		return 1
	}
	if offset > len(text) {
		offset = len(text)
	}
	return strings.Count(text[:offset], "\n") + 1
}

func looksLikeUserText(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 2 {
		return false
	}
	hasLetter := false
	for _, r := range value {
		if unicode.IsLetter(r) {
			hasLetter = true
			break
		}
	}
	if !hasLetter {
		return false
	}
	lower := strings.ToLower(value)
	for _, prefix := range []string{"http://", "https://", "application/", "text/", "image/", "json:", "utf-", "#", "/", "./", "../"} {
		if strings.HasPrefix(lower, prefix) {
			return false
		}
	}
	return true
}

func looksLikeCode(value string) bool {
	if strings.ContainsAny(value, "\n\r") {
		return true
	}
	for _, bad := range []string{"=>", "&&", "||", "::", "()", "[]", "{}", "<?", "?>", "$", "==", "!=", "++", "--"} {
		if strings.Contains(value, bad) {
			return true
		}
	}
	if looksLikeDateTimeFormatToken(value) {
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(value))
	switch lower {
	case "true", "false", "null", "undefined", "none", "return", "break", "continue", "const", "let", "var", "function", "class", "import", "export":
		return true
	}
	if strings.HasPrefix(value, "%") || strings.HasPrefix(value, "{") || strings.HasSuffix(value, ";") {
		return true
	}
	if strings.HasPrefix(value, ".") {
		return true
	}
	if !strings.ContainsAny(value, " \t") && strings.Contains(value, ":") {
		// Scope/permission-style identifiers (for example reading:read) and
		// clock format tokens (for example HH:mm) are not user-facing copy.
		tokenLike := true
		timeLike := true
		for _, r := range value {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != ':' && r != '-' && r != '_' {
				tokenLike = false
			}
			if (r < '0' || r > '9') && r != ':' && r != '-' && r != '/' && r != 'H' && r != 'h' && r != 'M' && r != 'm' && r != 'S' && r != 's' && r != 'Y' && r != 'y' && r != 'D' && r != 'd' {
				timeLike = false
			}
		}
		if tokenLike || timeLike {
			return true
		}
	}
	return false
}

// looksLikeDateTimeFormatToken reports whether value is a date/time format
// template such as YYYY-MM-DD, MM/YY, HH:mm or YYYY年MM月 rather than
// user-facing copy. Placeholders are the Y/M/D/H/S family; separators may be
// punctuation, spaces or CJK date units.
func looksLikeDateTimeFormatToken(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || len(trimmed) > 32 {
		return false
	}
	hasPlaceholder := false
	hasSeparator := false
	for _, r := range trimmed {
		switch {
		case strings.ContainsRune("YyMmDdHhSs", r):
			hasPlaceholder = true
		case strings.ContainsRune("/-.: |年月日", r):
			hasSeparator = true
		default:
			return false
		}
	}
	if !hasPlaceholder {
		return false
	}
	if hasSeparator {
		return true
	}
	lower := strings.ToLower(trimmed)
	for _, suffix := range []string{"yy", "mm", "dd", "hh", "ss"} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

func (m *Manager) scanIgnored(rel string) bool {
	for _, pattern := range m.ScanIgnore {
		pattern = filepath.ToSlash(strings.TrimSpace(pattern))
		if pattern == "" {
			continue
		}
		if strings.HasSuffix(pattern, "/**") {
			prefix := strings.TrimSuffix(pattern, "/**")
			if rel == prefix || strings.HasPrefix(rel, prefix+"/") {
				return true
			}
			continue
		}
		if ok, _ := path.Match(pattern, rel); ok {
			return true
		}
		if ok, _ := path.Match(pattern, path.Base(rel)); ok {
			return true
		}
		if rel == pattern || strings.HasPrefix(rel, strings.TrimSuffix(pattern, "/")+"/") {
			return true
		}
	}
	return false
}

func sortFindings(items []ScanFinding) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].File != items[j].File {
			return items[i].File < items[j].File
		}
		if items[i].Line != items[j].Line {
			return items[i].Line < items[j].Line
		}
		if items[i].Kind != items[j].Kind {
			return items[i].Kind < items[j].Kind
		}
		return items[i].Text < items[j].Text
	})
}

// FormatScanFinding renders a finding as a single human-readable line.
func FormatScanFinding(f ScanFinding) string {
	base := fmt.Sprintf("%s:%d: %s: ", f.File, f.Line, f.Severity)
	if f.Kind != "" {
		base += "[" + f.Kind + "] "
	}
	base += fmt.Sprintf("%s %q", f.Message, f.Text)
	if f.EndByte > f.StartByte {
		base += fmt.Sprintf(" (bytes %d-%d)", f.StartByte, f.EndByte)
	}
	if f.Suggestion != "" {
		base += " (suggest: " + f.Suggestion + ")"
	}
	return base
}
