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
// strings for human or AI-agent triage. Ignored is the total number of
// suppressed findings and always equals the sum of the split counters:
// IgnoredPaths (path/pattern ignore, ai18n-ignore-file, file-level ignore),
// IgnoredAllowlist (exact scan_allowlist text matches), IgnoredKinds
// (scan_ignore_kinds suppression), and IgnoredLines (ai18n-ignore line
// markers).
type ScanReport struct {
	Root             string        `json:"root"`
	Files            int           `json:"files"`
	Errors           []ScanFinding `json:"errors"`
	Warnings         []ScanFinding `json:"warnings"`
	Ignored          int           `json:"ignored"`
	IgnoredPaths     int           `json:"ignored_paths"`
	IgnoredAllowlist int           `json:"ignored_allowlist"`
	IgnoredKinds     int           `json:"ignored_kinds"`
	IgnoredLines     int           `json:"ignored_lines"`
}

// The noteIgnored* helpers keep the split ignored counters and the total
// Ignored count in sync so Ignored always equals their sum.
func (r *ScanReport) noteIgnoredPath() {
	r.IgnoredPaths++
	r.Ignored++
}

func (r *ScanReport) noteIgnoredAllowlist() {
	r.IgnoredAllowlist++
	r.Ignored++
}

func (r *ScanReport) noteIgnoredKind() {
	r.IgnoredKinds++
	r.Ignored++
}

func (r *ScanReport) noteIgnoredLine() {
	r.IgnoredLines++
	r.Ignored++
}

var (
	scanGoRawM              = regexp.MustCompile(`\b(?:[A-Za-z_]\w*)?i18n\.M\(\s*(?:"[^"]*"|` + "`[^`]*`" + `)\s*\)`)
	scanGoErrorsNew         = regexp.MustCompile(`errors\.New\(\s*(?:"([^"]+)"|` + "`([^`]+)`" + `)`)
	scanGoErrorf            = regexp.MustCompile(`fmt\.Errorf\(\s*(?:"([^"]+)"|` + "`([^`]+)`" + `)`)
	scanGoHTTPError         = regexp.MustCompile(`http\.Error\(\s*[^,]+,\s*"([^"]+)"`)
	scanGoGinMessage        = regexp.MustCompile(`gin\.H\{\s*"(?:message|error|msg)":\s*"([^"]+)"`)
	scanJSXText             = regexp.MustCompile(`>([^<>{}]+)<`)
	scanJSXAttr             = regexp.MustCompile(`\b(?:title|placeholder|alt|aria-label|label|tooltip|helperText|description|message|errorMessage|heading|subheading|subtitle)\s*=\s*["']([^"']*[A-Za-z][^"']*)["']`)
	scanJSStringAssign      = regexp.MustCompile(`\b(?:const|let|var)\s+(?:title|placeholder|alt|ariaLabel|label|tooltip|helperText|description|message|errorMessage|heading|subheading|subtitle)\s*(?::\s*[A-Za-z_$][\w$<>,\s|]*)?=\s*["']([^"']*[A-Za-z][^"']*)["']`)
	scanVueBlock            = regexp.MustCompile(`(?is)<(?:script|style)\b[^>]*>.*?</(?:script|style)>`)
	scanVueBoundAttr        = regexp.MustCompile(`(?i)(?::|v-bind:|v-|@|#|\.)[\w.:\-\[\]]+\s*=\s*(?:"[^"]*"|'[^']*')`)
	scanJSAlert             = regexp.MustCompile(`\b(?:alert|confirm|prompt)\(\s*["'` + "`" + `]([^"'` + "`" + `]+)["'` + "`" + `]`)
	scanJSToast             = regexp.MustCompile(`\b(?:message|toast|notification|notify)\.(?:show|success|error|warning|info|warn|open)\(\s*(?:"([^"]+)"|'([^']+)')`)
	scanTestFile            = regexp.MustCompile(`\.(test|spec)\.[a-z]+$`)
	scanPythonRaise         = regexp.MustCompile(`\braise\s+[A-Za-z_]\w*(?:Error|Exception)\(\s*f?["']([^"']+)["']`)
	scanPythonMessage       = regexp.MustCompile(`\b(?:flash|jsonify)\(\s*(?:(?:[^,]+,\s*)?(?:message\s*=\s*)?|message\s*=\s*)["']([^"']+)["']`)
	scanPythonAbort         = regexp.MustCompile(`\babort\(\s*\d+\s*,\s*description\s*=\s*["']([^"']+)["']`)
	scanSwiftUICall         = regexp.MustCompile(`\b(?:Text|Button|Label|Link|Toggle|Section|NavigationLink|Alert|Menu|Picker)\s*\(\s*(?:title:\s*|label:\s*)?"((?:\\.|[^"\\\n])+)"`)
	scanSwiftUIModifier     = regexp.MustCompile(`\.(?:navigationTitle|navigationBarTitle|alert|help|accessibilityLabel|accessibilityHint)\s*\(\s*"((?:\\.|[^"\\\n])+)"`)
	scanSwiftLabelArg       = regexp.MustCompile(`\b(?:title|withTitle|checkboxWithTitle|radioButtonWithTitle|labelWithString|label|messageText|informativeText|placeholderString|placeholderText|subtitle|tooltip|helpText|message|confirmTitle|cancelTitle|localizedReason)\s*:\s*"((?:\\.|[^"\\\n])+)"`)
	scanSwiftPropertyAssign = regexp.MustCompile(`\b(?:messageText|informativeText|placeholderString|placeholderText|title|subtitle|stringValue|toolTip|localizedCancelTitle|localizedFallbackTitle)\s*=\s*"((?:\\.|[^"\\\n])+)"`)
	scanSwiftTitlesArray    = regexp.MustCompile(`\b(?:withTitles|titles)\s*:\s*\[([^\]]*)\]`)
	scanSwiftI18nCall       = regexp.MustCompile(`\bI18n\.(?:t|translate)\s*\(\s*"((?:\\.|[^"\\\n])+)"`)
	swiftSemanticKeyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]*$`)

	scanSwiftLocalizedErrorType  = regexp.MustCompile(`\b(?:enum|struct|class|extension)\s+[A-Za-z_][\w.]*[^{}]*\bLocalizedError\b[^{}]*\{`)
	scanSwiftLocalizedErrorNamed = regexp.MustCompile(`\b(?:enum|struct|class|extension)\s+([A-Za-z_][A-Za-z0-9_.]*)[^{}]*\bLocalizedError\b[^{}]*\{`)
	scanSwiftErrorDescription    = regexp.MustCompile(`\bvar\s+(?:errorDescription|failureReason|recoverySuggestion)\s*:\s*String\s*\??\s*\{`)
	scanSwiftFuncDecl            = regexp.MustCompile(`\bfunc\s+([A-Za-z_]\w*)\s*\(`)
	scanSwiftStringReturnType    = regexp.MustCompile(`^\s*(?:async\s+)?(?:(?:throws|rethrows)\s*)?->\s*String\s*\??\s*\{`)
	scanSwiftPropertyAssignAny   = regexp.MustCompile(`\b(?:messageText|informativeText|placeholderString|placeholderText|title|subtitle|stringValue|toolTip|localizedCancelTitle|localizedFallbackTitle)[ \t]*=`)
	scanSwiftCaseWithPayload     = regexp.MustCompile(`(?:\bcase\s+|,\s*)([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	scanSwiftLocalizedHelperDecl = regexp.MustCompile(`\bfunc\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(([^)]*)\)\s*(?:async\s+)?(?:(?:throws|rethrows)\s+)?->\s*String\s*\??\s*\{`)
	scanSwiftNSErrorLocalizedKey = regexp.MustCompile(`\b(?:NSLocalizedDescriptionKey|NSLocalizedFailureReasonErrorKey|NSLocalizedRecoverySuggestionErrorKey|NSLocalizedFailureReason|NSLocalizedRecoveryOptions)\s*:\s*"((?:\\.|[^"\\\n])+)"`)
)

// scanWarningKinds is the set of scanner warning kinds that may be
// suppressed via scan_ignore_kinds. raw_i18n_literal errors are never
// suppressible.
var scanWarningKinds = map[string]bool{
	"jsx_text":                   true,
	"jsx_attribute":              true,
	"js_string_assignment":       true,
	"js_dialog":                  true,
	"js_toast_message":           true,
	"js_language_ternary":        true,
	"js_language_map":            true,
	"js_language_branch":         true,
	"go_error_text":              true,
	"go_http_error":              true,
	"go_response_message":        true,
	"python_error_text":          true,
	"python_http_error":          true,
	"python_response_message":    true,
	"swift_ui_string":            true,
	"swift_ui_property":          true,
	"swift_i18n_literal":         true,
	"swift_localized_error_text": true,
	"swift_interpolated_string":  true,
	"go_html_template":           true,
	"swift_multiline_string":     true,
}

var scanSkipDirs = map[string]bool{
	".git": true, ".github": true, ".idea": true, ".vscode": true,
	"node_modules": true, "vendor": true, "dist": true, "build": true,
	"bin": true, "tmp": true, "testdata": true, "tests": true, "test": true,
	"__tests__": true, "fixtures": true, "coverage": true, "i18n": true,
	"locales": true, "__pycache__": true, ".next": true, ".nuxt": true,
	"Tests": true,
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
				report.noteIgnoredPath()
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
	seenAttempts := map[string]bool{}
	add := func(f ScanFinding) {
		attemptKey := fmt.Sprintf("%s\x00%s\x00%d\x00%d\x00%d\x00%s\x00%s", f.Severity, f.File, f.Line, f.StartByte, f.EndByte, f.Kind, f.Text)
		if seenAttempts[attemptKey] {
			return
		}
		seenAttempts[attemptKey] = true
		if f.Severity == "warning" && ignoredKinds[f.Kind] {
			report.noteIgnoredKind()
			return
		}
		if f.Severity == "warning" && allowlist[strings.TrimSpace(f.Text)] {
			report.noteIgnoredAllowlist()
			return
		}
		key := fmt.Sprintf("%s\x00%s\x00%d\x00%d\x00%d\x00%s", f.Severity, f.File, f.Line, f.StartByte, f.EndByte, f.Text)
		if existing, ok := findings[key]; ok {
			if existing.Kind != f.Kind {
				switch {
				case existing.Kind == "swift_ui_string" && f.Kind == "swift_localized_error_text":
					// A LocalizedError payload/return classification wins over a
					// generic label/property match for the same literal.
					findings[key] = f
				case existing.Kind == "go_html_template" || f.Kind == "go_html_template":
					// Keep dedicated HTML/template guidance alongside a Go
					// error/http finding that shares the same literal span.
					findings[key+"\x00"+f.Kind] = f
				case isJSLanguageScanKind(f.Kind) && !isJSLanguageScanKind(existing.Kind):
					// Language-aware JS/TS/Vue branch/map/ternary findings win
					// over generic JS assignment/attribute heuristics.
					findings[key] = f
				}
			}
			return
		}
		findings[key] = f
	}
	for _, abs := range files {
		rel, err := filepath.Rel(m.Root, abs)
		if err != nil {
			rel = abs
		}
		rel = filepath.ToSlash(rel)
		if m.scanIgnored(rel) {
			report.noteIgnoredPath()
			continue
		}
		raw, err := os.ReadFile(abs)
		if err != nil {
			continue
		}
		if bytes.Contains(raw[:min(len(raw), 2048)], []byte("ai18n-ignore-file")) {
			report.noteIgnoredPath()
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
		case ".swift":
			scanSwiftFile(rel, text, ignoredLine, add, &report, m.ScanSwiftMultiline)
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
		strings.HasSuffix(lower, "_pb.ts") || strings.HasSuffix(lower, "_pb.js") ||
		strings.HasSuffix(lower, "_connect.ts") || strings.HasSuffix(lower, "_connect.js") ||
		strings.HasSuffix(lower, "_connect.mjs") || strings.HasSuffix(lower, "_connect.cjs") {
		return false
	}
	if scanTestFile.MatchString(lower) || lower == "package.swift" {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".go", ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".vue", ".py", ".swift":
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
