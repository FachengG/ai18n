// Package text provides pure, parser-independent text classification helpers
// used by the scan engine to decide whether a JavaScript/TypeScript/Vue
// literal is user-facing copy or technical/structural text. It has no
// dependency on internal/catalog, the parser or the scanner orchestration.
package text

import "strings"

// commonLocaleCodes are the primary language subtags accepted by IsLocaleCode.
var commonLocaleCodes = map[string]bool{
	"en": true, "zh": true, "ja": true, "ko": true, "fr": true, "de": true,
	"es": true, "it": true, "pt": true, "ru": true, "ar": true, "tr": true,
	"nl": true, "pl": true, "sv": true, "da": true, "fi": true, "cs": true,
	"el": true, "he": true, "th": true, "vi": true, "id": true, "ms": true,
	"uk": true, "ro": true, "hu": true, "bg": true, "sk": true, "hr": true,
}

// IsLocaleCode reports whether value is a locale code such as "en", "zh-CN",
// "zh_Hans", "en-US" or "es-419". The primary language subtag must be one of
// the common locale codes; following subtags must be 2 or 4 ASCII letters or
// 3 ASCII digits, separated by "-" or "_".
func IsLocaleCode(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return false
	}
	parts := strings.FieldsFunc(v, func(r rune) bool { return r == '-' || r == '_' })
	if len(parts) == 0 || strings.ContainsAny(v, " \t\r\n") {
		return false
	}
	// Reconstruct the segments so leading/trailing separators or empty
	// segments fail.
	suffixes := strings.Split(strings.ReplaceAll(v, "_", "-"), "-")
	if len(suffixes) != len(parts) {
		return false
	}
	if !commonLocaleCodes[strings.ToLower(suffixes[0])] {
		return false
	}
	for _, seg := range suffixes[1:] {
		if seg == "" {
			return false
		}
		ok := false
		switch {
		case len(seg) == 2 && isASCIILetters(seg):
			ok = true
		case len(seg) == 3 && isASCIIDigits(seg):
			ok = true
		case len(seg) == 4 && isASCIILetters(seg):
			ok = true
		}
		if !ok {
			return false
		}
	}
	return true
}

func isASCIILetters(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
			return false
		}
	}
	return len(s) > 0
}

func isASCIIDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

// SplitIdentifierTokens splits an identifier at underscores, hyphens and
// camelCase boundaries (an uppercase letter following a lowercase letter or
// digit). Other leading uppercase runs stay together, so "XMLHttpRequest"
// yields ["XMLHttp", "Request"].
func SplitIdentifierTokens(ident string) []string {
	var out []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			out = append(out, b.String())
			b.Reset()
		}
	}
	var prev rune
	for _, r := range ident {
		if r == '_' || r == '-' {
			flush()
			prev = 0
			continue
		}
		if prev != 0 && r >= 'A' && r <= 'Z' && (prev >= 'a' && prev <= 'z' || prev >= '0' && prev <= '9') {
			flush()
		}
		b.WriteRune(r)
		prev = r
	}
	flush()
	return out
}

// IdentifierHasLanguageToken reports whether an identifier contains a
// language-ish word token (lang/language/languages/locale/locales,
// case-insensitive). A single lowercase letter is treated as language-related
// to preserve the single-letter subject convention (for example `lang`
// abbreviated as `l`).
func IdentifierHasLanguageToken(ident string) bool {
	if len(ident) == 1 && ident[0] >= 'a' && ident[0] <= 'z' {
		return true
	}
	for _, token := range SplitIdentifierTokens(ident) {
		switch strings.ToLower(token) {
		case "lang", "language", "languages", "locale", "locales":
			return true
		}
	}
	return false
}
