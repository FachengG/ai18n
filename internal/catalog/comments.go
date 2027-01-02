package catalog

import (
	"sort"
	"strconv"
	"strings"
)

// orderedCommentLocales returns the locale order used in generated code
// comments: the catalog primary locale first, then configured locale_order,
// then any remaining locales sorted alphabetically.
func orderedCommentLocales(doc Manifest, locales map[string]map[string]string, localeOrder []string) []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(locale string) {
		if locale == "" || seen[locale] {
			return
		}
		if locale != doc.SourceLocale {
			if _, ok := locales[locale]; !ok {
				return
			}
		}
		seen[locale] = true
		out = append(out, locale)
	}
	add(doc.SourceLocale)
	for _, locale := range localeOrder {
		add(strings.TrimSpace(locale))
	}
	rest := make([]string, 0, len(locales))
	for locale := range locales {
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

// commentTranslations formats the primary source and every known locale
// translation as a single-line suffix for generated code comments, for example
// `en-US="Deletion Time"; zh-CN="删除时间"`. It returns "" when no locale data
// is available.
func commentTranslations(doc Manifest, locales map[string]map[string]string, localeOrder []string, msg ManifestMessage) string {
	order := orderedCommentLocales(doc, locales, localeOrder)
	if len(order) == 0 {
		return ""
	}
	parts := make([]string, 0, len(order))
	for _, locale := range order {
		text := ""
		if locale == doc.SourceLocale {
			text = msg.Source
		} else if values, ok := locales[locale]; ok {
			text = values[msg.Tag]
		}
		parts = append(parts, locale+"="+strconv.Quote(text))
	}
	return strings.Join(parts, "; ")
}

func withCommentTranslations(base, translations string) string {
	if translations == "" {
		return base
	}
	if base != "" && !strings.HasSuffix(strings.TrimSpace(base), ".") {
		base += "."
	}
	return base + " Translations: " + translations + "."
}
