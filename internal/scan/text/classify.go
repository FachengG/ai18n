package text

import (
	"regexp"
	"strings"
	"unicode"
)

var dottedKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)+$`)

// LooksLikeUserText reports whether value looks like user-facing copy: it is
// at least two characters long, contains a letter, and does not start with a
// URL scheme, MIME type, JSON pointer, color, or path prefix.
func LooksLikeUserText(value string) bool {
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

var codeKeywords = map[string]bool{
	"true": true, "false": true, "null": true, "undefined": true, "none": true,
	"return": true, "break": true, "continue": true, "const": true, "let": true,
	"var": true, "function": true, "class": true, "import": true, "export": true,
}

// LooksLikeCode reports whether value has the shape of source code, a format
// token or an identifier rather than user-facing copy.
func LooksLikeCode(value string) bool {
	if strings.ContainsAny(value, "\n\r") {
		return true
	}
	for _, bad := range []string{"=>", "&&", "||", "::", "()", "[]", "{}", "<?", "?>", "${", "==", "!=", "++", "--"} {
		if strings.Contains(value, bad) {
			return true
		}
	}
	for i := 0; i < len(value); i++ {
		if value[i] != '$' {
			continue
		}
		// $ident/$_name is code-like, while currency copy such as "$5"
		// remains user-facing text.
		if i+1 < len(value) {
			next := value[i+1]
			if (next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z') || next == '_' {
				return true
			}
		}
	}
	if LooksLikeDateTimeFormatToken(value) {
		return true
	}
	if codeKeywords[strings.TrimSpace(value)] {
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

// LooksLikeDateTimeFormatToken reports whether value is a date/time format
// template such as YYYY-MM-DD, MM/YY, HH:mm or YYYY年MM月 rather than
// user-facing copy. Placeholders are the Y/M/D/H/S family; separators may be
// punctuation, spaces or CJK date units.
func LooksLikeDateTimeFormatToken(value string) bool {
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

var mixedTextHTMLEntityPattern = regexp.MustCompile(`&(?:nbsp|amp|lt|gt|quot|apos|#\d+|#x[0-9A-Fa-f]+);`)

var technicalMixedUnitTokens = map[string]bool{
	"px": true, "em": true, "rem": true, "vh": true, "vw": true, "ms": true,
	"kg": true, "km": true, "cm": true, "mm": true,
	"hz": true, "khz": true, "mhz": true, "ghz": true, "db": true, "deg": true,
	"min": true, "hr": true, "bpm": true, "kcal": true, "mi": true, "ft": true, "ml": true, "spm": true,
	"mg": true, "yd": true, "lb": true, "oz": true,
	"s": true, "m": true, "g": true,
	"mmhg": true, "rpm": true, "spo2": true, "mmol": true, "reps": true, "sets": true,
	"l": true, "dl": true, "mcg": true, "iu": true, "kph": true, "mph": true,
}

// technicalMixedUnitSpellings maps unambiguous mixed-case/uppercase unit
// spellings to their canonical lowercase token. Ambiguous short labels such as
// HR/Mi/ML are intentionally not listed and stay potential copy.
var technicalMixedUnitSpellings = map[string]string{
	"L":   "l",
	"spO": "spo2", // word extraction stops at the digit in spO2
}

// ResolveMixedUnitTokens returns the effective mixed-text unit token set:
// built-in lowercase tokens plus project add entries minus remove entries
// (lowercase trimmed; remove wins over add).
func ResolveMixedUnitTokens(add, remove []string) map[string]bool {
	out := make(map[string]bool, len(technicalMixedUnitTokens)+len(add))
	for k := range technicalMixedUnitTokens {
		out[k] = true
	}
	for _, raw := range add {
		token := strings.ToLower(strings.TrimSpace(raw))
		if token != "" {
			out[token] = true
		}
	}
	for _, raw := range remove {
		delete(out, strings.ToLower(strings.TrimSpace(raw)))
	}
	return out
}

// isTechnicalMixedUnit matches lowercase unit tokens plus unambiguous
// mixed-case spellings starting lowercase (for example mL, mmHg, dL).
// Uppercase/title-case short variants such as HR/Mi/ML stay potential copy.
func isTechnicalMixedUnit(units map[string]bool, word string) bool {
	if word == "" {
		return false
	}
	key := strings.ToLower(word)
	if alias, ok := technicalMixedUnitSpellings[word]; ok {
		key = alias
	} else if word != key {
		if !technicalUnitStartsLowerMixedCase(word) {
			return false
		}
	}
	if units == nil {
		return technicalMixedUnitTokens[key]
	}
	return units[key]
}

// technicalUnitStartsLowerMixedCase accepts camelCase unit spellings such as
// mL/mmHg/spO while rejecting all-caps (HR/ML) and title-case (Mi/FT) tokens.
func technicalUnitStartsLowerMixedCase(word string) bool {
	runes := []rune(word)
	if len(runes) < 2 {
		return false
	}
	hasUpper := false
	for _, r := range runes {
		if unicode.IsUpper(r) {
			hasUpper = true
			break
		}
	}
	if !hasUpper {
		return false
	}
	return unicode.IsLower(runes[0])
}

// isTechnicalMixedUnitExpression matches compound/ratio unit expressions
// such as mL/kg/min, min/km, mmol/L or 100mg/kg where every alphabetic word is
// a known technical unit.
func isTechnicalMixedUnitExpression(units map[string]bool, cleaned string, words []string) bool {
	if len(words) < 2 || !strings.Contains(cleaned, "/") {
		return false
	}
	for _, w := range words {
		if !isTechnicalMixedUnit(units, w) {
			return false
		}
	}
	return true
}

// LooksLikeTechnicalMixedTextFragment reports whether a static text run
// adjacent to JSX/Vue interpolation is a technical fragment rather than copy:
// single-letter/version/separator fragments such as "B · v", "· v", "(v",
// "bp/", "bp ·", "mm）", "· UV", or masked identifiers such as "ldr_••••".
// Multi-letter words, CJK copy (including single-character CJK words such as
// "元"/"共"/"个"), and copy-like short words separated by punctuation (for
// example "OK/No") are kept unless masked. Single-word short separator
// fragments are filtered; HTML entities such as "&nbsp;" are ignored.
func LooksLikeTechnicalMixedTextFragment(value string) bool {
	return LooksLikeTechnicalMixedTextFragmentWithUnits(value, nil)
}

// LooksLikeTechnicalMixedTextFragmentWithUnits is LooksLikeTechnicalMixedTextFragment
// with a project-resolved unit token set (nil uses built-in defaults).
func LooksLikeTechnicalMixedTextFragmentWithUnits(value string, units map[string]bool) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return true
	}
	cleaned := mixedTextHTMLEntityPattern.ReplaceAllString(v, " ")
	maxWord, cur := 0, 0
	hasCJK := false
	var words []string
	var curWord strings.Builder
	flushWord := func() {
		if cur == 0 {
			return
		}
		words = append(words, curWord.String())
		curWord.Reset()
		cur = 0
	}
	for _, r := range cleaned {
		if unicode.IsLetter(r) {
			cur++
			curWord.WriteRune(r)
			if cur > maxWord {
				maxWord = cur
			}
			if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
				unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
				hasCJK = true
			}
		} else {
			flushWord()
		}
	}
	flushWord()
	if maxWord < 2 && !hasCJK {
		return true
	}
	if !hasCJK && len(words) == 1 && isTechnicalMixedUnit(units, words[0]) {
		return true
	}
	if !hasCJK && isTechnicalMixedUnitExpression(units, cleaned, words) {
		return true
	}
	if strings.Contains(cleaned, "_") && !strings.ContainsAny(cleaned, " \t\r\n") {
		if strings.ContainsAny(cleaned, "•*…●■◦") {
			return true
		}
	}
	hasTechnicalSep := false
	for _, r := range cleaned {
		switch r {
		case '·', '/', '(', ')', '（', '）', '°', '%', '±', '×', '=', '~', '|', ':', '@', '#', '&', '$', '€', '£', '¥', '→', '←', '•':
			hasTechnicalSep = true
		}
		if hasTechnicalSep {
			break
		}
	}
	if hasTechnicalSep && !hasCJK {
		allShort := true
		for _, w := range words {
			if len([]rune(w)) > 2 {
				allShort = false
				break
			}
		}
		if allShort {
			// A single short word with a technical separator (e.g. "bp ·",
			// "bp/", "mm）", "· UV"), or a unit/single-letter token pair
			// ("bp · v", "ms · v", "100px/s"), is technical. Copy-like
			// two-letter pairs such as "OK/No" and "Hi/By" are preserved.
			if len(words) < 2 {
				return true
			}
			for _, w := range words {
				if len([]rune(w)) <= 1 || isTechnicalMixedUnit(units, w) {
					return true
				}
			}
		}
	}
	return false
}

// LooksLikeCodeForBranchCopy reports whether value looks like code even after
// stripping top-level logical OR/AND fallback operators, so `mode === 'x' ?`
// style conditions are rejected while `'Hello' || 'World'` remains copy.
func LooksLikeCodeForBranchCopy(value string) bool {
	if !LooksLikeCode(value) {
		return false
	}
	if strings.Contains(value, "||") || strings.Contains(value, "&&") {
		cleaned := strings.ReplaceAll(strings.ReplaceAll(value, "||", " "), "&&", " ")
		return LooksLikeCode(cleaned)
	}
	return true
}

// LooksLikeTechnicalLiteral reports whether a literal is empty, a locale code
// or a dotted key (for example user.name or i18n.title).
func LooksLikeTechnicalLiteral(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return true
	}
	if IsLocaleCode(v) {
		return true
	}
	if !strings.ContainsAny(v, " \t\r\n") && dottedKeyPattern.MatchString(v) {
		return true
	}
	return false
}
