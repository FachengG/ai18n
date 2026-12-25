// Package i18n is a minimal Go runtime for the demo catalog. It embeds the
// generated manifest and locale JSON files, translates generated MessageKey
// variables, and falls back to the primary locale for unsupported requests.
package i18n

import (
	"embed"
	"encoding/json"
	"path/filepath"
	"strings"
)

//go:embed manifest.json locales/*.json
var catalogFS embed.FS

// MessageKey identifies a generated catalog message. Non-zero values come only
// from the generated M_* variables in messages_gen.go, so raw string
// literals cannot be passed to M and stale references fail compilation.
type MessageKey struct{ source string }

// M returns the primary-language canonical source text for a generated key.
func M(key MessageKey) string { return key.source }

type manifestDoc struct {
	SourceLocale string `json:"source_locale"`
	Messages     []struct {
		Tag    string `json:"tag"`
		Source string `json:"source"`
	} `json:"messages"`
}

var (
	sourceLocale string
	tagBySource  = map[string]string{}
	locales      = map[string]map[string]string{}
	localeNames  []string
)

func init() {
	raw, err := catalogFS.ReadFile("manifest.json")
	if err != nil {
		panic(err)
	}
	var doc manifestDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		panic(err)
	}
	sourceLocale = doc.SourceLocale
	for _, msg := range doc.Messages {
		tagBySource[msg.Source] = msg.Tag
	}
	entries, err := catalogFS.ReadDir("locales")
	if err != nil {
		panic(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		raw, err := catalogFS.ReadFile("locales/" + entry.Name())
		if err != nil {
			panic(err)
		}
		var messages map[string]string
		if err := json.Unmarshal(raw, &messages); err != nil {
			panic(err)
		}
		locales[name] = messages
		localeNames = append(localeNames, name)
	}
}

// SourceLocale returns the catalog's primary locale.
func SourceLocale() string { return sourceLocale }

// Locales returns the available locale tags.
func Locales() []string { return append([]string(nil), localeNames...) }

// Normalize maps an Accept-Language or account locale to a catalog locale,
// falling back to the primary locale.
func Normalize(requested string) string {
	requested = strings.TrimSpace(requested)
	if comma := strings.IndexByte(requested, ','); comma >= 0 {
		requested = requested[:comma]
	}
	if semi := strings.IndexByte(requested, ';'); semi >= 0 {
		requested = requested[:semi]
	}
	requested = strings.TrimSpace(strings.ReplaceAll(requested, "_", "-"))
	if _, ok := locales[requested]; ok {
		return requested
	}
	lower := strings.ToLower(requested)
	for name := range locales {
		if strings.ToLower(name) == lower {
			return name
		}
	}
	base := strings.SplitN(lower, "-", 2)[0]
	if base != "" {
		for _, name := range localeNames {
			if strings.HasPrefix(strings.ToLower(name), base+"-") {
				return name
			}
		}
	}
	return sourceLocale
}

// Translate localizes a canonical source message for locale, typically called
// as i18n.Translate(locale, i18n.M(i18n.M_EN_...)). Unknown locales and missing
// translations fall back to the primary locale, then to the source text.
func Translate(locale, source string) string {
	locale = Normalize(locale)
	tag, ok := tagBySource[source]
	if !ok {
		return source
	}
	if text := locales[locale][tag]; text != "" {
		return text
	}
	if text := locales[sourceLocale][tag]; text != "" {
		return text
	}
	return source
}
