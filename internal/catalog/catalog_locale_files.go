package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var localeKeyLinePattern = regexp.MustCompile(`^\s*"((?:\\.|[^"\\])*)"\s*:`)

// stripJSONComments removes // line comments and /* */ block comments outside
// JSON strings, preserving newlines. Kept for legacy JSON/JSONC locale files.
func stripJSONComments(raw []byte) ([]byte, error) {
	out := append([]byte(nil), raw...)
	inString, escaped := false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c == '/' && i+1 < len(raw) && raw[i+1] == '/' {
			out[i], out[i+1] = ' ', ' '
			i += 2
			for i < len(raw) && raw[i] != '\n' && raw[i] != '\r' {
				out[i] = ' '
				i++
			}
			i--
			continue
		}
		if c == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			out[i], out[i+1] = ' ', ' '
			i += 2
			closed := false
			for i < len(raw) {
				if raw[i] == '*' && i+1 < len(raw) && raw[i+1] == '/' {
					out[i], out[i+1] = ' ', ' '
					i++
					closed = true
					break
				}
				if raw[i] != '\n' && raw[i] != '\r' {
					out[i] = ' '
				}
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated block comment")
			}
			continue
		}
	}
	return out, nil
}

// localeFileComments returns leading // comments attached to each key in a
// legacy JSONC locale file.
func localeFileComments(raw []byte) map[string][]string {
	comments := map[string][]string{}
	var pending []string
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if strings.HasPrefix(trimmed, "//") {
			pending = append(pending, trimmed)
			continue
		}
		if trimmed == "" {
			pending = nil
			continue
		}
		if m := localeKeyLinePattern.FindStringSubmatch(trimmed); m != nil {
			var key string
			if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &key); err == nil && len(pending) > 0 {
				comments[key] = append([]string(nil), pending...)
			}
		}
		pending = nil
	}
	return comments
}

func existingLocaleJSONPath(dir, locale string) string {
	path := filepath.Join(dir, locale+".json")
	if _, err := os.Stat(path); err == nil {
		return path
	}
	return ""
}

func localeBundlePath(dir string) string {
	for _, name := range []string{"all.i18n", "bundle.i18n"} {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}

func localeSplitFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".i18n" {
			continue
		}
		if entry.Name() == "all.i18n" || entry.Name() == "bundle.i18n" {
			continue
		}
		files = append(files, filepath.Join(dir, entry.Name()))
	}
	sort.Strings(files)
	return files
}

func legacyJSONLocales(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		out = append(out, strings.TrimSuffix(entry.Name(), ".json"))
	}
	sort.Strings(out)
	return out
}

func (m *Manager) orderedLocales(localeSet map[string]bool, existingOrder []string) []string {
	out := make([]string, 0, len(localeSet))
	seen := map[string]bool{}
	add := func(locale string) {
		if locale == "" || seen[locale] || !localeSet[locale] {
			return
		}
		seen[locale] = true
		out = append(out, locale)
	}
	// The primary locale is always first; the remaining order is configurable.
	add(m.ResolveSourceLocale())
	for _, locale := range m.LocaleOrder {
		add(strings.TrimSpace(locale))
	}
	for _, locale := range existingOrder {
		add(locale)
	}
	rest := make([]string, 0, len(localeSet))
	for locale := range localeSet {
		if !seen[locale] {
			rest = append(rest, locale)
		}
	}
	sort.Strings(rest)
	for _, locale := range rest {
		add(locale)
	}
	return out
}

// .i18n source format:
//
//	# key-level comment
//	"3FjP":
//	  # translation comment
//	  en-US:
//	    "Coffee"
//	  zh-CN:
//	    "咖啡"
//
// Language markers are syntax, not comments; # lines are comments.
type localeBundle struct {
	locales        map[string]map[string]string
	keyComments    map[string][]string
	localeComments map[string]map[string][]string
	order          []string
	trailing       []string
}

var (
	bundleKeyLinePattern    = regexp.MustCompile(`^"((?:\\.|[^"\\])*)"\s*:\s*(?:#.*)?$`)
	bundleLocaleLinePattern = regexp.MustCompile(`^\s+([A-Za-z0-9][A-Za-z0-9_-]*)\s*:\s*(?:#.*)?$`)
)

func parseLocaleBundle(path string) (*localeBundle, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b := &localeBundle{
		locales:        map[string]map[string]string{},
		keyComments:    map[string][]string{},
		localeComments: map[string]map[string][]string{},
	}
	lines := strings.Split(string(raw), "\n")
	currentKey, currentLocale := "", ""
	sawValue := false
	var pendingKeyComments, pendingLocaleComments, currentLocaleComments []string
	for i, line := range lines {
		lineNo := i + 1
		rawLine := strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			if currentKey != "" && sawValue {
				currentKey, currentLocale = "", ""
				sawValue = false
				pendingLocaleComments = nil
				currentLocaleComments = nil
			}
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			if currentKey == "" {
				pendingKeyComments = append(pendingKeyComments, trimmed)
			} else if currentLocale == "" {
				pendingLocaleComments = append(pendingLocaleComments, trimmed)
			} else {
				currentLocaleComments = append(currentLocaleComments, trimmed)
			}
			continue
		}
		if len(rawLine) == len(strings.TrimLeft(rawLine, " \t")) {
			m := bundleKeyLinePattern.FindStringSubmatch(trimmed)
			if m == nil {
				return nil, fmt.Errorf("%s:%d: expected quoted message tag \"UNID\"", path, lineNo)
			}
			var key string
			if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &key); err != nil {
				return nil, fmt.Errorf("%s:%d: invalid message tag: %w", path, lineNo, err)
			}
			currentKey = key
			currentLocale = ""
			sawValue = false
			if len(pendingKeyComments) > 0 {
				b.keyComments[key] = append([]string(nil), pendingKeyComments...)
				pendingKeyComments = nil
			}
			if len(pendingLocaleComments) > 0 {
				if b.localeComments[key] == nil {
					b.localeComments[key] = map[string][]string{}
				}
				// Comments directly before a new key after a missing blank line
				// are treated as key comments, not locale comments.
				b.keyComments[key] = append(b.keyComments[key], pendingLocaleComments...)
				pendingLocaleComments = nil
			}
			// Reset current locale comments that belonged to a previous entry.
			currentLocaleComments = nil
			continue
		}
		if currentKey == "" {
			return nil, fmt.Errorf("%s:%d: indented line before any message tag", path, lineNo)
		}
		if m := bundleLocaleLinePattern.FindStringSubmatch(rawLine); m != nil {
			if currentLocale != "" {
				return nil, fmt.Errorf("%s:%d: expected a translation value before the next locale marker", path, lineNo)
			}
			if !strings.HasPrefix(rawLine, "  ") || strings.HasPrefix(rawLine, "   ") || strings.HasPrefix(rawLine, "  \t") {
				return nil, fmt.Errorf("%s:%d: locale marker must be indented exactly 2 spaces", path, lineNo)
			}
			locale := strings.TrimSpace(m[1])
			if !validLocaleTag(locale) {
				return nil, fmt.Errorf("%s:%d: invalid locale marker %q", path, lineNo, locale)
			}
			currentLocale = locale
			currentLocaleComments = append([]string(nil), pendingLocaleComments...)
			pendingLocaleComments = nil
			if b.locales[locale] == nil {
				b.locales[locale] = map[string]string{}
				b.order = append(b.order, locale)
			}
			continue
		}
		if currentLocale == "" {
			return nil, fmt.Errorf("%s:%d: expected a locale marker such as en-US", path, lineNo)
		}
		if !strings.HasPrefix(rawLine, "    ") || strings.HasPrefix(rawLine, "     ") || strings.HasPrefix(rawLine, "    \t") {
			return nil, fmt.Errorf("%s:%d: translation value must be indented exactly 4 spaces", path, lineNo)
		}
		var value string
		if err := json.Unmarshal([]byte(trimmed), &value); err != nil {
			return nil, fmt.Errorf("%s:%d: invalid double-quoted translation value: %w", path, lineNo, err)
		}
		if _, dup := b.locales[currentLocale][currentKey]; dup {
			return nil, fmt.Errorf("%s:%d: duplicate translation for tag %s locale %s", path, lineNo, currentKey, currentLocale)
		}
		b.locales[currentLocale][currentKey] = value
		if len(currentLocaleComments) > 0 {
			if b.localeComments[currentKey] == nil {
				b.localeComments[currentKey] = map[string][]string{}
			}
			b.localeComments[currentKey][currentLocale] = append([]string(nil), currentLocaleComments...)
		}
		currentLocaleComments = nil
		currentLocale = ""
		sawValue = true
	}
	b.trailing = append(b.trailing, pendingKeyComments...)
	b.trailing = append(b.trailing, pendingLocaleComments...)
	b.trailing = append(b.trailing, currentLocaleComments...)
	return b, nil
}

func (m *Manager) orderedLocaleTags(keys map[string]bool) []string {
	out := make([]string, 0, len(keys))
	for key := range keys {
		out = append(out, key)
	}
	shuffledKeyOrder(out)
	return out
}

const metadataCommentPrefix = "# ai18n "

func singleLineCommentValue(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

type localeMetadataContext struct {
	messages     map[string]ManifestMessage
	sourceCounts map[string]int
	mode         string
}

func (m *Manager) localeMetadataContext() localeMetadataContext {
	ctx := localeMetadataContext{messages: map[string]ManifestMessage{}, sourceCounts: map[string]int{}, mode: strings.ToLower(strings.TrimSpace(m.MetadataComments))}
	if ctx.mode == "" {
		ctx.mode = "compact"
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return ctx
	}
	for _, msg := range doc.Messages {
		ctx.messages[msg.Tag] = msg
		ctx.sourceCounts[msg.Source]++
	}
	return ctx
}

func metadataFields(msg ManifestMessage) [][2]string {
	var fields [][2]string
	add := func(label, value string) {
		if v := singleLineCommentValue(value); v != "" {
			fields = append(fields, [2]string{label, v})
		}
	}
	add("key", msg.Key)
	add("strings_key", msg.StringsKey)
	add("usage", msg.Usage)
	add("context", msg.Context)
	add("namespace", msg.Namespace)
	add("scope", msg.Scope)
	add("description", msg.Description)
	return fields
}

func (m *Manager) metadataCommentsForKey(ctx localeMetadataContext, tag string) []string {
	if ctx.mode == "off" {
		return nil
	}
	msg, found := ctx.messages[tag]
	if !found {
		return nil
	}
	fields := metadataFields(msg)
	if len(fields) == 0 {
		return nil
	}
	if ctx.mode != "all" {
		// compact (default) and the legacy "duplicates" alias emit one
		// single-line comment for every message that carries metadata, so
		// backend and unique entries are annotated just like frontend ones.
		parts := make([]string, 0, len(fields))
		for _, field := range fields {
			parts = append(parts, field[0]+"="+strconv.Quote(field[1]))
		}
		return []string{metadataCommentPrefix + strings.Join(parts, " ")}
	}
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		out = append(out, metadataCommentPrefix+field[0]+": "+field[1])
	}
	return out
}

func filterMetadataComments(comments []string) []string {
	out := make([]string, 0, len(comments))
	for _, c := range comments {
		if strings.HasPrefix(strings.TrimSpace(c), metadataCommentPrefix) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func marshalJSONNoHTMLEscape(value any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	out := buf.Bytes()
	if len(out) > 0 && out[len(out)-1] == '\n' {
		out = out[:len(out)-1]
	}
	return out, nil
}

func (m *Manager) formatLocaleBundle(b *localeBundle) (string, error) {
	localeSet := map[string]bool{}
	for name := range b.locales {
		localeSet[name] = true
	}
	ordered := m.orderedLocales(localeSet, b.order)
	keySet := map[string]bool{}
	for _, values := range b.locales {
		for key := range values {
			keySet[key] = true
		}
	}
	keys := m.orderedLocaleTags(keySet)
	metadata := m.localeMetadataContext()
	var out strings.Builder
	for i, key := range keys {
		if i > 0 {
			out.WriteString("\n")
		}
		for _, comment := range m.metadataCommentsForKey(metadata, key) {
			out.WriteString(comment)
			out.WriteString("\n")
		}
		for _, comment := range filterMetadataComments(b.keyComments[key]) {
			out.WriteString(comment)
			out.WriteString("\n")
		}
		keyJSON, err := marshalJSONNoHTMLEscape(key)
		if err != nil {
			return "", err
		}
		out.Write(keyJSON)
		out.WriteString(":\n")
		for _, loc := range ordered {
			for _, comment := range b.localeComments[key][loc] {
				out.WriteString("  ")
				out.WriteString(comment)
				out.WriteString("\n")
			}
			out.WriteString("  ")
			out.WriteString(loc)
			out.WriteString(":\n")
			valueJSON, err := marshalJSONNoHTMLEscape(b.locales[loc][key])
			if err != nil {
				return "", err
			}
			out.WriteString("    ")
			out.Write(valueJSON)
			out.WriteString("\n")
		}
	}
	if len(b.trailing) > 0 {
		if out.Len() > 0 {
			out.WriteString("\n")
		}
		for _, comment := range b.trailing {
			out.WriteString(comment)
			out.WriteString("\n")
		}
	}
	return out.String(), nil
}

func writeStringFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func (m *Manager) writeLocaleBundle(path, locale string, translations map[string]string) error {
	b, err := parseLocaleBundle(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		b = &localeBundle{
			locales:        map[string]map[string]string{},
			keyComments:    map[string][]string{},
			localeComments: map[string]map[string][]string{},
		}
	}
	if b.locales[locale] == nil {
		b.locales[locale] = map[string]string{}
		b.order = append(b.order, locale)
	}
	b.locales[locale] = translations
	content, err := m.formatLocaleBundle(b)
	if err != nil {
		return err
	}
	return writeStringFile(path, content)
}

type localeSplit struct {
	translations map[string]string
	comments     map[string][]string
}

func parseLocaleSplit(path string) (*localeSplit, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := &localeSplit{translations: map[string]string{}, comments: map[string][]string{}}
	var pending []string
	currentKey := ""
	for i, line := range strings.Split(string(raw), "\n") {
		lineNo := i + 1
		rawLine := strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			if currentKey == "" {
				pending = append(pending, trimmed)
			}
			continue
		}
		if len(rawLine) == len(strings.TrimLeft(rawLine, " \t")) {
			m := bundleKeyLinePattern.FindStringSubmatch(trimmed)
			if m == nil {
				return nil, fmt.Errorf("%s:%d: expected quoted message tag \"UNID\"", path, lineNo)
			}
			var key string
			if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &key); err != nil {
				return nil, fmt.Errorf("%s:%d: invalid message tag: %w", path, lineNo, err)
			}
			currentKey = key
			if len(pending) > 0 {
				s.comments[key] = append([]string(nil), pending...)
				pending = nil
			}
			continue
		}
		if currentKey == "" {
			return nil, fmt.Errorf("%s:%d: translation value before any message tag", path, lineNo)
		}
		if !strings.HasPrefix(rawLine, "  ") || strings.HasPrefix(rawLine, "   ") || strings.HasPrefix(rawLine, "  \t") {
			return nil, fmt.Errorf("%s:%d: translation value must be indented exactly 2 spaces", path, lineNo)
		}
		var value string
		if err := json.Unmarshal([]byte(trimmed), &value); err != nil {
			return nil, fmt.Errorf("%s:%d: invalid double-quoted translation value: %w", path, lineNo, err)
		}
		if _, dup := s.translations[currentKey]; dup {
			return nil, fmt.Errorf("%s:%d: duplicate translation for tag %s", path, lineNo, currentKey)
		}
		s.translations[currentKey] = value
		currentKey = ""
	}
	return s, nil
}

func (m *Manager) writeLocaleSplitWithComments(path string, translations map[string]string, comments map[string][]string) error {
	keySet := map[string]bool{}
	for key := range translations {
		keySet[key] = true
	}
	keys := m.orderedLocaleTags(keySet)
	metadata := m.localeMetadataContext()
	var out strings.Builder
	for i, key := range keys {
		if i > 0 {
			out.WriteString("\n")
		}
		for _, comment := range m.metadataCommentsForKey(metadata, key) {
			out.WriteString(comment)
			out.WriteString("\n")
		}
		for _, comment := range filterMetadataComments(comments[key]) {
			out.WriteString(comment)
			out.WriteString("\n")
		}
		keyJSON, err := marshalJSONNoHTMLEscape(key)
		if err != nil {
			return err
		}
		valueJSON, err := marshalJSONNoHTMLEscape(translations[key])
		if err != nil {
			return err
		}
		out.Write(keyJSON)
		out.WriteString(":\n  ")
		out.Write(valueJSON)
		out.WriteString("\n")
	}
	return writeStringFile(path, out.String())
}

func (m *Manager) writeLocaleSplit(path string, translations map[string]string) error {
	comments := map[string][]string{}
	if parsed, err := parseLocaleSplit(path); err == nil {
		comments = parsed.comments
	}
	return m.writeLocaleSplitWithComments(path, translations, comments)
}

func hashComment(c string) string {
	c = strings.TrimSpace(c)
	if strings.HasPrefix(c, "//") {
		return "#" + strings.TrimPrefix(c, "//")
	}
	return c
}

func jsonComment(c string) string {
	c = strings.TrimSpace(c)
	if strings.HasPrefix(c, "#") {
		return "//" + strings.TrimPrefix(c, "#")
	}
	return c
}

func writeLocaleJSONWithComments(path string, translations map[string]string, comments map[string][]string) error {
	keys := make([]string, 0, len(translations))
	for key := range translations {
		keys = append(keys, key)
	}
	shuffledKeyOrder(keys)
	var b strings.Builder
	if len(keys) == 0 {
		b.WriteString("{}\n")
		return writeStringFile(path, b.String())
	}
	b.WriteString("{\n")
	for i, key := range keys {
		if i > 0 {
			b.WriteString("\n")
		}
		for _, comment := range comments[key] {
			b.WriteString("  ")
			b.WriteString(jsonComment(comment))
			b.WriteString("\n")
		}
		keyJSON, err := marshalJSONNoHTMLEscape(key)
		if err != nil {
			return err
		}
		valueJSON, err := marshalJSONNoHTMLEscape(translations[key])
		if err != nil {
			return err
		}
		b.WriteString("  ")
		b.Write(keyJSON)
		b.WriteString(": ")
		b.Write(valueJSON)
		if i < len(keys)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	return writeStringFile(path, b.String())
}

func writeLocaleJSON(path string, translations map[string]string) error {
	comments := map[string][]string{}
	if raw, err := os.ReadFile(path); err == nil {
		comments = localeFileComments(raw)
	}
	keys := make([]string, 0, len(translations))
	for key := range translations {
		keys = append(keys, key)
	}
	shuffledKeyOrder(keys)
	var b strings.Builder
	if len(keys) == 0 {
		b.WriteString("{}\n")
		return os.WriteFile(path, []byte(b.String()), 0o644)
	}
	b.WriteString("{\n")
	for i, key := range keys {
		if i > 0 {
			b.WriteString("\n")
		}
		for _, comment := range comments[key] {
			b.WriteString("  ")
			b.WriteString(comment)
			b.WriteString("\n")
		}
		keyJSON, err := marshalJSONNoHTMLEscape(key)
		if err != nil {
			return err
		}
		valueJSON, err := marshalJSONNoHTMLEscape(translations[key])
		if err != nil {
			return err
		}
		b.WriteString("  ")
		b.Write(keyJSON)
		b.WriteString(": ")
		b.Write(valueJSON)
		if i < len(keys)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// loadLocales reads the authoritative locale source in dir: aggregate
// all.i18n/bundle.i18n when present, otherwise split <locale>.i18n files and
// legacy JSON/JSONC files. Split .i18n files override same-named JSON files.
func loadLocales(dir string) (map[string]map[string]string, error) {
	if _, err := os.ReadDir(dir); err != nil {
		return nil, err
	}
	if bundle := localeBundlePath(dir); bundle != "" {
		parsed, err := parseLocaleBundle(bundle)
		if err != nil {
			return nil, err
		}
		return parsed.locales, nil
	}
	locales := map[string]map[string]string{}
	for _, locale := range legacyJSONLocales(dir) {
		raw, err := os.ReadFile(filepath.Join(dir, locale+".json"))
		if err != nil {
			return nil, err
		}
		stripped, err := stripJSONComments(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid locale file %s.json: %w", locale, err)
		}
		translations := map[string]string{}
		if err := json.Unmarshal(stripped, &translations); err != nil {
			return nil, fmt.Errorf("invalid locale file %s.json: %w", locale, err)
		}
		locales[locale] = translations
	}
	for _, path := range localeSplitFiles(dir) {
		locale := strings.TrimSuffix(filepath.Base(path), ".i18n")
		parsed, err := parseLocaleSplit(path)
		if err != nil {
			return nil, err
		}
		locales[locale] = parsed.translations
	}
	return locales, nil
}

func (m *Manager) writeLocale(locale string, translations map[string]string) error {
	dir := m.localesDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if bundle := localeBundlePath(dir); bundle != "" {
		return m.writeLocaleBundle(bundle, locale, translations)
	}
	if len(localeSplitFiles(dir)) > 0 {
		return m.writeLocaleSplit(filepath.Join(dir, locale+".i18n"), translations)
	}
	if len(legacyJSONLocales(dir)) > 0 {
		if strings.EqualFold(strings.TrimSpace(m.LocaleFormat), "i18n") {
			return fmt.Errorf("locale_format is i18n but legacy JSON locale files exist; convert first with: ain convert --to i18n --layout bundle --replace")
		}
		return writeLocaleJSON(filepath.Join(dir, locale+".json"), translations)
	}
	switch strings.ToLower(strings.TrimSpace(m.LocaleFormat)) {
	case "i18n":
		if strings.ToLower(strings.TrimSpace(m.LocaleLayout)) == "split" {
			return m.writeLocaleSplit(filepath.Join(dir, locale+".i18n"), translations)
		}
		return m.writeLocaleBundle(filepath.Join(dir, "all.i18n"), locale, translations)
	case "json":
		return writeLocaleJSON(filepath.Join(dir, locale+".json"), translations)
	}
	return writeLocaleJSON(filepath.Join(dir, locale+".json"), translations)
}
