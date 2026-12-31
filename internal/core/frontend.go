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

type frontendTargetScope struct {
	summary  string
	included map[string]bool
}

// frontendTargetCategory classifies codegen targets that back frontend source
// languages: web targets for TS/JS/Vue sources and swift targets for Swift
// sources. Other targets (go, python, apple_strings resources, ...) do not
// validate frontend scanner references.
func frontendTargetCategory(language string) string {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "swift":
		return "swift"
	case "javascript", "js", "typescript", "ts", "react", "vue",
		"angular", "key_map", "key-map", "locale_json", "locale-json",
		"locale_json_keyed", "locale-json-keyed", "namespace_manifest", "namespace-manifest":
		return "web"
	}
	return ""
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
		identToTag[frontendIdentifier(doc, msg)] = msg.Tag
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
			if !allowed[tag] {
				continue
			}
			dynamicUsages++
			markUsed(lang, tag)
		}
	}
	result.violations = violations
	result.usages = usages
	result.dynamicUsages = dynamicUsages
	return result, nil
}
