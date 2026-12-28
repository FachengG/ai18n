package core

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	frontendIdentPattern   = regexp.MustCompile(`\b[A-Z][A-Z0-9]*_[A-Za-z0-9]{4,16}_[\p{L}0-9_]+\b`)
	frontendUnknownPattern = regexp.MustCompile(`\b[A-Z][A-Z0-9]{0,3}_[A-Za-z0-9]{4,16}_[a-z][\p{L}0-9_]*\b`)
	frontendKeyPattern     = regexp.MustCompile(`\bmessageKeys\s*\[\s*["']([^"']+)["']\s*\]`)
	frontendCallKeyPattern = regexp.MustCompile(`\b(?:t|te|\w+\.t)\s*\(\s*["']([^"']+)["']\s*(?:,|\))`)
	frontendVueBoundAttr   = regexp.MustCompile(`(?is)(?:v-bind:|v-|@|#|:)[\w.:\-\[\]]+\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	frontendTestFile       = regexp.MustCompile(`\.(test|spec)\.[a-z]+$`)
)

func frontendIdentifier(doc Manifest, msg ManifestMessage) string {
	slug := messageSlugForMessage(msg, originalIdentifierLanguages["javascript"])
	return buildMessageVarName(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Tag, slug)
}

// messageVisibleToFrontend reports whether frontend runtime/locale targets may
// include this message scope. Explicitly backend-only messages are not
// available to frontend code; unset legacy scope remains visible to both sides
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
		strings.HasSuffix(lower, "_pb.js") || frontendTestFile.MatchString(lower) {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".vue":
		return true
	}
	return false
}

func frontendSkipDir(name string) bool {
	switch name {
	case "tests", "test", "__tests__", "e2e", "dist", "build", "node_modules", "vendor", "coverage":
		return true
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
	used          map[string]bool
	violations    []string
	usages        int
	dynamicUsages int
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
		if c == '\'' || c == '"' || c == '`' {
			quote := c
			start := i
			i++
			var b strings.Builder
			escaped := false
			interpolated := false
			for i < n {
				if text[i] == '\\' {
					escaped = true
					if i+1 < n {
						b.WriteByte(text[i])
						b.WriteByte(text[i+1])
						i += 2
						continue
					}
					i++
					continue
				}
				if quote == '`' && text[i] == '$' && i+1 < n && text[i+1] == '{' {
					interpolated = true
				}
				if text[i] == quote {
					i++
					break
				}
				if quote != '`' && (text[i] == '\n' || text[i] == '\r') {
					break
				}
				b.WriteByte(text[i])
				i++
			}
			if !escaped && !interpolated {
				out = append(out, frontendLiteral{start: start, end: i, value: b.String()})
			}
			continue
		}
		i++
	}
	return out
}

// frontendVueBoundAttrLiterals extracts JS literals from quoted bound-attribute
// expressions in a Vue SFC (for example :title="t(cond ? 'a.b' : 'c.d')").
// The main lexical scan treats the outer attribute quotes as one string, so
// expressions need a separate pass to expose their nested string literals.
func frontendVueBoundAttrLiterals(text string) []frontendLiteral {
	var out []frontendLiteral
	for _, match := range frontendVueBoundAttr.FindAllStringSubmatchIndex(text, -1) {
		start, end := match[2], match[3]
		if start < 0 {
			start, end = match[4], match[5]
		}
		if start < 0 || end < start {
			continue
		}
		for _, lit := range frontendStringLiterals(text[start:end]) {
			lit.start += start
			lit.end += start
			out = append(out, lit)
		}
	}
	return out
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
	result := frontendScanResult{used: map[string]bool{}}
	used := result.used
	var violations []string
	usages := 0
	dynamicUsages := 0
	if len(m.FrontendSourceDirs) == 0 {
		return result, nil
	}
	identToTag := map[string]string{}
	keyToTag := map[string]string{}
	for _, msg := range doc.Messages {
		if !messageVisibleToFrontend(msg.Scope) {
			continue
		}
		identToTag[frontendIdentifier(doc, msg)] = msg.Tag
		if msg.Key != "" {
			keyToTag[msg.Key] = msg.Tag
		}
	}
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
				if path != dir && (skipSourceDir(entry.Name()) || frontendSkipDir(entry.Name()) || ignore.ignored(path, true)) {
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
		codeMask, noComments := maskFrontendSource(text)
		var staticSpans [][2]int
		for _, loc := range frontendIdentPattern.FindAllStringIndex(codeMask, -1) {
			ident := codeMask[loc[0]:loc[1]]
			line := lineAtOffset(codeMask, loc[0])
			if ignoredLine[line] {
				continue
			}
			if tag, ok := identToTag[ident]; ok {
				usages++
				used[tag] = true
				continue
			}
			if frontendUnknownPattern.MatchString(ident) {
				usages++
				addViolation(line, unknownFrontendMessageVariableMessage(doc, ident))
			}
		}
		for _, pattern := range []*regexp.Regexp{frontendKeyPattern, frontendCallKeyPattern} {
			for _, match := range pattern.FindAllStringSubmatchIndex(noComments, -1) {
				if len(match) < 4 || match[2] < 0 {
					continue
				}
				key := noComments[match[2]:match[3]]
				line := lineAtOffset(noComments, match[0])
				if ignoredLine[line] {
					continue
				}
				staticSpans = append(staticSpans, [2]int{match[0], match[1]})
				if tag, ok := keyToTag[key]; ok {
					usages++
					used[tag] = true
					continue
				}
				if pattern == frontendKeyPattern || strings.Contains(key, ".") {
					usages++
					addViolation(line, fmt.Sprintf("unknown frontend message key %q", key))
				}
			}
		}
		// Dynamic-key recognition: known semantic keys appearing as exact
		// ordinary string literals (view metadata, component props, route
		// tables, etc.) are marked used. Literals already covered by a static
		// t("key")/messageKeys["key"] match are skipped so counts are not doubled.
		literals := frontendStringLiterals(text)
		if strings.HasSuffix(strings.ToLower(path), ".vue") {
			literals = append(literals, frontendVueBoundAttrLiterals(text)...)
		}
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
			dynamicUsages++
			used[tag] = true
		}
	}
	result.violations = violations
	result.usages = usages
	result.dynamicUsages = dynamicUsages
	return result, nil
}
