package core

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var appleStringsTableNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// appleStringsTableName validates/normalizes opts.Class (default "Localizable";
// e.g. "InfoPlist"). Returns an error for empty/invalid table names containing
// path separators or characters outside [A-Za-z0-9_.-].
//
// It accepts either CodegenOptions or a raw class string so config validation
// and rendering can share the same rules.
func appleStringsTableName[T string | CodegenOptions](value T) (string, error) {
	var raw string
	switch v := any(value).(type) {
	case CodegenOptions:
		raw = v.Class
	case string:
		raw = v
	}
	if raw == "" {
		return "Localizable", nil
	}
	table := strings.TrimSpace(raw)
	if table == "" {
		return "", fmt.Errorf("invalid apple_strings table name %q (must not be blank)", raw)
	}
	if !appleStringsTableNamePattern.MatchString(table) || table == "." || table == ".." {
		return "", fmt.Errorf("invalid apple_strings table name %q (allowed characters: letters, digits, '_', '.', '-')", raw)
	}
	return table, nil
}

// validAppleLocaleDir reports whether dir is a safe single locale directory
// name (no path separators or "." / "..").
func validAppleLocaleDir(dir string) bool {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" || trimmed != dir || trimmed == "." || trimmed == ".." {
		return false
	}
	return appleStringsTableNamePattern.MatchString(trimmed)
}

// normalizeLocaleLookupKey normalizes a locale tag for case/underscore
// insensitive locale_dirs lookup and duplicate validation.
func normalizeLocaleLookupKey(locale string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(locale), "_", "-"))
}

// appleStringsLocaleDir returns the output locale directory for locale:
// explicit opts.LocaleDirs mapping first, then built-in Apple aliases for
// directory output (en-US -> en, zh-CN -> zh-Hans, zh-TW -> zh-Hant, ja-JP ->
// ja, ...).
func appleStringsLocaleDir(locale string, mapping map[string]string) string {
	trimmed := strings.TrimSpace(locale)
	if mapping != nil {
		if mapped, ok := mapping[trimmed]; ok && strings.TrimSpace(mapped) != "" {
			return strings.TrimSpace(mapped)
		}
		normalized := strings.ReplaceAll(trimmed, "_", "-")
		for key, mapped := range mapping {
			if strings.EqualFold(strings.ReplaceAll(strings.TrimSpace(key), "_", "-"), normalized) && strings.TrimSpace(mapped) != "" {
				return strings.TrimSpace(mapped)
			}
		}
	}
	normalized := strings.ReplaceAll(trimmed, "_", "-")
	parts := strings.Split(normalized, "-")
	if len(parts) == 0 || parts[0] == "" {
		return trimmed
	}
	lang := strings.ToLower(parts[0])
	if lang == "zh" {
		script := ""
		region := ""
		for _, part := range parts[1:] {
			lower := strings.ToLower(part)
			switch lower {
			case "hans", "hant":
				script = lower
			default:
				if len(part) == 2 {
					region = strings.ToUpper(part)
				}
			}
		}
		if script == "hant" {
			return "zh-Hant"
		}
		if script == "hans" {
			return "zh-Hans"
		}
		if region == "TW" || region == "HK" || region == "MO" {
			return "zh-Hant"
		}
		return "zh-Hans"
	}
	for _, part := range parts[1:] {
		if len(part) == 4 {
			return lang + "-" + strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
		}
	}
	return lang
}

// renderAppleStringsFiles renders all .strings files for the apple_strings
// target. It returns a map from resolved absolute output path to file content.
//   - opts.Output is required: if it contains "{locale}" or "{locale_dir}" it
//     is a file pattern resolved against m.Root, otherwise it is a directory
//     and files go to <Output>/<locale-dir>.lproj/<Table>.strings where
//     locale-dir comes from opts.LocaleDirs or built-in Apple aliases
//     (en-US -> en, zh-CN -> zh-Hans, zh-TW -> zh-Hant, ja-JP -> ja, ...).
//   - opts.Class selects the strings table name (default "Localizable"; use
//     "InfoPlist" for InfoPlist.strings).
//   - When two locales resolve to the same output path (for example en-US and
//     en-GB both using the built-in "en" alias), rendering fails; set
//     opts.LocaleDirs to distinguish them.
//   - opts.Locale, when non-empty, restricts output to that single locale
//     (error if locale missing).
//   - messages are the already-filtered messages in catalog order; keys use
//     msg.StringsKey when set, else msg.Key, else msg.Tag; duplicate keys are
//     an error.
//   - locale values come from loadLocales(m.localesDir()); source locale uses
//     msg.Source; other locales use the translation value, falling back to
//     msg.Source when the translation is missing/empty.
//   - Locale ordering: primary locale first, then remaining locales sorted (or
//     m.LocaleOrder where present).
func (m *Manager) renderAppleStringsFiles(doc Manifest, opts CodegenOptions, messages []ManifestMessage) (map[string]string, error) {
	if strings.TrimSpace(opts.Output) == "" {
		return nil, fmt.Errorf("apple_strings output path is required")
	}
	table, err := appleStringsTableName(opts)
	if err != nil {
		return nil, err
	}
	seenLocaleDirs := map[string]string{}
	for locale, dir := range opts.LocaleDirs {
		if !validLocaleTag(strings.TrimSpace(locale)) {
			return nil, fmt.Errorf("apple_strings: locale_dirs has invalid locale %q", locale)
		}
		normalized := normalizeLocaleLookupKey(locale)
		if prev, dup := seenLocaleDirs[normalized]; dup {
			return nil, fmt.Errorf("apple_strings: locale_dirs keys %q and %q normalize to the same locale", prev, locale)
		}
		seenLocaleDirs[normalized] = locale
		if !validAppleLocaleDir(dir) {
			return nil, fmt.Errorf("apple_strings: locale_dirs value %q is not a valid locale directory name", dir)
		}
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return nil, err
	}

	type appleStringsEntry struct {
		key     string
		tag     string
		source  string
		comment string
	}
	entries := make([]appleStringsEntry, 0, len(messages))
	seenKeys := make(map[string]bool, len(messages))
	for _, msg := range messages {
		key := strings.TrimSpace(msg.StringsKey)
		if key == "" {
			key = msg.Key
		}
		if key == "" {
			key = msg.Tag
		}
		if seenKeys[key] {
			return nil, fmt.Errorf("apple_strings: duplicate key %q", key)
		}
		seenKeys[key] = true
		entries = append(entries, appleStringsEntry{
			key:     key,
			tag:     msg.Tag,
			source:  msg.Source,
			comment: sanitizeAppleStringsComment(msg.Source),
		})
	}

	localeSet := make(map[string]bool, len(locales))
	for name := range locales {
		localeSet[name] = true
	}
	primary := doc.SourceLocale
	if primary == "" {
		primary = m.ResolveSourceLocale()
	}

	var names []string
	if requested := strings.TrimSpace(opts.Locale); requested != "" {
		if !localeSet[requested] {
			return nil, fmt.Errorf("apple_strings: locale %q not found", requested)
		}
		names = []string{requested}
	} else {
		names = m.appleStringsLocaleOrder(primary, localeSet)
	}

	pattern := opts.Output
	usePattern := strings.Contains(pattern, "{locale}") || strings.Contains(pattern, "{locale_dir}")
	outDir := ""
	if !usePattern {
		outDir = m.resolveAppleStringsPath(pattern)
	}

	files := make(map[string]string, len(names))
	pathLocales := make(map[string]string, len(names))
	for _, locale := range names {
		var b strings.Builder
		b.WriteString("// Code generated by ai18n for apple_strings. DO NOT EDIT.\n")
		fmt.Fprintf(&b, "// ai18n schema=1 seed=%s version=%s\n", doc.Seed, m.generatorVersion())
		for _, entry := range entries {
			b.WriteByte('\n')
			fmt.Fprintf(&b, "/* %s */\n", entry.comment)
			value := entry.source
			if locale != primary {
				if translated := locales[locale][entry.tag]; strings.TrimSpace(translated) != "" {
					value = translated
				}
			}
			fmt.Fprintf(&b, "\"%s\" = \"%s\";\n", escapeAppleStrings(entry.key), escapeAppleStrings(value))
		}

		var outputPath string
		if usePattern {
			expanded := strings.ReplaceAll(pattern, "{locale}", locale)
			expanded = strings.ReplaceAll(expanded, "{locale_dir}", appleStringsLocaleDir(locale, opts.LocaleDirs))
			outputPath = m.resolveAppleStringsPath(expanded)
		} else {
			outputPath = filepath.Join(outDir, appleStringsLocaleDir(locale, opts.LocaleDirs)+".lproj", table+".strings")
		}
		if prev, exists := pathLocales[outputPath]; exists && prev != locale {
			return nil, fmt.Errorf("apple_strings: locales %s and %s map to the same output path %s; set locale_dirs to give them distinct locale directories", prev, locale, outputPath)
		}
		pathLocales[outputPath] = locale
		files[outputPath] = b.String()
	}
	return files, nil
}

// appleStringsLocaleOrder returns the deterministic locale output order: the
// primary locale first, then m.LocaleOrder entries present in localeSet, then
// the remaining locales sorted.
func (m *Manager) appleStringsLocaleOrder(primary string, localeSet map[string]bool) []string {
	out := make([]string, 0, len(localeSet))
	seen := make(map[string]bool, len(localeSet))
	add := func(locale string) {
		if locale == "" || seen[locale] || !localeSet[locale] {
			return
		}
		seen[locale] = true
		out = append(out, locale)
	}
	if primary == "" {
		primary = m.ResolveSourceLocale()
	}
	add(primary)
	for _, locale := range m.LocaleOrder {
		add(strings.TrimSpace(locale))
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

// resolveAppleStringsPath resolves p against the manager root using the same
// path convention as other codegen targets (relative when root is relative).
func (m *Manager) resolveAppleStringsPath(p string) string {
	return m.resolve(p)
}

// escapeAppleStrings escapes a .strings key or value: backslash, double quote,
// newline, carriage return and tab.
func escapeAppleStrings(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// sanitizeAppleStringsComment makes source text safe for a /* ... */ comment:
// newlines become spaces and "*/" is broken up.
func sanitizeAppleStringsComment(source string) string {
	replacer := strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ", "*/", "* /")
	return replacer.Replace(source)
}
