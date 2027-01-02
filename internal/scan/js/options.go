package js

import (
	"strings"

	"github.com/FachengG/ai18n/internal/scan/text"
)

// ScanOptions carries project-config scanner extensions. Zero value preserves
// built-in behavior. Mixed-unit and copy-attribute additions/removals are
// bounded vocabulary overrides applied on top of built-in defaults (remove
// wins over add).
type ScanOptions struct {
	MixedUnitsAdd        []string
	MixedUnitsRemove     []string
	CopyAttributesAdd    []string
	CopyAttributesRemove []string
}

type scanSettings struct {
	mixedUnits      map[string]bool
	staticCopyAttrs map[string]bool
	vueCopyAttrs    map[string]bool
}

func normalizeCopyAttrName(raw string) string {
	name := strings.ToLower(strings.TrimSpace(raw))
	for _, prefix := range []string{"v-bind:", ":"} {
		if strings.HasPrefix(name, prefix) {
			name = strings.TrimPrefix(name, prefix)
			break
		}
	}
	return name
}

func resolveScanSettings(opts ScanOptions) scanSettings {
	settings := scanSettings{
		mixedUnits:      text.ResolveMixedUnitTokens(opts.MixedUnitsAdd, opts.MixedUnitsRemove),
		staticCopyAttrs: map[string]bool{},
		vueCopyAttrs:    map[string]bool{},
	}
	for name := range genericAttrNames {
		settings.staticCopyAttrs[strings.ToLower(name)] = true
	}
	for name := range vueCopyAttrNames {
		settings.vueCopyAttrs[strings.ToLower(name)] = true
	}
	for _, raw := range opts.CopyAttributesAdd {
		name := normalizeCopyAttrName(raw)
		if name != "" {
			settings.staticCopyAttrs[name] = true
			settings.vueCopyAttrs[name] = true
		}
	}
	for _, raw := range opts.CopyAttributesRemove {
		name := normalizeCopyAttrName(raw)
		if name != "" {
			delete(settings.staticCopyAttrs, name)
			delete(settings.vueCopyAttrs, name)
		}
	}
	return settings
}

func (s scanSettings) isStaticCopyAttrName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return false
	}
	if s.staticCopyAttrs[lower] {
		return true
	}
	for i := 0; i < len(lower); i++ {
		if lower[i] == '-' && s.staticCopyAttrs[lower[i+1:]] {
			return true
		}
	}
	return false
}

func (s scanSettings) looksLikeTechnicalMixedTextFragment(value string) bool {
	return text.LooksLikeTechnicalMixedTextFragmentWithUnits(value, s.mixedUnits)
}
