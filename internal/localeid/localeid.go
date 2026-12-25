// Package localeid maps primary language subtags to short uppercase
// identifier tokens used as the language segment of generated variable names.
// Common world languages get familiar codes (en -> EN, zh -> CN, ja -> JP);
// unknown subtags fall back to their uppercased language subtag, and an empty
// locale falls back to XX. Any BCP-47-style locale is accepted by ai18n — this
// table only controls identifier readability, not validation.
package localeid

import "strings"

var codes = map[string]string{
	"af": "AF", "am": "AM", "ar": "AR", "az": "AZ", "bg": "BG", "bn": "BD",
	"bs": "BA", "ca": "CA", "cs": "CZ", "cy": "CY", "da": "DK", "de": "DE",
	"el": "GR", "en": "EN", "es": "ES", "et": "EE", "eu": "EU", "fa": "IR",
	"fi": "FI", "fr": "FR", "ga": "GA", "gd": "GD", "gl": "GL", "gu": "GU",
	"ha": "HA", "he": "HE", "hi": "HI", "hr": "HR", "hu": "HU", "hy": "HY",
	"id": "ID", "ig": "IG", "is": "IS", "it": "IT", "ja": "JP", "jv": "JV",
	"ka": "GE", "kk": "KZ", "km": "KH", "kn": "KN", "ko": "KR", "ku": "KU",
	"ky": "KG", "lo": "LA", "lt": "LT", "lv": "LV", "mk": "MK", "ml": "ML",
	"mn": "MN", "mr": "MR", "ms": "MY", "my": "MM", "ne": "NP", "nl": "NL",
	"no": "NO", "or": "OR", "pa": "PA", "pl": "PL", "ps": "PS", "pt": "PT",
	"ro": "RO", "ru": "RU", "rw": "RW", "si": "LK", "sk": "SK", "sl": "SI",
	"sn": "ZW", "so": "SO", "sq": "AL", "sr": "RS", "sv": "SV", "sw": "KE",
	"ta": "IN", "te": "TE", "tg": "TJ", "th": "TH", "tl": "PH", "tr": "TR",
	"uk": "UA", "ur": "PK", "uz": "UZ", "vi": "VI", "wuu": "WU", "xh": "ZA",
	"yo": "YO", "yue": "HK", "zh": "CN", "zu": "ZA",
}

// Code returns the uppercase identifier token for locale, derived from its
// language subtag (for example en-US -> EN, zh-CN -> CN, ja-JP -> JP).
func Code(locale string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(locale), "_", "-")
	lang := strings.ToLower(strings.SplitN(normalized, "-", 2)[0])
	if lang == "" {
		return "XX"
	}
	if code, ok := codes[lang]; ok {
		return code
	}
	var b strings.Builder
	for _, r := range strings.ToUpper(lang) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "XX"
	}
	return b.String()
}
