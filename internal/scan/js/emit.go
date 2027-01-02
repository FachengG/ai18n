package js

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/FachengG/ai18n/internal/scan"
	"github.com/FachengG/ai18n/internal/scan/jsparse"
	"github.com/FachengG/ai18n/internal/scan/text"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/js_ast"
)

type litInfo struct {
	value        string // raw source content
	decoded      string // decoded display value (escapes resolved; ${...} preserved)
	start        int    // local offsets in the parsed unit text (content only)
	end          int
	isTemplate   bool
	interpolated bool
}

const (
	formTernary   = "ternary"
	formBranch    = "branch"
	formMapBranch = "map_branch"
	formMapLocale = "map_locale"
)

func (a *analyzer) literal(e js_ast.Expr) (litInfo, bool) {
	if e.Data == nil {
		return litInfo{}, false
	}
	loc := int(e.Loc.Start)
	switch v := e.Data.(type) {
	case *js_ast.EString:
		if loc < 0 || loc >= len(a.unitText) {
			return litInfo{}, false
		}
		ch := a.unitText[loc]
		if ch != '\'' && ch != '"' && ch != '`' {
			return litInfo{}, false
		}
		start, end, ok := jsparse.LiteralContentSpan(a.unitText, loc)
		if !ok {
			return litInfo{}, false
		}
		value := a.unitText[start:end]
		interp := ch == '`' && len(text.TemplateInterpolationRanges(value)) > 0
		decoded := string(utf16.Decode(v.Value))
		return litInfo{value: value, decoded: decoded, start: start, end: end, isTemplate: ch == '`', interpolated: interp}, true
	case *js_ast.ETemplate:
		if hloc := int(v.HeadLoc.Start); hloc >= 0 && hloc < len(a.unitText) && a.unitText[hloc] == '`' {
			loc = hloc
		}
		if loc < 0 || loc >= len(a.unitText) || a.unitText[loc] != '`' {
			return litInfo{}, false
		}
		start, end, ok := jsparse.LiteralContentSpan(a.unitText, loc)
		if !ok {
			return litInfo{}, false
		}
		rawValue := a.unitText[start:end]
		decoded := text.DecodeTemplateText(rawValue)
		if v.TagOrNil.Data != nil {
			// Tagged templates receive raw strings; keep the raw source text.
			decoded = rawValue
		}
		return litInfo{
			value:        rawValue,
			decoded:      decoded,
			start:        start,
			end:          end,
			isTemplate:   true,
			interpolated: len(v.Parts) > 0,
		}, true
	default:
		return litInfo{}, false
	}
}

func quoteForSuggestion(value string) string {
	return text.ShellQuote(value)
}

func (a *analyzer) literalClassifies(l litInfo, form string) bool {
	check := l.decoded
	if l.isTemplate {
		check = text.TemplateStaticTextDecoded(l.value)
	} else {
		// Escaped newlines in plain strings are display text, not multiline
		// code; normalize them for classification like template static text.
		check = strings.NewReplacer("\n", " ", "\r", " ").Replace(check)
	}
	switch form {
	case formTernary:
		return text.LooksLikeUserText(check) && !text.LooksLikeCode(check) &&
			!text.LooksLikeTechnicalLiteral(check) && !text.LooksLikeCSSStyling(check) &&
			(!l.interpolated || !text.LooksLikeInterpolatedCSSClassTemplate(l.value))
	case formBranch:
		return text.LooksLikeUserText(check) && !text.LooksLikeCodeForBranchCopy(check) &&
			!text.LooksLikeTechnicalLiteral(check) && !text.LooksLikeCSSStyling(check) &&
			(!l.interpolated || !text.LooksLikeInterpolatedCSSClassTemplate(l.value))
	case formMapBranch, formMapLocale:
		if l.interpolated && text.LooksLikeInterpolatedCSSClassTemplate(l.value) {
			return false
		}
		return text.LooksLikeUserText(check) && !text.LooksLikeCode(check) &&
			!text.LooksLikeTechnicalLiteral(check) && !text.LooksLikeCSSStyling(check) &&
			!text.LooksLikeTechnicalMapValue(check)
	default:
		return false
	}
}

// isParenthesizedLocalLiteral reports whether the literal content span is
// wrapped in grouping parentheses in the parsed source. l.start/l.end cover
// the content inside the quotes/backticks, so the delimiters sit at
// start-1 and end.
func (a *analyzer) isParenthesizedLocalLiteral(l litInfo) bool {
	i := l.start - 2 // skip the opening quote/backtick
	for i >= 0 && isSpace(a.unitText[i]) {
		i--
	}
	if i < 0 || a.unitText[i] != '(' {
		return false
	}
	j := l.end + 1 // skip the closing quote/backtick
	for j < len(a.unitText) && isSpace(a.unitText[j]) {
		j++
	}
	return j < len(a.unitText) && a.unitText[j] == ')'
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func (a *analyzer) lineForFull(offset int) int {
	lo, hi := 0, len(a.lineStarts)
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if a.lineStarts[mid] <= offset {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo + 1
}

func (a *analyzer) emitLiteral(kind string, l litInfo, form string) {
	rule, ok := scan.RuleByKind(kind)
	if !ok {
		return
	}
	if !a.literalClassifies(l, form) {
		return
	}
	start := a.mapFull(l.start)
	end := a.mapFull(l.end)
	if start < 0 || end <= start || end > len(a.fullText) {
		return
	}
	line := a.lineForFull(start)
	textValue := l.decoded
	var message, suggestion string

	interpolatedSuggestion := func(role, replaceTarget string) (string, string) {
		sourceSample, placeholders, params := text.InterpolatedCatalogTemplate(l.value)
		names := make([]string, 0, len(placeholders))
		for _, name := range placeholders {
			names = append(names, "{"+name+"}")
		}
		placeholderDesc := strings.Join(names, ", ")
		msg := fmt.Sprintf("potential hardcoded user-facing text with template interpolation in %s; convert it to a catalog message with placeholder(s) %s and call t(key, params)", role, placeholderDesc)
		sug := fmt.Sprintf("ain add %s, then replace %s with t(\"<tag-or-key>\", { %s })", quoteForSuggestion(sourceSample), replaceTarget, strings.Join(params, ", "))
		return msg, sug
	}

	switch form {
	case formTernary:
		message = "potential hardcoded user-facing text in language-condition ternary; use the catalog (t(...)) for both language branches"
		suggestion = "ain add " + quoteForSuggestion(l.decoded) + "; replace the branch string with t(...) using the generated constant or key"
		if l.interpolated {
			message, suggestion = interpolatedSuggestion("language-condition ternary", "the interpolated template branch")
		}
	case formBranch:
		message = "potential hardcoded user-facing text in a language-conditioned branch; use the catalog (t(...)) for every language branch"
		suggestion = "ain add " + quoteForSuggestion(l.decoded) + "; replace the branch string with t(...) using the generated constant or key"
		if l.interpolated {
			message, suggestion = interpolatedSuggestion("a language-conditioned branch", "this branch")
		}
	case formMapBranch:
		message = "potential hardcoded language-branch object-map copy; store each value in the catalog and select it with t(...) instead of a language-condition object map"
		suggestion = fmt.Sprintf("ain add %s; add this language-branch value to the catalog and replace the object-map entry with t(...)", quoteForSuggestion(l.decoded))
		if l.interpolated {
			sourceSample, placeholders, params := text.InterpolatedCatalogTemplate(l.value)
			textValue = sourceSample
			names := make([]string, 0, len(placeholders))
			for _, name := range placeholders {
				names = append(names, "{"+name+"}")
			}
			message = fmt.Sprintf("potential hardcoded language-branch object-map copy with template interpolation; convert it to a catalog message with placeholder(s) %s and call t(key, params)", strings.Join(names, ", "))
			suggestion = fmt.Sprintf("ain add %s, then replace this object-map value with t(\"<tag-or-key>\", { %s })", quoteForSuggestion(sourceSample), strings.Join(params, ", "))
		}
	case formMapLocale:
		message = "potential hardcoded locale-map copy; store each locale value in the catalog and select it with t(...) instead of an object keyed by locale code"
		suggestion = fmt.Sprintf("ain add %s; add every locale value to the catalog and replace this locale map with t(...) keyed by the active locale", quoteForSuggestion(l.decoded))
		if l.interpolated {
			sourceSample, placeholders, params := text.InterpolatedCatalogTemplate(l.value)
			textValue = sourceSample
			names := make([]string, 0, len(placeholders))
			for _, name := range placeholders {
				names = append(names, "{"+name+"}")
			}
			message = fmt.Sprintf("potential hardcoded locale-map copy with template interpolation; convert it to a catalog message with placeholder(s) %s and call t(key, params)", strings.Join(names, ", "))
			suggestion = fmt.Sprintf("ain add %s, then replace this locale-map value with t(\"<tag-or-key>\", { %s })", quoteForSuggestion(sourceSample), strings.Join(params, ", "))
		}
	default:
		return
	}

	dedupe := fmt.Sprintf("%s\x00%d\x00%d\x00%s", kind, start, end, textValue)
	if a.seen[dedupe] {
		return
	}
	a.seen[dedupe] = true
	if kind == scan.KindJSLanguageMap {
		mapKey := fmt.Sprintf("%d:%d", start, end)
		if a.mapSeen[mapKey] {
			return
		}
		a.mapSeen[mapKey] = true
	}
	a.findings = append(a.findings, scan.Finding{
		Severity:   rule.Severity,
		File:       a.rel,
		Line:       line,
		StartByte:  start,
		EndByte:    end,
		Kind:       kind,
		Text:       textValue,
		Message:    message,
		Suggestion: suggestion,
	})
}

func (a *analyzer) emitDirectLiterals(kind string, e js_ast.Expr, form string, allowParen, descendIf bool) {
	for _, l := range a.collectDirectLiterals(e, allowParen, descendIf) {
		a.emitLiteral(kind, l, form)
	}
}

// collectDirectLiterals gathers string/template literals that are not nested
// inside calls, arrays, objects, functions or member indexing; descendIf
// controls whether nested conditional branches are included for branch
// contexts.
func (a *analyzer) collectDirectLiterals(e js_ast.Expr, allowParen, descendIf bool) []litInfo {
	var out []litInfo
	var visit func(js_ast.Expr)
	visit = func(x js_ast.Expr) {
		if x.Data == nil {
			return
		}
		switch v := x.Data.(type) {
		case *js_ast.EAnnotation:
			visit(v.Value)
		case *js_ast.EString, *js_ast.ETemplate:
			if l, ok := a.literal(x); ok {
				if !allowParen && a.isParenthesizedLocalLiteral(l) {
					return
				}
				out = append(out, l)
			}
		case *js_ast.EIf:
			// Nested language-conditioned ternaries are reported by their own
			// walkExpr visit; descend only non-language conditionals.
			if descendIf && !a.isLanguageCondition(v.Test, condCtx{}) {
				visit(v.Yes)
				visit(v.No)
			}
		case *js_ast.EBinary:
			// Descend logical and value-producing expressions (for example
			// string concatenation), but not comparisons: a comparison's
			// operands are conditions/identifiers, not copy branches.
			switch v.Op {
			case js_ast.BinOpLooseEq, js_ast.BinOpLooseNe,
				js_ast.BinOpStrictEq, js_ast.BinOpStrictNe,
				js_ast.BinOpLt, js_ast.BinOpLe, js_ast.BinOpGt, js_ast.BinOpGe,
				js_ast.BinOpIn, js_ast.BinOpInstanceof:
				return
			}
			visit(v.Left)
			visit(v.Right)
		case *js_ast.EUnary:
			visit(v.Value)
		default:
			// Calls, arrays, objects, functions, JSX, member expressions and
			// other constructs are intentionally not descended into.
		}
	}
	visit(e)
	return out
}

func isFallbackKey(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "default", "fallback":
		return true
	}
	return false
}

// propertyKey returns the decoded string key of a non-computed object property.
func propertyKey(p js_ast.Property) (string, bool) {
	if p.Flags.Has(js_ast.PropertyIsComputed) {
		return "", false
	}
	if p.Key.Data == nil {
		return "", false
	}
	if s, ok := p.Key.Data.(*js_ast.EString); ok {
		return jsparse.StringValue(s.Value), true
	}
	return "", false
}

func isObjectLiteralExpr(e js_ast.Expr) (*js_ast.EObject, bool) {
	switch v := e.Data.(type) {
	case *js_ast.EObject:
		return v, true
	case *js_ast.EAnnotation:
		return isObjectLiteralExpr(v.Value)
	}
	return nil, false
}
