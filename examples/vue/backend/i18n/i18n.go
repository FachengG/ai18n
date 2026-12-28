// Package i18n is a minimal Go runtime for the Mini Vending example catalog.
// It embeds the generated manifest and locale JSON (JSONC comments allowed),
// translates generated variables and semantic keys, and falls back to the
// primary locale for unsupported requests.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed manifest.json generated/locales/*.json
var catalogFS embed.FS

// MessageKey identifies a generated catalog message. Non-zero values come only
// from the generated variables in messages_gen.go, so raw string literals
// cannot be passed to M and stale references fail compilation.
type MessageKey struct {
	source string
	tag    string
}

// M returns the stable tag for a generated key (duplicate-source safe).
func M(key MessageKey) string { return key.tag }

// Text returns the primary-language canonical source text for a generated key.
func Text(key MessageKey) string { return key.source }

// Source is an alias for Text; it returns the primary-language canonical source text.
func Source(key MessageKey) string { return key.source }

type manifestDoc struct {
	SourceLocale string `json:"source_locale"`
	Messages     []struct {
		Tag       string `json:"tag"`
		Source    string `json:"source"`
		Key       string `json:"key"`
		Namespace string `json:"namespace"`
	} `json:"messages"`
}

var (
	sourceLocale string
	tagBySource  = map[string]string{}
	tagByKey     = map[string]string{}
	knownTags    = map[string]bool{}
	locales      = map[string]map[string]string{}
	localeNames  []string
)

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
		knownTags[msg.Tag] = true
		tagBySource[msg.Source] = msg.Tag
		if msg.Key != "" {
			tagByKey[msg.Key] = msg.Tag
		}
	}
	entries, err := catalogFS.ReadDir("generated/locales")
	if err != nil {
		panic(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		raw, err := catalogFS.ReadFile("generated/locales/" + entry.Name())
		if err != nil {
			panic(err)
		}
		stripped, err := stripJSONComments(raw)
		if err != nil {
			panic(err)
		}
		var messages map[string]string
		if err := json.Unmarshal(stripped, &messages); err != nil {
			panic(err)
		}
		locales[name] = messages
		localeNames = append(localeNames, name)
	}
	sort.Strings(localeNames)
}

// SourceLocale returns the catalog's primary locale.
func SourceLocale() string { return sourceLocale }

// Locales returns the available locale tags in sorted order.
func Locales() []string { return append([]string(nil), localeNames...) }

// Catalogs returns a copy of all locale tag maps (used by /api/i18n).
func Catalogs() map[string]map[string]string {
	out := make(map[string]map[string]string, len(locales))
	for name, values := range locales {
		copied := make(map[string]string, len(values))
		for tag, text := range values {
			copied[tag] = text
		}
		out[name] = copied
	}
	return out
}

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
	for _, name := range localeNames {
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

// translateTag resolves a stable locale tag for a request locale.
func translateTag(locale, tag string) string {
	locale = Normalize(locale)
	if text := locales[locale][tag]; text != "" {
		return text
	}
	if text := locales[sourceLocale][tag]; text != "" {
		return text
	}
	return tag
}

// Translate localizes a canonical source message for locale, typically called
// as i18n.Translate(locale, i18n.M(i18n.EN_...)).
func Translate(locale, value string) string {
	if knownTags[value] {
		return translateTag(locale, value)
	}
	tag, ok := tagBySource[value]
	if !ok {
		return value
	}
	return translateTag(locale, tag)
}

// FormatMessage replaces {name} placeholders; unknown placeholders stay intact.
func FormatMessage(text string, params map[string]string) string {
	if len(params) == 0 {
		return text
	}
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		text = strings.ReplaceAll(text, "{"+key+"}", params[key])
	}
	return text
}

// TranslateMessage localizes a generated MessageKey (EN_... variable), with
// optional {name} placeholders.
func TranslateMessage(locale string, key MessageKey, params map[string]string) string {
	return FormatMessage(Translate(locale, M(key)), params)
}

// TranslateKey resolves a semantic message key (manifest key) for locale.
func TranslateKey(locale, key string, params map[string]string) string {
	tag, ok := tagByKey[key]
	if !ok {
		return key
	}
	return FormatMessage(translateTag(locale, tag), params)
}
