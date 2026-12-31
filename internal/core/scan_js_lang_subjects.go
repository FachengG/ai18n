package core

import (
	"fmt"
	"strings"
)

func jsParamSubjectMatches(expr string, extra map[string]bool) bool {
	s := jsStripBalancedOuterParens(expr)
	if s == "" || !isJSIdentifierStart(s[0]) {
		return false
	}
	i := 1
	for i < len(s) && isJSIdentifierByte(s[i]) {
		i++
	}
	if !extra[s[:i]] {
		return false
	}
	end, _ := jsConsumeNormalizationSuffix(s, i)
	return strings.TrimSpace(s[end:]) == ""
}

func jsTextIsLocaleLiteralSide(side string) bool {
	lit, next, ok := jsParseDirectLiteral(strings.TrimSpace(side), 0)
	if !ok || lit.interpolated {
		return false
	}
	t := strings.TrimSpace(side)
	return jsSkipJSSpace(t, next) >= len(t) && jsIsLocaleCodeValue(lit.value)
}

func jsConditionComparesInferredSubject(expr string, extra map[string]bool) bool {
	if len(extra) == 0 {
		return false
	}
	s := jsStripBalancedOuterParens(expr)
	if s == "" {
		return false
	}
	if s[0] == '!' && !strings.HasPrefix(s, "!=") {
		return jsConditionComparesInferredSubject(s[1:], extra)
	}
	// Top-level comparison against a locale literal.
	paren, bracket, brace := 0, 0, 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\'' || c == '"' || c == '`' {
			if c == '`' {
				if _, _, next, _, ok := jsParseTemplateLiteral(s, i); ok && next > i {
					i = next - 1
					continue
				}
			}
			if _, _, _, next, _ := jsStringLiteralAt(s, i); next > i {
				i = next - 1
				continue
			}
		}
		switch c {
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		case '[':
			bracket++
		case ']':
			if bracket > 0 {
				bracket--
			}
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			}
		}
		if paren != 0 || bracket != 0 || brace != 0 {
			continue
		}
		for _, op := range []string{"===", "!==", "==", "!="} {
			if strings.HasPrefix(s[i:], op) {
				left := s[:i]
				right := s[i+len(op):]
				if (jsParamSubjectMatches(left, extra) && jsTextIsLocaleLiteralSide(right)) ||
					(jsTextIsLocaleLiteralSide(left) && jsParamSubjectMatches(right, extra)) {
					return true
				}
				i += len(op) - 1
				break
			}
		}
	}
	segments := jsTopLevelLogicalSegments(s)
	if len(segments) > 1 {
		for _, segment := range segments {
			if jsConditionComparesInferredSubject(segment, extra) {
				return true
			}
		}
	}
	return false
}

func jsTextIsLanguageSubject(expr string, extra map[string]bool) bool {
	s := strings.TrimSpace(expr)
	if s == "" {
		return false
	}
	// Strip trailing TS non-null assertions and `as`/`satisfies` assertions.
	for {
		changed := false
		if strings.HasSuffix(s, "!") {
			s = strings.TrimSpace(strings.TrimSuffix(s, "!"))
			changed = true
		}
		if idx := jsTopLevelTSAssertionIndex(s); idx >= 0 {
			s = strings.TrimSpace(s[:idx])
			changed = true
		}
		if !changed {
			break
		}
	}
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "<") {
		if end := jsSkipTSGenericArgs(s, 0); end > 1 && end < len(s) {
			return jsTextIsLanguageSubject(strings.TrimSpace(s[end:]), extra)
		}
	}
	if len(extra) > 0 && jsParamSubjectMatches(s, extra) {
		return true
	}
	if strings.HasPrefix(s, "`") {
		cs, ce, next, interps, ok := jsParseTemplateLiteral(s, 0)
		if ok && next == len(s) && len(interps) == 1 {
			raw := s[cs:ce]
			expr := strings.TrimSpace(s[interps[0][0]:interps[0][1]])
			prefixEnd := interps[0][0] - cs - 2
			suffixStart := interps[0][1] - cs + 1
			if prefixEnd < 0 {
				prefixEnd = 0
			}
			if suffixStart > len(raw) {
				suffixStart = len(raw)
			}
			prefix := strings.TrimSpace(raw[:prefixEnd])
			suffix := strings.TrimSpace(raw[suffixStart:])
			if prefix == "" && suffix == "" && jsTextIsLanguageSubject(expr, extra) {
				return true
			}
		}
	}
	end, ok := jsParseSubjectExpression(s, 0)
	if ok && end > 0 && strings.TrimSpace(s[end:]) == "" {
		return true
	}
	// `subject || fallback` / `subject ?? fallback` subjects.
	paren, bracket, brace := 0, 0, 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\'' || c == '"' || c == '`' {
			if c == '`' {
				if _, _, next, _, ok := jsParseTemplateLiteral(s, i); ok && next > i {
					i = next - 1
					continue
				}
			}
			if _, _, _, next, _ := jsStringLiteralAt(s, i); next > i {
				i = next - 1
				continue
			}
		}
		switch c {
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		case '[':
			bracket++
		case ']':
			if bracket > 0 {
				bracket--
			}
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			}
		}
		if paren == 0 && bracket == 0 && brace == 0 && i+1 < len(s) {
			if (s[i] == '|' && s[i+1] == '|') || (s[i] == '?' && s[i+1] == '?') {
				left := strings.TrimSpace(s[:i])
				if jsTextIsLanguageSubject(left, extra) {
					return true
				}
				i++
			}
		}
	}
	return false
}

// jsTopLevelTSAssertionIndex returns the position of a top-level `as` or
// `satisfies` assertion in a computed-key expression, or -1.
func jsTopLevelTSAssertionIndex(expr string) int {
	paren, bracket, brace := 0, 0, 0
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if c == '\'' || c == '"' || c == '`' {
			if c == '`' {
				if _, _, next, _, ok := jsParseTemplateLiteral(expr, i); ok && next > i {
					i = next - 1
					continue
				}
			}
			if _, _, _, next, _ := jsStringLiteralAt(expr, i); next > i {
				i = next - 1
				continue
			}
		}
		switch c {
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		case '[':
			bracket++
		case ']':
			if bracket > 0 {
				bracket--
			}
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			}
		}
		if paren != 0 || bracket != 0 || brace != 0 || i == 0 {
			continue
		}
		if i > 0 && !(expr[i-1] == ' ' || expr[i-1] == '\t' || expr[i-1] == '\r' || expr[i-1] == '\n') {
			continue
		}
		for _, kw := range []string{"as", "satisfies"} {
			if !strings.HasPrefix(expr[i:], kw) {
				continue
			}
			after := i + len(kw)
			if after < len(expr) && (expr[after] == ' ' || expr[after] == '\t' || expr[after] == '\r' || expr[after] == '\n') {
				return i
			}
		}
	}
	return -1
}

var jsTechnicalMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true, "HEAD": true, "OPTIONS": true, "TRACE": true, "CONNECT": true,
}

var jsTechnicalCurrencies = map[string]bool{
	"CNY": true, "USD": true, "EUR": true, "JPY": true, "GBP": true, "HKD": true, "TWD": true,
	"KRW": true, "AUD": true, "CAD": true, "SGD": true, "CHF": true, "INR": true, "RUB": true,
	"BRL": true, "MXN": true, "NZD": true, "SEK": true, "NOK": true, "DKK": true, "PLN": true,
	"THB": true, "IDR": true, "MYR": true, "PHP": true, "VND": true, "TRY": true, "ZAR": true,
}

var jsTimezoneRegions = map[string]bool{
	"Africa": true, "America": true, "Antarctica": true, "Arctic": true, "Asia": true,
	"Atlantic": true, "Australia": true, "Europe": true, "Indian": true, "Pacific": true,
	"Etc": true, "GMT": true, "UTC": true,
}

func looksLikeJSTechnicalMapValue(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return true
	}
	if looksLikeJSTechnicalLiteral(v) {
		return true
	}
	switch strings.ToLower(v) {
	case "ltr", "rtl":
		return true
	}
	if strings.HasPrefix(v, "GMT") || strings.HasPrefix(v, "UTC") {
		return true
	}
	if jsTechnicalMethods[v] || jsTechnicalCurrencies[v] {
		return true
	}
	if !strings.ContainsAny(v, " \t\r\n") {
		if idx := strings.IndexByte(v, '/'); idx > 0 {
			if jsTimezoneRegions[v[:idx]] {
				return true
			}
		}
	}
	return false
}

func jsMapValueLooksLikeCopy(lit jsLiteralSpan) bool {
	if lit.interpolated && looksLikeJSInterpolatedCSSClassTemplate(lit.value) {
		return false
	}
	check := lit.value
	if lit.template {
		check = strings.Join(strings.Fields(jsTemplateStaticText(lit.value)), " ")
	}
	return looksLikeUserText(check) && !looksLikeCode(check) && !looksLikeJSTechnicalLiteral(check) && !looksLikeJSCSSStyling(check) && !looksLikeJSTechnicalMapValue(check)
}

func emitJSObjectMapAt(source string, base, openPos int, branchContext, localeContext bool, emitted map[string]bool, emit jsMapEmitFunc) int {
	entries, closePos, ok := parseJSObjectMap(source, openPos)
	if !ok {
		return 0
	}
	isLocaleLayer := jsMapIsLocaleKeyed(entries)
	hasComputedLang := false
	for _, entry := range entries {
		if entry.computedLang {
			hasComputedLang = true
			break
		}
	}
	localeMap := localeContext || isLocaleLayer
	if !localeMap && !branchContext {
		return closePos
	}
	for _, entry := range entries {
		if hasComputedLang && !entry.computedLang && !(entry.hasKey && jsIsLocaleCodeValue(entry.key)) {
			continue
		}
		if entry.hasKey && !isLocaleLayer && jsMapKeyIsTechnical(entry.key) {
			continue
		}
		if entry.nestedOpen >= 0 {
			emitJSObjectMapAt(source, base, entry.nestedOpen, branchContext, localeMap, emitted, emit)
			continue
		}
		if !entry.hasLit || !jsMapValueLooksLikeCopy(entry.lit) {
			continue
		}
		start := base + entry.lit.start
		end := base + entry.lit.end
		key := fmt.Sprintf("%d:%d", start, end)
		if emitted[key] {
			continue
		}
		emitted[key] = true
		emit(entry.lit, start, end, localeMap)
	}
	return closePos
}

func scanJSObjectMapsInRange(source string, base, start, end int, emitted map[string]bool, emit jsMapEmitFunc) {
	n := len(source)
	if start < 0 {
		start = 0
	}
	if end > n {
		end = n
	}
	for i := start; i < end; {
		c := source[i]
		if c == '/' && i+1 < end {
			if source[i+1] == '/' {
				i += 2
				for i < end && source[i] != '\n' && source[i] != '\r' {
					i++
				}
				continue
			}
			if source[i+1] == '*' {
				i += 2
				for i+1 < end && !(source[i] == '*' && source[i+1] == '/') {
					i++
				}
				if i+1 < end {
					i += 2
				}
				continue
			}
		}
		if c == '/' && jsLooksLikeRegexStart(source, i) {
			if next := jsSkipRegexLiteral(source, i); next > i {
				i = next
				continue
			}
		}
		if c == '\'' || c == '"' {
			if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i {
				i = next
				continue
			}
		}
		if c == '`' {
			if _, _, next, _, ok := jsParseTemplateLiteral(source, i); ok && next > i {
				i = next
				continue
			}
		}
		if c == '{' {
			if closePos := emitJSObjectMapAt(source, base, i, true, false, emitted, emit); closePos > 0 {
				i = closePos
				continue
			}
		}
		i++
	}
}

func jsLanguageTernaryBranchRanges(source string, questionPos int) (trueStart, colonPos, falseStart, falseEnd int, ok bool) {
	trueStart = questionPos + 1
	_, colonPos, ok = jsCollectBranchLiterals(source, trueStart, true)
	if !ok || colonPos < 0 {
		return 0, 0, 0, 0, false
	}
	falseStart = colonPos + 1
	_, falseEnd, ok = jsCollectBranchLiterals(source, falseStart, false)
	if !ok || falseEnd < falseStart {
		falseEnd = len(source)
	}
	return trueStart, colonPos, falseStart, falseEnd, true
}

// jsLanguageTernaryLiterals parses the branches of a ternary expression whose
// '?' is at questionPos and returns direct literals in both branches (including
// nested-ternary branches, excluding literals nested in calls/arrays/objects/
// parentheses).
func jsLanguageTernaryLiterals(source string, questionPos int) []jsLiteralSpan {
	trueLits, colonPos, ok := jsCollectBranchLiterals(source, questionPos+1, true)
	if !ok || colonPos < 0 {
		return nil
	}
	falseLits, _, _ := jsCollectBranchLiterals(source, colonPos+1, false)
	out := make([]jsLiteralSpan, 0, len(trueLits)+len(falseLits))
	out = append(out, trueLits...)
	out = append(out, falseLits...)
	return out
}

func jsCollectBranchLiterals(source string, start int, stopAtColon bool) ([]jsLiteralSpan, int, bool) {
	n := len(source)
	var out []jsLiteralSpan
	paren, bracket, brace := 0, 0, 0
	ternary := 0
	seenToken := false
	i := start
	for i < n {
		c := source[i]
		if c == '/' && i+1 < n {
			if source[i+1] == '/' {
				i += 2
				for i < n && source[i] != '\n' && source[i] != '\r' {
					i++
				}
				continue
			}
			if source[i+1] == '*' {
				i += 2
				for i+1 < n && !(source[i] == '*' && source[i+1] == '/') {
					i++
				}
				if i+1 < n {
					i += 2
				}
				continue
			}
		}
		if c == '/' && jsLooksLikeRegexStart(source, i) {
			if next := jsSkipRegexLiteral(source, i); next > i {
				i = next
				seenToken = true
				continue
			}
		}
		if c == '`' {
			contentStart, contentEnd, next, interps, ok := jsParseTemplateLiteral(source, i)
			if !ok || next <= i {
				i++
				continue
			}
			if paren == 0 && bracket == 0 && brace == 0 {
				out = append(out, jsLiteralSpan{
					value: source[contentStart:contentEnd], start: contentStart, end: contentEnd,
					template: true, interpolated: len(interps) > 0,
				})
			}
			seenToken = true
			i = next
			continue
		}
		if c == '\'' || c == '"' {
			value, contentStart, contentEnd, next, interpolated := jsStringLiteralAt(source, i)
			if next <= i {
				i++
				continue
			}
			if paren == 0 && bracket == 0 && brace == 0 && !interpolated {
				out = append(out, jsLiteralSpan{value: value, start: contentStart, end: contentEnd})
			}
			seenToken = true
			i = next
			continue
		}
		if c == '\n' || c == '\r' {
			if !stopAtColon && paren == 0 && bracket == 0 && brace == 0 && ternary == 0 && seenToken {
				return out, i, true
			}
			i++
			continue
		}
		if c == ' ' || c == '\t' {
			i++
			continue
		}
		switch c {
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			} else {
				return out, i, !stopAtColon
			}
		case '[':
			bracket++
		case ']':
			if bracket > 0 {
				bracket--
			} else {
				return out, i, !stopAtColon
			}
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			} else {
				return out, i, !stopAtColon
			}
		case '?':
			if i+1 < n && (source[i+1] == '.' || source[i+1] == '?') {
				i += 2
				continue
			}
			if paren == 0 && bracket == 0 && brace == 0 {
				ternary++
			}
		case ':':
			if paren == 0 && bracket == 0 && brace == 0 {
				if ternary > 0 {
					ternary--
					break
				}
				return out, i, true
			}
		case ';', ',':
			if paren == 0 && bracket == 0 && brace == 0 && ternary == 0 {
				return out, i, !stopAtColon
			}
		default:
			seenToken = true
		}
		seenToken = true
		i++
	}
	if stopAtColon {
		return out, n, false
	}
	return out, n, true
}
