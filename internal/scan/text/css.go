package text

import (
	"regexp"
	"strings"
)

var cssPropertyNames = map[string]bool{
	"color": true, "background": true, "margin": true, "padding": true, "border": true,
	"font": true, "width": true, "height": true, "display": true, "position": true,
	"top": true, "left": true, "right": true, "bottom": true, "flex": true, "gap": true,
	"opacity": true, "overflow": true, "cursor": true, "transform": true, "transition": true,
	"content": true, "visibility": true, "direction": true, "filter": true, "outline": true,
	"resize": true, "float": true, "clear": true, "zoom": true, "order": true, "aspect-ratio": true,
}

var cssClassPrefixes = map[string]bool{
	"btn": true, "bg": true, "text": true, "font": true, "border": true, "rounded": true,
	"shadow": true, "flex": true, "grid": true, "gap": true, "p": true, "px": true, "py": true,
	"pt": true, "pb": true, "pl": true, "pr": true, "m": true, "mx": true, "my": true,
	"mt": true, "mb": true, "ml": true, "mr": true, "w": true, "h": true, "min": true, "max": true,
	"inline": true, "block": true, "hidden": true, "absolute": true, "relative": true, "fixed": true,
	"sticky": true, "z": true, "opacity": true, "cursor": true, "overflow": true, "transition": true,
	"transform": true, "scale": true, "rotate": true, "translate": true, "outline": true, "ring": true,
	"divide": true, "space": true, "leading": true, "tracking": true, "whitespace": true, "break": true,
	"truncate": true, "uppercase": true, "lowercase": true, "capitalize": true, "underline": true,
	"line": true, "list": true, "placeholder": true, "caret": true, "accent": true, "fill": true,
	"stroke": true, "object": true, "aspect": true, "columns": true, "order": true, "self": true,
	"justify": true, "items": true, "content": true, "basis": true, "grow": true, "shrink": true,
	"top": true, "right": true, "bottom": true, "left": true, "inset": true, "float": true,
	"clear": true, "visible": true, "invisible": true, "static": true, "table": true, "isolate": true,
	"snap": true, "touch": true, "select": true, "resize": true, "appearance": true, "col": true,
	"row": true, "place": true, "auto": true,
}

var cssClassSuffixes = map[string]bool{
	"primary": true, "secondary": true, "success": true, "danger": true, "warning": true, "info": true,
	"light": true, "dark": true, "hover": true, "focus": true, "active": true, "disabled": true,
	"checked": true, "sm": true, "md": true, "lg": true, "xl": true, "xs": true, "red": true,
	"blue": true, "green": true, "yellow": true, "orange": true, "purple": true, "pink": true,
	"indigo": true, "teal": true, "cyan": true, "lime": true, "amber": true, "emerald": true,
	"rose": true, "fuchsia": true, "violet": true, "sky": true, "gray": true, "slate": true,
	"zinc": true, "neutral": true, "stone": true, "white": true, "black": true, "transparent": true,
	"auto": true, "none": true, "full": true, "screen": true, "center": true, "solid": true,
	"dashed": true, "dotted": true, "double": true, "bold": true, "semibold": true, "medium": true,
	"normal": true, "italic": true, "mono": true, "sans": true, "serif": true, "wrap": true,
	"nowrap": true, "ellipsis": true, "clip": true, "scroll": true, "pointer": true, "default": true,
	"move": true, "wait": true, "help": true, "between": true, "around": true, "evenly": true,
	"stretch": true, "baseline": true, "first": true, "last": true, "reverse": true, "cover": true,
	"contain": true, "repeat": true, "local": true, "middle": true,
}

var (
	bemClassPattern   = regexp.MustCompile(`^[a-z][a-z0-9_-]*(?:__|--)[a-z0-9_-]+$`)
	kebabClassPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[-_][a-z0-9]+)+$`)
)

// LooksLikeCSSStyling reports whether a literal looks like a CSS declaration
// (`font-weight: 600`, `color: red`) or a CSS-like class token (`btn-primary`,
// `bg-red`, `text-red-500`, `foo_bar`) rather than user-facing copy.
func LooksLikeCSSStyling(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return true
	}
	if IsCSSDeclaration(v) {
		return true
	}
	return LooksLikeCSSClassToken(v)
}

// IsCSSDeclaration reports whether value is a lowercase CSS declaration with a
// known or hyphenated property name and a non-empty value, such as
// `color: red` or `font-weight: 600`.
func IsCSSDeclaration(value string) bool {
	idx := strings.IndexByte(value, ':')
	if idx <= 0 {
		return false
	}
	property := strings.TrimSpace(value[:idx])
	rest := strings.TrimSpace(value[idx+1:])
	if property == "" || rest == "" || strings.ContainsAny(rest, "{}") {
		return false
	}
	for _, r := range property {
		if (r < 'a' || r > 'z') && r != '-' {
			return false
		}
	}
	// Hyphenated properties (including vendor prefixes such as -webkit-) are
	// accepted; otherwise the property must be a known CSS property name.
	if !strings.Contains(property, "-") && !cssPropertyNames[property] {
		return false
	}
	return true
}

// LooksLikeCSSClassToken reports whether value is a single BEM, kebab or
// snake class token, such as `btn--primary`, `bg-red`, `foo_bar` or
// `text-red-500`.
func LooksLikeCSSClassToken(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" || strings.ContainsAny(v, " \t\r\n") {
		return false
	}
	if strings.Contains(v, "__") || strings.Contains(v, "--") {
		return bemClassPattern.MatchString(v)
	}
	if strings.ContainsAny(v, "_") {
		return kebabClassPattern.MatchString(v)
	}
	if !strings.Contains(v, "-") || !kebabClassPattern.MatchString(v) {
		return false
	}
	segs := strings.Split(v, "-")
	if cssClassPrefixes[segs[0]] || cssClassSuffixes[segs[0]] {
		return true
	}
	last := segs[len(segs)-1]
	return cssClassSuffixes[last] || isASCIIDigits(last)
}

// LooksLikeInterpolatedCSSClassTemplate reports whether a raw template literal
// content containing ${...} interpolations looks like a lowercase kebab/snake
// CSS class template such as `btn-${size}` rather than user copy with a
// placeholder.
func LooksLikeInterpolatedCSSClassTemplate(value string) bool {
	if len(TemplateInterpolationRanges(value)) == 0 {
		return false
	}
	static := TemplateStaticTextRaw(value)
	tokens := strings.Fields(static)
	if len(tokens) == 0 {
		return false
	}
	hasSeparator := false
	hasCSSAffix := false
	for _, token := range tokens {
		for _, r := range token {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '_' {
				return false
			}
		}
		if strings.ContainsAny(token, "-_") {
			hasSeparator = true
		}
		segs := strings.FieldsFunc(token, func(r rune) bool { return r == '-' || r == '_' })
		for _, seg := range segs {
			if cssClassPrefixes[seg] || cssClassSuffixes[seg] || isASCIIDigits(seg) {
				hasCSSAffix = true
			}
		}
	}
	return hasSeparator && hasCSSAffix
}
