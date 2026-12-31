package core

import (
	"fmt"
	"strings"
)

func looksLikeCodeForBranchCopy(value string) bool {
	if !looksLikeCode(value) {
		return false
	}
	if strings.Contains(value, "||") || strings.Contains(value, "&&") {
		cleaned := strings.ReplaceAll(strings.ReplaceAll(value, "||", " "), "&&", " ")
		return looksLikeCode(cleaned)
	}
	return true
}

// ---- Language-conditioned imperative/logical branches (js_language_branch) ----

// scanJSLanguageBranches reports hardcoded user-facing copy in language-
// conditioned switch/if returns and logical `&&`/`||` fallback expressions.
func scanJSLanguageBranches(rel, text, ext string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	emitted := map[string]bool{}
	emit := func(lit jsLiteralSpan, base int) {
		value := lit.value
		check := value
		switch {
		case lit.interpolated:
			check = jsTemplateStaticText(value)
		case lit.template:
			check = strings.Join(strings.Fields(jsTemplateStaticText(value)), " ")
		}
		if !looksLikeUserText(check) || looksLikeCodeForBranchCopy(check) || looksLikeJSTechnicalLiteral(check) || looksLikeJSCSSStyling(check) ||
			(lit.interpolated && looksLikeJSInterpolatedCSSClassTemplate(value)) {
			return
		}
		start := base + lit.start
		end := base + lit.end
		key := fmt.Sprintf("%d:%d", start, end)
		if emitted[key] {
			return
		}
		emitted[key] = true
		line := lineAt(text, start)
		if ignoredLine(line) {
			report.noteIgnoredLine()
			return
		}
		message := "potential hardcoded user-facing text in a language-conditioned branch; use the catalog (t(...)) for every language branch"
		displayValue := value
		if lit.template {
			displayValue = jsUnescapeTemplateText(value)
		}
		suggestion := "ain add " + quoteJSForSuggestion(displayValue) + "; replace the branch string with t(...) using the generated constant or key"
		if lit.interpolated {
			sourceSample, placeholders, params := jsInterpolatedCatalogTemplate(value)
			placeholderList := make([]string, 0, len(placeholders))
			for _, name := range placeholders {
				placeholderList = append(placeholderList, "{"+name+"}")
			}
			placeholderDesc := strings.Join(placeholderList, ", ")
			message = fmt.Sprintf("potential hardcoded user-facing text with template interpolation in a language-conditioned branch; convert it to a catalog message with placeholder(s) %s and call t(key, params)", placeholderDesc)
			suggestion = fmt.Sprintf("ain add %s, then replace this branch with t(\"<tag-or-key>\", { %s })", quoteJSForSuggestion(sourceSample), strings.Join(params, ", "))
		}
		add(ScanFinding{
			Severity:   "warning",
			File:       rel,
			Line:       line,
			StartByte:  start,
			EndByte:    end,
			Kind:       "js_language_branch",
			Text:       value,
			Message:    message,
			Suggestion: suggestion,
		})
	}

	var scanRange func(source string, base int, extra map[string]bool)
	scanRange = func(source string, base int, extra map[string]bool) {
		n := len(source)
		for i := 0; i < n; {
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
				if _, _, next, interps, ok := jsParseTemplateLiteral(source, i); ok && next > i {
					for _, r := range interps {
						scanRange(source[r[0]:r[1]], base+r[0], extra)
					}
					i = next
					continue
				}
			}
			if c == '&' && i+1 < n && source[i+1] == '&' || c == '|' && i+1 < n && source[i+1] == '|' {
				scanLogicalBranchAt(source, base, i, extra, text, emit)
				i++
				continue
			}
			if isJSIdentifierStart(c) {
				start := i
				i++
				for i < n && isJSIdentifierByte(source[i]) {
					i++
				}
				word := source[start:i]
				if word == "function" {
					j := jsSkipMapSpace(source, i)
					if j < n && isJSIdentifierStart(source[j]) {
						j++
						for j < n && isJSIdentifierByte(source[j]) {
							j++
						}
						j = jsSkipMapSpace(source, j)
					}
					if j < n && source[j] == '(' {
						paramsEnd := jsSkipBalanced(source, j, '(', ')')
						if paramsEnd > 0 {
							names := jsCollectParamNames(source[j+1 : paramsEnd-1])
							merged := map[string]bool{}
							for name := range extra {
								merged[name] = true
							}
							for name := range names {
								merged[name] = true
							}
							bodyStart := jsSkipMapSpace(source, paramsEnd)
							if bodyStart < n && source[bodyStart] == ':' {
								bodyStart = jsSkipMapSpace(source, jsSkipCallbackReturnType(source, bodyStart+1, true))
							}
							if bodyStart < n && source[bodyStart] == '{' {
								bodyEnd := jsSkipBalanced(source, bodyStart, '{', '}')
								if bodyEnd > bodyStart {
									scanRange(source[bodyStart:bodyEnd], base+bodyStart, merged)
									i = bodyEnd
									continue
								}
							}
						}
					}
				}
				if word == "if" {
					scanIfLanguageBranchAt(source, base, i, extra, text, emit)
				} else if word == "switch" {
					scanSwitchLanguageBranchAt(source, base, i, extra, emit)
				}
				continue
			}
			i++
		}
	}

	switch ext {
	case ".vue":
		contents, maskRanges := parseVueScripts(text)
		template := maskVueTemplate(text, maskRanges)
		for _, loc := range contents {
			scanRange(text[loc[0]:loc[1]], loc[0], nil)
		}
		for _, loc := range jsVueInterpolation.FindAllStringSubmatchIndex(template, -1) {
			if len(loc) >= 4 && loc[2] >= 0 {
				scanRange(text[loc[2]:loc[3]], loc[2], nil)
			}
		}
		for _, loc := range frontendVueBoundAttr.FindAllStringSubmatchIndex(template, -1) {
			start, end := loc[2], loc[3]
			if start < 0 {
				start, end = loc[4], loc[5]
			}
			if start < 0 || end <= start {
				continue
			}
			scanRange(text[start:end], start, nil)
		}
	case ".jsx", ".tsx":
		masked := maskJSXText(maskCodePreContent(text))
		scanRange(masked, 0, nil)
	default:
		scanRange(text, 0, nil)
	}
}

func jsParseDirectLiteral(source string, pos int) (jsLiteralSpan, int, bool) {
	n := len(source)
	if pos < 0 || pos >= n {
		return jsLiteralSpan{}, 0, false
	}
	switch source[pos] {
	case '\'', '"':
		value, cs, ce, next, interpolated := jsStringLiteralAt(source, pos)
		if next <= pos {
			return jsLiteralSpan{}, 0, false
		}
		return jsLiteralSpan{value: value, start: cs, end: ce, interpolated: interpolated}, next, true
	case '`':
		cs, ce, next, interps, ok := jsParseTemplateLiteral(source, pos)
		if !ok || next <= pos {
			return jsLiteralSpan{}, 0, false
		}
		return jsLiteralSpan{value: source[cs:ce], start: cs, end: ce, template: true, interpolated: len(interps) > 0}, next, true
	}
	return jsLiteralSpan{}, 0, false
}

func scanLogicalBranchAt(source string, base, opPos int, extra map[string]bool, context string, emit func(jsLiteralSpan, int)) {
	n := len(source)
	i := jsSkipMapSpace(source, opPos+2)
	if i >= n {
		return
	}
	var lit jsLiteralSpan
	var next int
	if source[i] == '(' {
		closePos := jsSkipBalanced(source, i, '(', ')')
		if closePos <= 0 {
			return
		}
		inner := jsSkipMapSpace(source, i+1)
		parsed, litNext, ok := jsParseDirectLiteral(source, inner)
		if !ok {
			return
		}
		afterLit := jsSkipMapSpace(source, litNext)
		if afterLit < closePos-1 && source[afterLit] != '+' {
			return
		}
		lit = parsed
		next = closePos
	} else {
		parsed, litNext, ok := jsParseDirectLiteral(source, i)
		if !ok {
			return
		}
		lit = parsed
		next = litNext
	}
	after := jsSkipMapSpace(source, next)
	if after < n && !strings.ContainsAny(source[next:after], "\n\r") {
		switch source[after] {
		case ')', ';', '}', ',', '&', '|', '?', ':', ']', '+':
		default:
			return
		}
	}
	left := jsLogicalLeftExpression(source, opPos)
	if left == "" || jsTopLevelTernaryIn(left) {
		return
	}
	if !jsExpressionContainsLanguageCondition(left, extra, context) {
		return
	}
	emit(lit, base)
}

func jsLogicalLeftExpression(source string, opPos int) string {
	lastBoundary := 0
	lastSig := byte(0)
	paren, bracket, brace := 0, 0, 0
	for i := 0; i < opPos; {
		c := source[i]
		if c == '/' && i+1 < opPos {
			if source[i+1] == '/' {
				i += 2
				for i < opPos && source[i] != '\n' && source[i] != '\r' {
					i++
				}
				continue
			}
			if source[i+1] == '*' {
				i += 2
				for i+1 < opPos && !(source[i] == '*' && source[i+1] == '/') {
					i++
				}
				if i+1 < opPos {
					i += 2
				}
				continue
			}
		}
		if c == '/' && jsLooksLikeRegexStart(source, i) {
			if next := jsSkipRegexLiteral(source, i); next > i && next <= opPos {
				i = next
				lastSig = 'r'
				continue
			}
		}
		if c == '\'' || c == '"' {
			if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i && next <= opPos {
				i = next
				lastSig = 's'
				continue
			}
		}
		if c == '`' {
			if _, _, next, _, ok := jsParseTemplateLiteral(source, i); ok && next > i && next <= opPos {
				i = next
				lastSig = 's'
				continue
			}
		}
		if c == '\n' || c == '\r' {
			continuation := false
			if lastSig == '&' || lastSig == '|' || lastSig == '?' || lastSig == ':' || lastSig == '=' || lastSig == ',' || lastSig == '(' || lastSig == '[' || lastSig == '+' || lastSig == '-' || lastSig == '*' || lastSig == '/' {
				continuation = true
			}
			if !continuation {
				j := jsSkipMapSpace(source, i+1)
				if j <= opPos && j+1 < len(source) && ((source[j] == '&' && source[j+1] == '&') || (source[j] == '|' && source[j+1] == '|')) {
					continuation = true
				}
				if j < opPos && (source[j] == '?' || source[j] == ':' || source[j] == '.') {
					continuation = true
				}
			}
			if !continuation {
				lastBoundary = i + 1
			}
			i++
			continue
		}
		if isJSIdentifierStart(c) {
			start := i
			i++
			for i < opPos && isJSIdentifierByte(source[i]) {
				i++
			}
			word := source[start:i]
			switch word {
			case "return", "throw", "yield", "if", "while", "for", "switch", "case", "else", "do":
				lastBoundary = i
			}
			lastSig = 'a'
			continue
		}
		if (c == '&' && i+1 < opPos && source[i+1] == '&') || (c == '|' && i+1 < opPos && source[i+1] == '|') ||
			(c == '?' && i+1 < opPos && (source[i+1] == '?' || source[i+1] == '.')) {
			lastSig = c
			i += 2
			continue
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
		}
		if c == '{' && paren == 0 && bracket == 0 && brace == 0 {
			lastBoundary = i + 1
			lastSig = c
			brace++
			i++
			continue
		}
		if c == '}' {
			if brace > 0 {
				brace--
			} else if paren == 0 && bracket == 0 {
				lastBoundary = i + 1
				lastSig = c
				i++
				continue
			}
		}
		if (c == ';' || c == ',' || c == ':') && paren == 0 && bracket == 0 && brace == 0 {
			lastBoundary = i + 1
			lastSig = c
			i++
			continue
		}
		if c == '?' {
			lastBoundary = i + 1
			lastSig = c
			i++
			continue
		}
		if c == '=' {
			prev := byte(0)
			if i > 0 {
				prev = source[i-1]
			}
			next := byte(0)
			if i+1 < len(source) {
				next = source[i+1]
			}
			if next == '>' {
				lastBoundary = i + 2
				lastSig = '>'
				i += 2
				continue
			}
			isCmp := prev == '=' || prev == '!' || prev == '<' || prev == '>' || next == '=' || next == '>'
			if !isCmp {
				lastBoundary = i + 1
				lastSig = '='
				i++
				continue
			}
			lastSig = '='
			i++
			continue
		}
		if c != ' ' && c != '\t' && c != '\r' && c != '\n' {
			lastSig = c
		}
		i++
	}
	return strings.TrimSpace(source[lastBoundary:opPos])
}

func jsTopLevelTernaryIn(expr string) bool {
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
		case '?':
			if paren == 0 && bracket == 0 && brace == 0 {
				next := byte(0)
				if i+1 < len(expr) {
					next = expr[i+1]
				}
				if next != '.' && next != '?' {
					return true
				}
			}
		}
	}
	return false
}

func jsTextIsLanguageCondition(text string, context string) bool {
	s := strings.TrimSpace(text)
	for strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		if closePos := jsSkipBalanced(s, 0, '(', ')'); closePos == len(s) {
			s = strings.TrimSpace(s[1 : len(s)-1])
			continue
		}
		break
	}
	if s == "" {
		return false
	}
	probe := s + " ? 'LANGPROBE' : 'LANGPROBE'"
	consumed := func(cond jsLanguageCondition) bool {
		return strings.TrimSpace(probe[:cond.questionPos]) == s
	}
	if isJSIdentifierStart(probe[0]) {
		if cond, ok := parseObjectKeysLanguageConditionAt(probe, 0, context); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseLocaleObjectIndexConditionAt(probe, 0, context); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseInLanguageConditionAt(probe, 0, context); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseObjectHasOwnLanguageCondition(probe, 0, context); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseNewMapSetHasLanguageCondition(probe, 0); ok && consumed(cond) {
			return true
		}
		chainEnd := jsReadIdentifierChain(probe, 0)
		if chainEnd > 0 {
			if cond, ok := jsParseLanguageConditionContext(probe, chainEnd, probe[:chainEnd], context); ok && consumed(cond) {
				return true
			}
		}
	}
	if probe[0] == '/' {
		if cond, ok := parseRegexLanguageCondition(probe, 0); ok && consumed(cond) {
			return true
		}
	}
	if probe[0] == '[' || probe[0] == '(' {
		if cond, ok := parseArrayIncludesLanguageCondition(probe, 0); ok && consumed(cond) {
			return true
		}
	}
	if probe[0] == '{' {
		if cond, ok := parseInlineLocaleObjectIndexConditionAt(probe, 0, context); ok && consumed(cond) {
			return true
		}
	}
	if probe[0] == '(' {
		if cond, ok := parseInlineLocaleObjectIndexConditionAt(probe, 0, context); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseWrappedLocaleArrayMethodCondition(probe, 0, context); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseWrappedHasOwnPropertyCondition(probe, 0, context); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseInLanguageConditionAt(probe, 0, context); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseWrappedHasLanguageCondition(probe, 0, context); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseWrappedRegexLanguageCondition(probe, 0); ok && consumed(cond) {
			return true
		}
		if cond, ok := parseParenthesizedLanguageCondition(probe, 0, context); ok && consumed(cond) {
			return true
		}
	}
	if probe[0] == '\'' || probe[0] == '"' || probe[0] == '`' {
		if cond, ok := parseReversedLanguageCondition(probe, 0, context); ok && consumed(cond) {
			return true
		}
	}
	if probe[0] >= '0' && probe[0] <= '9' || probe[0] == '-' && len(probe) > 1 && probe[1] >= '0' && probe[1] <= '9' {
		if cond, ok := parseReversedArrayIndexOfCondition(probe, 0); ok && consumed(cond) {
			return true
		}
	}
	return false
}

func jsStripBalancedOuterParens(expr string) string {
	s := strings.TrimSpace(expr)
	for len(s) >= 2 && s[0] == '(' && jsSkipBalanced(s, 0, '(', ')') == len(s) {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	return s
}

func jsTopLevelQuestionIndex(expr string) int {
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
		case '?':
			if paren == 0 && bracket == 0 && brace == 0 {
				next := byte(0)
				if i+1 < len(expr) {
					next = expr[i+1]
				}
				if next != '.' && next != '?' {
					return i
				}
			}
		}
	}
	return -1
}

func jsTopLevelLogicalSegments(expr string) []string {
	var segments []string
	paren, bracket, brace := 0, 0, 0
	segStart := 0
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
		if paren == 0 && bracket == 0 && brace == 0 && i+1 < len(expr) &&
			((expr[i] == '&' && expr[i+1] == '&') || (expr[i] == '|' && expr[i+1] == '|')) {
			segments = append(segments, expr[segStart:i])
			i++
			segStart = i + 1
		}
	}
	segments = append(segments, expr[segStart:])
	return segments
}

func jsExpressionContainsLanguageCondition(expr string, extra map[string]bool, context string) bool {
	s := jsStripBalancedOuterParens(expr)
	if s == "" {
		return false
	}
	if s[0] == '!' && !strings.HasPrefix(s, "!=") {
		return jsExpressionContainsLanguageCondition(s[1:], extra, context)
	}
	if jsTextIsLanguageCondition(s, context) {
		return true
	}
	if jsConditionComparesInferredSubject(s, extra) {
		return true
	}
	if q := jsTopLevelQuestionIndex(s); q > 0 {
		if jsExpressionContainsLanguageCondition(s[:q], extra, context) {
			return true
		}
	}
	segments := jsTopLevelLogicalSegments(s)
	if len(segments) > 1 {
		for _, segment := range segments {
			if jsExpressionContainsLanguageCondition(segment, extra, context) {
				return true
			}
		}
	}
	if strings.HasPrefix(s, "(") {
		trimmed := strings.TrimLeft(s, " \t\r\n(")
		if jsTextIsLanguageCondition(trimmed, context) {
			return true
		}
	}
	// Try suffixes after expression prefixes (call argument, array/index
	// element, object key label, ternary branch) when a direct parse failed.
	for i := len(s) - 1; i >= 0; i-- {
		c := s[i]
		if c == '\'' || c == '"' || c == '`' {
			continue
		}
		if c == '(' || c == '[' || c == '{' || c == ':' || c == ',' || c == '?' {
			if i+1 < len(s) && jsExpressionContainsLanguageCondition(s[i+1:], extra, context) {
				return true
			}
		}
	}
	return false
}

func jsSwitchDiscriminantIsLanguage(text string, extra map[string]bool) bool {
	return jsTextIsLanguageSubject(text, extra)
}

func jsCollectParamNames(params string) map[string]bool {
	out := map[string]bool{}
	for len(params) > 0 {
		seg := params
		paren, bracket, brace := 0, 0, 0
		for i := 0; i < len(params); i++ {
			c := params[i]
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
			case ',':
				if paren == 0 && bracket == 0 && brace == 0 {
					seg = params[:i]
					params = params[i+1:]
					goto parseSeg
				}
			}
		}
		params = ""
	parseSeg:
		seg = strings.TrimSpace(seg)
		seg = strings.TrimPrefix(seg, "...")
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		if seg[0] == '[' || seg[0] == '{' {
			if name, ok := jsFirstPatternBinding(seg); ok && len(name) == 1 {
				out[name] = true
			}
			continue
		}
		if !isJSIdentifierStart(seg[0]) {
			continue
		}
		i := 1
		for i < len(seg) && isJSIdentifierByte(seg[i]) {
			i++
		}
		if i == 1 {
			out[seg[:i]] = true
		}
	}
	return out
}

func jsKeywordAt(source string, pos int, kw string) bool {
	if pos < 0 || pos+len(kw) > len(source) || !strings.HasPrefix(source[pos:], kw) {
		return false
	}
	if pos > 0 && isJSIdentifierByte(source[pos-1]) {
		return false
	}
	end := pos + len(kw)
	return end >= len(source) || !isJSIdentifierByte(source[end])
}

func jsSkipStatementEnd(source string, pos, end int) int {
	if end <= 0 || end > len(source) {
		end = len(source)
	}
	paren, bracket, brace := 0, 0, 0
	lastSig := byte(0)
	for i := pos; i < end; {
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
			if next := jsSkipRegexLiteral(source, i); next > i && next <= end {
				i = next
				lastSig = 'r'
				continue
			}
		}
		if c == '\'' || c == '"' {
			if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i && next <= end {
				i = next
				lastSig = 's'
				continue
			}
		}
		if c == '`' {
			if _, _, next, _, ok := jsParseTemplateLiteral(source, i); ok && next > i && next <= end {
				i = next
				lastSig = 's'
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
			} else if paren == 0 && bracket == 0 {
				return i
			}
		case ';':
			if paren == 0 && bracket == 0 && brace == 0 {
				return i + 1
			}
		case '\n', '\r':
			if paren == 0 && bracket == 0 && brace == 0 {
				switch lastSig {
				case '&', '|', '?', ':', '=', ',', '(', '[', '+', '-', '*', '/':
				default:
					return i
				}
			}
		}
		if c != ' ' && c != '\t' && c != '\r' && c != '\n' {
			lastSig = c
		}
		i++
	}
	return end
}

func jsParseReturnLiteralExpr(source string, pos, end int) (jsLiteralSpan, int, bool) {
	i := jsSkipMapSpace(source, pos)
	if i >= end {
		return jsLiteralSpan{}, 0, false
	}
	if source[i] == '(' {
		closePos := jsSkipBalanced(source, i, '(', ')')
		if closePos <= 0 || closePos > end {
			return jsLiteralSpan{}, 0, false
		}
		lit, next, ok := jsParseReturnLiteralExpr(source, i+1, closePos-1)
		if !ok {
			return jsLiteralSpan{}, 0, false
		}
		q := jsSkipMapSpace(source, next)
		if q < closePos-1 && source[q] != '+' {
			return jsLiteralSpan{}, 0, false
		}
		return lit, closePos, true
	}
	return jsParseDirectLiteral(source, i)
}

func jsFindBranchAssignmentEquals(source string, pos, end int) int {
	i := jsSkipMapSpace(source, pos)
	if i >= end {
		return -1
	}
	if source[i] == ':' {
		i++
		paren, bracket, brace, angle := 0, 0, 0, 0
		for i < end {
			c := source[i]
			if c == '\'' || c == '"' || c == '`' {
				return -1
			}
			if paren == 0 && bracket == 0 && brace == 0 && angle == 0 {
				if c == '=' && (i+1 >= end || (source[i+1] != '=' && source[i+1] != '>')) {
					break
				}
				if c == ';' || c == ',' || c == '}' || c == ')' {
					return -1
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
			case '<':
				angle++
			case '>':
				if angle > 0 {
					angle--
				}
			}
			i++
		}
	}
	if i < end && source[i] == '=' && (i+1 >= end || (source[i+1] != '=' && source[i+1] != '>')) {
		return i
	}
	return -1
}

func jsCollectMapLiteralValueLits(source string, openPos int) ([]jsLiteralSpan, int, bool) {
	entries, closePos, ok := parseJSObjectMap(source, openPos)
	if !ok {
		return nil, 0, false
	}
	var out []jsLiteralSpan
	for _, entry := range entries {
		if entry.hasKey && jsMapKeyIsTechnical(entry.key) {
			continue
		}
		if entry.hasLit {
			out = append(out, entry.lit)
		}
		if entry.nestedOpen >= 0 {
			if nested, _, ok := jsCollectMapLiteralValueLits(source, entry.nestedOpen); ok {
				out = append(out, nested...)
			}
		}
		if entry.nestedArray >= 0 {
			if nested, _, ok := jsCollectArrayLiteralValueLits(source, entry.nestedArray); ok {
				out = append(out, nested...)
			}
		}
	}
	return out, closePos, true
}

func jsCollectArrayLiteralValueLits(source string, openPos int) ([]jsLiteralSpan, int, bool) {
	closePos := jsSkipBalanced(source, openPos, '[', ']')
	if closePos <= 0 {
		return nil, 0, false
	}
	var out []jsLiteralSpan
	for i := openPos + 1; i < closePos-1; {
		i = jsSkipMapSpace(source, i)
		if i < closePos-1 && source[i] == ',' {
			i++
			continue
		}
		if i >= closePos-1 {
			break
		}
		if source[i] == '{' {
			if lits, cp, ok := jsCollectMapLiteralValueLits(source, i); ok {
				out = append(out, lits...)
				i = cp
				continue
			}
		}
		if source[i] == '[' {
			if lits, cp, ok := jsCollectArrayLiteralValueLits(source, i); ok {
				out = append(out, lits...)
				i = cp
				continue
			}
		}
		if source[i] == '\'' || source[i] == '"' || source[i] == '`' {
			if lit, next, ok := jsParseDirectLiteral(source, i); ok {
				out = append(out, lit)
				i = next
				continue
			}
		}
		i = jsSkipMapValueToDelimiter(source, i)
		if i < closePos-1 && source[i] == ',' {
			i++
		} else if i < closePos-1 && source[i] == ']' {
			break
		} else if i == openPos+1 {
			i++
		}
	}
	return out, closePos, true
}

func jsCollectReturnLiterals(source string, start, end int) []jsLiteralSpan {
	if start < 0 {
		start = 0
	}
	if end > len(source) {
		end = len(source)
	}
	var out []jsLiteralSpan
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
		if c == '=' && i+1 < end && source[i+1] == '>' {
			j := jsSkipMapSpace(source, i+2)
			if j < end && source[j] == '{' {
				if closePos := jsSkipBalanced(source, j, '{', '}'); closePos > 0 {
					i = closePos
					continue
				}
			}
			i += 2
			continue
		}
		if isJSIdentifierStart(c) {
			startIdent := i
			i++
			for i < end && isJSIdentifierByte(source[i]) {
				i++
			}
			word := source[startIdent:i]
			prev := byte(0)
			for j := startIdent - 1; j >= 0; j-- {
				if source[j] == ' ' || source[j] == '\t' || source[j] == '\r' || source[j] == '\n' {
					continue
				}
				prev = source[j]
				break
			}
			_ = prev
			if word != "function" && word != "return" {
				if eqPos := jsFindBranchAssignmentEquals(source, i, end); eqPos >= 0 {
					p := jsSkipMapSpace(source, eqPos+1)
					if p < end && source[p] == '{' {
						if lits, closePos, ok := jsCollectMapLiteralValueLits(source, p); ok && closePos > p {
							out = append(out, lits...)
							i = closePos
							continue
						}
					}
					if lit, next, ok := jsParseReturnLiteralExpr(source, p, end); ok {
						afterAssert := jsSkipMapTSAssertion(source, next)
						q := jsSkipMapSpace(source, afterAssert)
						valid := q >= end
						if !valid {
							if strings.ContainsAny(source[afterAssert:q], "\n\r") {
								valid = true
							} else {
								switch source[q] {
								case ';', '}', ',', '+':
									valid = true
								}
							}
						}
						if valid {
							out = append(out, lit)
							i = next
							continue
						}
					}
				}
			}
			if word == "class" {
				j := i
				for j < end && source[j] != '{' {
					j++
				}
				if j < end && source[j] == '{' {
					if closePos := jsSkipBalanced(source, j, '{', '}'); closePos > 0 {
						i = closePos
						continue
					}
				}
			}
			if word == "function" {
				// Skip nested function bodies so their returns are not attributed.
				j := i
				for j < end && source[j] != '(' && source[j] != '{' {
					j++
				}
				if j < end && source[j] == '(' {
					if close := jsSkipBalanced(source, j, '(', ')'); close > 0 {
						j = jsSkipJSSpace(source, close)
					}
				}
				if j < end && source[j] == '{' {
					if close := jsSkipBalanced(source, j, '{', '}'); close > 0 {
						i = close
						continue
					}
				}
				continue
			}
			if word == "return" {
				stmtEnd := jsSkipStatementEnd(source, i, end)
				lit, next, ok := jsParseReturnLiteralExpr(source, i, stmtEnd)
				if ok {
					q := jsSkipMapSpace(source, next)
					valid := true
					if q < stmtEnd {
						switch source[q] {
						case ';', '+', ')':
						default:
							valid = false
						}
					}
					if valid {
						out = append(out, lit)
					}
				} else if qPos := jsTopLevelQuestionIndex(source[i:stmtEnd]); qPos >= 0 {
					out = append(out, jsLanguageTernaryLiterals(source, i+qPos)...)
				} else {
					p := jsSkipMapSpace(source, i)
					if p < stmtEnd && source[p] == '{' {
						if lits, closePos, ok := jsCollectMapLiteralValueLits(source, p); ok && closePos > p {
							out = append(out, lits...)
						}
					}
				}
				i = stmtEnd
				continue
			}
			continue
		}
		i++
	}
	return out
}

func jsBlockEndsWithReturn(source string, contentStart, closeBraceIdx int) bool {
	if closeBraceIdx <= contentStart {
		return false
	}
	paren, bracket, brace := 0, 0, 0
	lastReturn := -1
	for i := contentStart; i < closeBraceIdx; {
		c := source[i]
		if c == '/' && i+1 < closeBraceIdx {
			if source[i+1] == '/' {
				i += 2
				for i < closeBraceIdx && source[i] != '\n' && source[i] != '\r' {
					i++
				}
				continue
			}
			if source[i+1] == '*' {
				i += 2
				for i+1 < closeBraceIdx && !(source[i] == '*' && source[i+1] == '/') {
					i++
				}
				if i+1 < closeBraceIdx {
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
		if isJSIdentifierStart(c) {
			startIdent := i
			i++
			for i < closeBraceIdx && isJSIdentifierByte(source[i]) {
				i++
			}
			if brace == 0 && paren == 0 && bracket == 0 && source[startIdent:i] == "return" {
				lastReturn = startIdent
			}
			continue
		}
		i++
	}
	if lastReturn < 0 {
		return false
	}
	stmtEnd := jsSkipStatementEnd(source, lastReturn+len("return"), closeBraceIdx)
	q := jsSkipMapSpace(source, stmtEnd)
	return q >= closeBraceIdx
}

func scanIfLanguageBranchAt(source string, base, pos int, extra map[string]bool, context string, emit func(jsLiteralSpan, int)) {
	n := len(source)
	j := jsSkipJSSpace(source, pos)
	if j >= n || source[j] != '(' {
		return
	}
	closePos := jsSkipBalanced(source, j, '(', ')')
	if closePos <= 0 {
		return
	}
	if !jsExpressionContainsLanguageCondition(source[j+1:closePos-1], extra, context) {
		return
	}
	parseArm := func(start int) ([]jsLiteralSpan, int, bool) {
		p := jsSkipMapSpace(source, start)
		if p >= n {
			return nil, n, false
		}
		if source[p] == '{' {
			braceEnd := jsSkipBalanced(source, p, '{', '}')
			if braceEnd <= 0 {
				return nil, p, false
			}
			lits := jsCollectReturnLiterals(source, p+1, braceEnd-1)
			return lits, braceEnd, jsBlockEndsWithReturn(source, p+1, braceEnd-1)
		}
		if isJSIdentifierStart(source[p]) && jsKeywordAt(source, p, "return") {
			stmtEnd := jsSkipStatementEnd(source, p+len("return"), n)
			lits := jsCollectReturnLiterals(source, p, stmtEnd)
			return lits, stmtEnd, true
		}
		stmtEnd := jsSkipStatementEnd(source, p, n)
		lits := jsCollectReturnLiterals(source, p, stmtEnd)
		return lits, stmtEnd, false
	}
	emitLits := func(lits []jsLiteralSpan) {
		for _, lit := range lits {
			emit(lit, base)
		}
	}
	lits, afterConsequent, terminates := parseArm(closePos)
	emitLits(lits)
	cur := jsSkipMapSpace(source, afterConsequent)
	if cur < n && source[cur] == ';' {
		cur = jsSkipMapSpace(source, cur+1)
	}
	if cur < n && jsKeywordAt(source, cur, "else") {
		afterElse := jsSkipMapSpace(source, cur+len("else"))
		if afterElse < n && jsKeywordAt(source, afterElse, "if") {
			return
		}
		litsElse, _, _ := parseArm(afterElse)
		emitLits(litsElse)
		return
	}
	if terminates && cur < n && jsKeywordAt(source, cur, "return") {
		litsFallback, _, _ := parseArm(cur)
		emitLits(litsFallback)
	}
}

func scanSwitchLanguageBranchAt(source string, base, pos int, extra map[string]bool, emit func(jsLiteralSpan, int)) {
	n := len(source)
	j := jsSkipJSSpace(source, pos)
	if j >= n || source[j] != '(' {
		return
	}
	closePos := jsSkipBalanced(source, j, '(', ')')
	if closePos <= 0 {
		return
	}
	if !jsSwitchDiscriminantIsLanguage(source[j+1:closePos-1], extra) {
		return
	}
	cur := jsSkipJSSpace(source, closePos)
	if cur >= n || source[cur] != '{' {
		return
	}
	braceEnd := jsSkipBalanced(source, cur, '{', '}')
	if braceEnd <= 0 {
		return
	}
	for _, lit := range jsCollectReturnLiterals(source, cur+1, braceEnd-1) {
		emit(lit, base)
	}
}
