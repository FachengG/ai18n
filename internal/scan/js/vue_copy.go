package js

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/FachengG/ai18n/internal/scan"
	"github.com/FachengG/ai18n/internal/scan/text"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/js_ast"
)

// vueCopyAttrNames lists Vue bound attributes (and v-text/v-html) whose
// literal-only result values are rendered/copy-like. Technical attributes such
// as :id, :class, :key, :style, :href, :src and event/slot directives are not
// included.
var vueCopyAttrNames = map[string]bool{
	"title": true, "text": true, "placeholder": true, "alt": true,
	"aria-label": true, "aria-description": true, "aria-placeholder": true,
	"aria-valuetext": true, "aria-roledescription": true,
	"label": true, "tooltip": true, "helpertext": true, "helper-text": true,
	"description": true, "message": true, "errormessage": true, "error-message": true,
	"heading": true, "subheading": true, "subtitle": true,
	"caption": true, "hint": true, "content": true,
}

func vueCopyDirectiveAttr(directive string) string {
	d := strings.ToLower(strings.TrimSpace(directive))
	if d == "v-text" || d == "v-html" {
		return "text"
	}
	var attr string
	switch {
	case strings.HasPrefix(d, "v-bind:"):
		attr = strings.TrimPrefix(d, "v-bind:")
	case strings.HasPrefix(d, ":"):
		attr = d[1:]
	case strings.HasPrefix(d, "."):
		attr = d[1:]
	default:
		return ""
	}
	if i := strings.IndexByte(attr, '.'); i >= 0 {
		attr = attr[:i]
	}
	if attr == "" || strings.HasPrefix(attr, "[") {
		return ""
	}
	return attr
}

// vueExprCopyKind reports which generic finding kind (if any) a parsed Vue
// template expression should use for rendered literal copy: mustaches use
// jsx_text, copy-like bound attributes/directives use jsx_attribute. Other
// directives (v-if, v-for, @event, #slot, ...) return "".
func vueExprCopyKind(directive string, vueCopyAttrs map[string]bool) string {
	if strings.TrimSpace(directive) == "{{ }}" {
		return scan.KindJSXText
	}
	attr := vueCopyDirectiveAttr(directive)
	if attr != "" && vueCopyAttrMatches(attr, vueCopyAttrs) {
		return scan.KindJSXAttribute
	}
	return ""
}

func vueCopyAttrMatches(attr string, attrs map[string]bool) bool {
	lower := strings.ToLower(strings.TrimSpace(attr))
	if lower == "" {
		return false
	}
	if attrs[lower] {
		return true
	}
	for i := 0; i < len(lower); i++ {
		if lower[i] == '-' && attrs[lower[i+1:]] {
			return true
		}
	}
	return false
}

func vueCopyRootExpr(stmts []js_ast.Stmt) (js_ast.Expr, bool) {
	for _, st := range stmts {
		if st.Data == nil {
			continue
		}
		switch v := st.Data.(type) {
		case *js_ast.SLocal:
			if len(v.Decls) > 0 && v.Decls[0].ValueOrNil.Data != nil {
				return v.Decls[0].ValueOrNil, true
			}
		case *js_ast.SExpr:
			if v.Value.Data != nil {
				return v.Value, true
			}
		}
	}
	return js_ast.Expr{}, false
}

type vueRenderLiteral struct {
	lit    litInfo
	concat bool
}

// collectVueRenderLiterals walks only value-producing branches of a Vue
// template expression: string/template literals, ternary branches, logical
// fallbacks and string concatenation. It never descends into conditions,
// call arguments, object/array literals or function bodies.
func (a *analyzer) collectVueRenderLiterals(e js_ast.Expr, concat bool) []vueRenderLiteral {
	if e.Data == nil {
		return nil
	}
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EString:
		if l, ok := a.literal(e); ok {
			return []vueRenderLiteral{{lit: l, concat: concat}}
		}
		return nil
	case *js_ast.ETemplate:
		// A template literal that is nothing but interpolation wrappers
		// (`${...}` with empty static quasis) renders exactly its expression
		// value. Descend into that expression so literal-only ternary branches
		// are reported like direct branches instead of yielding a technical
		// "value" placeholder view that is silently filtered.
		if v.TagOrNil.Data == nil && len(v.Parts) > 0 {
			onlyInterpolations := vueCookedWhitespaceOnly(v.HeadCooked)
			if onlyInterpolations {
				for _, part := range v.Parts {
					if !vueCookedWhitespaceOnly(part.TailCooked) {
						onlyInterpolations = false
						break
					}
				}
			}
			if onlyInterpolations {
				var out []vueRenderLiteral
				for _, part := range v.Parts {
					out = append(out, a.collectVueRenderLiterals(part.Value, concat)...)
				}
				return out
			}
		}
		if l, ok := a.literal(e); ok {
			return []vueRenderLiteral{{lit: l, concat: concat}}
		}
		return nil
	case *js_ast.EIf:
		if a.isLanguageCondition(v.Test, condCtx{}) {
			// Already reported by the js_language_ternary rule.
			return nil
		}
		out := a.collectVueRenderLiterals(v.Yes, concat)
		return append(out, a.collectVueRenderLiterals(v.No, concat)...)
	case *js_ast.EBinary:
		switch v.Op {
		case js_ast.BinOpLogicalOr, js_ast.BinOpLogicalAnd, js_ast.BinOpNullishCoalescing:
			if a.isLanguageCondition(e, condCtx{}) {
				return nil
			}
			out := a.collectVueRenderLiterals(v.Left, concat)
			return append(out, a.collectVueRenderLiterals(v.Right, concat)...)
		case js_ast.BinOpAdd:
			out := a.collectVueRenderLiterals(v.Left, true)
			return append(out, a.collectVueRenderLiterals(v.Right, true)...)
		}
	}
	return nil
}

// looksLikeTechnicalConcatIdentifierFragment reports lowercase identifier
// fragments joined to a dynamic value with a leading/trailing - or _ separator
// (for example "row-", "item-" or "-suffix"). Copy fragments with spaces or
// capitalized words ("Welcome, ", "Untitled ") are preserved.
func looksLikeTechnicalConcatIdentifierFragment(value string) bool {
	if value == "" || strings.ContainsAny(value, " \t\r\n") {
		return false
	}
	if !strings.HasPrefix(value, "-") && !strings.HasPrefix(value, "_") &&
		!strings.HasSuffix(value, "-") && !strings.HasSuffix(value, "_") {
		return false
	}
	body := strings.Trim(value, "-_")
	if body == "" {
		return false
	}
	hasLetter := false
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch {
		case c >= 'a' && c <= 'z':
			hasLetter = true
		case c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return hasLetter
}

func vueCookedWhitespaceOnly(cooked []uint16) bool {
	for _, r := range cooked {
		if !unicode.IsSpace(rune(r)) {
			return false
		}
	}
	return true
}

func (a *analyzer) vueCopyLiteralClassifies(l litInfo, inConcat bool) bool {
	check := l.decoded
	if l.isTemplate {
		check = text.TemplateStaticTextDecoded(l.value)
	} else {
		check = strings.NewReplacer("\n", " ", "\r", " ").Replace(check)
	}
	if check == "" {
		return false
	}
	if strings.HasPrefix(check, "EN_") && !strings.ContainsAny(check, " \t\r\n") {
		return false
	}
	if l.interpolated && text.LooksLikeInterpolatedCSSClassTemplate(l.value) {
		return false
	}
	if (inConcat || l.decoded != strings.TrimSpace(l.decoded)) && a.settings.looksLikeTechnicalMixedTextFragment(l.decoded) {
		// Concatenated unit suffix such as `fmt(n) + "cm"` / `fmt(n) + " cm"`
		// is technical; pure literals such as "HR"/"mi" are preserved as
		// potential copy.
		return false
	}
	if inConcat && looksLikeTechnicalConcatIdentifierFragment(l.decoded) {
		// Prefix/suffix identifier fragments such as "row-", "item-" or
		// "-suffix" concatenated with a dynamic value are technical, not copy.
		return false
	}
	technical := text.LooksLikeTechnicalLiteral(check)
	if technical && len(check) == 2 && check[0] >= 'A' && check[0] <= 'Z' && check[1] >= 'A' && check[1] <= 'Z' {
		// Two-letter uppercase UI labels/abbreviations (e.g. HR) can also be
		// ISO locale primary tags; preserve them as potential copy in
		// copy-like Vue attributes.
		technical = false
	}
	return text.LooksLikeUserText(check) && !text.LooksLikeCode(check) &&
		!technical && !text.LooksLikeCSSStyling(check)
}

func (a *analyzer) emitVueRenderCopy() {
	root, ok := vueCopyRootExpr(a.unit.Stmts())
	if !ok {
		return
	}
	kind := a.vueCopyKind
	rule, hasRule := scan.RuleByKind(kind)
	severity := "warning"
	if hasRule && rule.Severity != "" {
		severity = rule.Severity
	}
	for _, item := range a.collectVueRenderLiterals(root, false) {
		l := item.lit
		if !a.vueCopyLiteralClassifies(l, item.concat) {
			continue
		}
		start := a.mapFull(l.start)
		end := a.mapFull(l.end)
		if start < 0 || end <= start || end > len(a.fullText) {
			continue
		}
		value := l.decoded
		var message, suggestion string
		if kind == scan.KindJSXText {
			message = "potential hardcoded user-facing text in Vue template interpolation; use the catalog (t(...))"
			suggestion = "ain add " + quoteForSuggestion(value) + "; replace the interpolation literal with t(...) using the generated constant or key"
		} else {
			message = "potential hardcoded user-facing text in Vue bound attribute expression; use the catalog (t(...))"
			suggestion = "ain add " + quoteForSuggestion(value) + "; replace the attribute literal with t(...) using the generated constant or key"
		}
		if l.interpolated {
			sourceSample, placeholders, params := text.InterpolatedCatalogTemplate(l.value)
			names := make([]string, 0, len(placeholders))
			for _, name := range placeholders {
				names = append(names, "{"+name+"}")
			}
			if kind == scan.KindJSXText {
				message = fmt.Sprintf("potential hardcoded user-facing text with template interpolation in Vue template interpolation; convert it to a catalog message with placeholder(s) %s and call t(key, params)", strings.Join(names, ", "))
				suggestion = fmt.Sprintf("ain add %s, then replace the interpolation with t(\"<tag-or-key>\", { %s })", quoteForSuggestion(sourceSample), strings.Join(params, ", "))
			} else {
				message = fmt.Sprintf("potential hardcoded user-facing text with template interpolation in Vue bound attribute expression; convert it to a catalog message with placeholder(s) %s and call t(key, params)", strings.Join(names, ", "))
				suggestion = fmt.Sprintf("ain add %s, then replace the attribute expression with t(\"<tag-or-key>\", { %s })", quoteForSuggestion(sourceSample), strings.Join(params, ", "))
			}
		}
		dedupe := fmt.Sprintf("%s\x00%d\x00%d\x00%s", kind, start, end, value)
		if a.seen[dedupe] {
			continue
		}
		a.seen[dedupe] = true
		a.findings = append(a.findings, scan.Finding{
			Severity:   severity,
			File:       a.rel,
			Line:       a.lineForFull(start),
			StartByte:  start,
			EndByte:    end,
			Kind:       kind,
			Text:       value,
			Message:    message,
			Suggestion: suggestion,
		})
	}
}
