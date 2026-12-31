package core

import "strings"

// jsParseLanguageCondition parses a comparison or method check after an
// identifier chain, wrapper, normalization chain, or language getter:
// `=== 'en' ?`, lower/upper-case method chains, `getLang()`,
// `String(navigator.language || ”).toLowerCase().startsWith('zh')`,
// `.startsWith('en')` / `.endsWith` / `.includes`, slice/substring/split
// prefixes, bracket indexing (`navigator.languages?.[0]`), Intl locale getters,
// and optional wrapping parentheses.
func jsParseLanguageCondition(source string, chainEnd int, chain string) (jsLanguageCondition, bool) {
	return jsParseLanguageConditionContext(source, chainEnd, chain, source)
}

func jsParseLanguageConditionContext(source string, chainEnd int, chain, context string) (jsLanguageCondition, bool) {
	n := len(source)
	if chain == "String" || chain == "Number" || chain == "Boolean" {
		j := jsSkipJSSpace(source, chainEnd)
		if j < n && source[j] == '(' {
			closePos := jsSkipBalanced(source, j, '(', ')')
			if closePos > 0 && (jsSubjectTextHasLanguage(source[j+1:closePos-1]) ||
				(context != "" && jsTextIsLanguageDerivedExpression(source[j+1:closePos-1], context, map[string]bool{}))) {
				return jsParseConditionAfterSubject(source, closePos)
			}
		}
		return jsLanguageCondition{}, false
	}
	if receiver, ok := jsHasChainReceiver(chain); ok {
		if jsReceiverNameHasLocaleContainer(source, receiver, context) {
			if cond, ok := parseHasLanguageCondition(source, chainEnd); ok {
				return cond, true
			}
		}
	} else if receiver, method, ok := jsArrayChainMethod(chain); ok {
		if jsReceiverNameHasLocaleArray(source, receiver, context) {
			if cond, ok := parseReceiverArrayMethodCondition(source, chainEnd, method, context); ok {
				return cond, true
			}
		}
	} else if jsReceiverNameHasLocaleArray(source, chain, context) {
		if method, callPos, ok := jsParseArrayMethodSuffix(source, chainEnd); ok {
			if cond, ok := parseReceiverArrayMethodCondition(source, callPos, method, context); ok {
				return cond, true
			}
		}
	} else if receiver, ok := jsHasOwnPropertyChainReceiver(chain); ok {
		if jsReceiverNameHasLocaleObject(source, receiver, context) {
			if cond, ok := parseSubjectCheckMethodConditionContext(source, chainEnd, context); ok {
				return cond, true
			}
		}
	} else if jsReceiverNameHasLocaleContainer(source, chain, context) {
		if cond, ok := parseHasCallAfterReceiver(source, chainEnd); ok {
			return cond, true
		}
	}
	hasLanguage := jsChainIsLanguageRelated(chain)
	if !hasLanguage && context != "" {
		hasLanguage = jsChainSubjectDerivedLanguage(chain, context)
		if hasLanguage {
			if suffixEnd := jsSkipTSTrailingSuffix(source, chainEnd); suffixEnd > chainEnd {
				if cond, ok := jsParseTrailingMethodCondition(source, suffixEnd); ok {
					return cond, true
				}
				if cond, ok := jsParseTrailingRegexMethodCondition(source, suffixEnd); ok {
					return cond, true
				}
				if cond, ok := jsParseTrailingIndexOfCondition(source, suffixEnd); ok {
					return cond, true
				}
				if cond, ok := jsParseTrailingRegexMethodCondition(source, suffixEnd); ok {
					return cond, true
				}
			}
		}
	}
	if hasLanguage {
		if jsChainMethodName(chain) != "" {
			if cond, ok := jsParseMethodCallConditionAt(source, chainEnd); ok {
				return cond, true
			}
			return jsLanguageCondition{}, false
		}
		if last := jsLastChainSegment(chain); last == "match" {
			if cond, ok := parseSubjectRegexLanguageCondition(source, chainEnd); ok {
				return cond, true
			}
		} else if last == "search" {
			if cond, ok := parseSubjectRegexSearchCondition(source, chainEnd); ok {
				return cond, true
			}
		}
		if last := jsLastChainSegment(chain); last == "indexOf" || last == "lastIndexOf" {
			if cond, ok := parseSubjectIndexOfLanguageCondition(source, chainEnd); ok {
				return cond, true
			}
		}
	}
	pos := chainEnd
	if name := jsLastChainSegment(chain); isNormalizationMethod(name) {
		j := jsSkipJSSpace(source, pos)
		if openPos, ok := jsCallOpenParen(source, j); ok {
			if closePos := jsSkipBalanced(source, openPos, '(', ')'); closePos > 0 {
				pos = closePos
			}
		}
	}
	end, added := jsConsumeNormalizationSuffix(source, pos)
	return jsFinishConditionAfterSubject(source, end, hasLanguage || added)
}

func jsFinishConditionAfterSubject(source string, pos int, subjectLanguage bool) (jsLanguageCondition, bool) {
	if !subjectLanguage {
		return jsLanguageCondition{}, false
	}
	pos = jsSkipMapSpace(source, pos)
	if cond, ok := jsParseTrailingMethodCondition(source, pos); ok {
		return cond, true
	}
	if cond, ok := jsParseTrailingRegexMethodCondition(source, pos); ok {
		return cond, true
	}
	if cond, ok := jsParseTrailingIndexOfCondition(source, pos); ok {
		return cond, true
	}
	afterLit, ok := jsParseConditionOperatorAndLiteral(source, pos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	return jsParseQuestionTail(source, afterLit)
}

func jsParseConditionAfterSubject(source string, pos int) (jsLanguageCondition, bool) {
	end, _ := jsConsumeNormalizationSuffix(source, pos)
	return jsFinishConditionAfterSubject(source, end, true)
}

func jsChainMethodName(chain string) string {
	for _, name := range []string{"startsWith", "endsWith", "includes"} {
		if strings.HasSuffix(chain, "."+name) || strings.HasSuffix(chain, "?."+name) {
			return name
		}
	}
	return ""
}

func jsLastChainSegment(chain string) string {
	chain = strings.TrimSuffix(chain, "?")
	idx := strings.LastIndex(chain, ".")
	if idx < 0 {
		return strings.TrimSuffix(chain, "?")
	}
	return strings.TrimSuffix(chain[idx+1:], "?")
}

func isNormalizationMethod(name string) bool {
	switch name {
	case "toLowerCase", "toUpperCase", "toLocaleLowerCase", "toLocaleUpperCase",
		"trim", "trimStart", "trimEnd", "slice", "substring", "substr", "split",
		"replace", "replaceAll", "padStart", "padEnd", "normalize", "concat":
		return true
	}
	return false
}

// jsConsumeNormalizationSuffix consumes postfix normalization/indexing syntax
// after a subject expression (empty calls, `.toLowerCase()`, slice/split args,
// `[0]`/`?.[0]` indexing, property access) and reports whether a language-like
// property was encountered. It stops before condition methods
// (`.startsWith(`, `.endsWith(`, `.includes(`, `.some(`, `.find(`).
func jsConsumeNormalizationSuffix(source string, pos int) (int, bool) {
	n := len(source)
	addedLanguage := false
	for {
		i := jsSkipMapSpace(source, pos)
		if i >= n {
			return pos, addedLanguage
		}
		// Optional-chained bracket indexing: ?.[0]
		if i+2 < n && source[i] == '?' && source[i+1] == '.' && source[i+2] == '[' {
			if closePos := jsSkipBalanced(source, i+2, '[', ']'); closePos > 0 {
				pos = closePos
				continue
			}
			return pos, addedLanguage
		}
		// Bracket indexing: [0]
		if source[i] == '[' {
			if closePos := jsSkipBalanced(source, i, '[', ']'); closePos > 0 {
				pos = closePos
				continue
			}
			return pos, addedLanguage
		}
		// Empty argument calls: foo() or foo?.()
		if next, ok := jsSkipEmptyMethodCall(source, i); ok {
			pos = next
			continue
		}
		k := i
		if k+1 < n && source[k] == '?' && source[k+1] == '.' {
			k++
		}
		if k >= n || source[k] != '.' {
			return i, addedLanguage
		}
		nameStart := k + 1
		if nameStart >= n || !isJSIdentifierStart(source[nameStart]) {
			return i, addedLanguage
		}
		e := nameStart + 1
		for e < n && isJSIdentifierByte(source[e]) {
			e++
		}
		name := source[nameStart:e]
		callOpen, hasCall := jsCallOpenParen(source, e)
		if hasCall {
			if name == "startsWith" || name == "endsWith" || name == "includes" || name == "some" || name == "find" || name == "every" || name == "indexOf" || name == "findIndex" {
				return i, addedLanguage
			}
			if isNormalizationMethod(name) {
				if closePos := jsSkipBalanced(source, callOpen, '(', ')'); closePos > 0 {
					pos = closePos
					continue
				}
				return i, addedLanguage
			}
			if next, ok := jsSkipEmptyMethodCall(source, e); ok {
				if jsIdentifierHasLanguageToken(name) {
					addedLanguage = true
				}
				pos = next
				continue
			}
			return i, addedLanguage
		}
		if jsIdentifierHasLanguageToken(name) {
			addedLanguage = true
		}
		pos = e
	}
}

// jsCallOpenParen returns the offset of the '(' for a call at pos, accepting
// both direct calls `(` and optional calls `?.(`.
func jsCallOpenParen(source string, pos int) (int, bool) {
	n := len(source)
	i := jsSkipMapSpace(source, pos)
	if i+1 < n && source[i] == '?' && source[i+1] == '.' {
		j := jsSkipMapSpace(source, i+2)
		if j < n && source[j] == '(' {
			return j, true
		}
		return 0, false
	}
	if i < n && source[i] == '(' {
		return i, true
	}
	return 0, false
}

func jsSkipTSGenericArgs(source string, pos int) int {
	if pos < 0 || pos >= len(source) || source[pos] != '<' {
		return pos
	}
	depth := 0
	for i := pos; i < len(source); i++ {
		c := source[i]
		if c == '\'' || c == '"' || c == '`' {
			if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i {
				i = next - 1
				continue
			}
		}
		switch c {
		case '<':
			depth++
		case '>':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return pos
}

func jsParseMethodCallConditionAt(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	openPos, ok := jsCallOpenParen(source, pos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	i := jsSkipJSSpace(source, openPos+1)
	if i >= n || (source[i] != '\'' && source[i] != '"' && source[i] != '`') {
		return jsLanguageCondition{}, false
	}
	value, _, _, next, interpolated := jsStringLiteralAt(source, i)
	if next <= i || interpolated || !jsIsLocaleCodeValue(value) {
		return jsLanguageCondition{}, false
	}
	i = jsSkipJSSpace(source, next)
	if i >= n || source[i] != ')' {
		return jsLanguageCondition{}, false
	}
	return jsParseQuestionTail(source, i+1)
}

func jsSkipEmptyMethodCall(source string, pos int) (int, bool) {
	openPos, ok := jsCallOpenParen(source, pos)
	if !ok {
		return pos, false
	}
	j := jsSkipJSSpace(source, openPos+1)
	if j < len(source) && source[j] == ')' {
		return j + 1, true
	}
	return pos, false
}

func jsParseTrailingMethodCondition(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	if i < n && source[i] == '?' && i+1 < n && source[i+1] == '.' {
		i++
	}
	if i >= n || source[i] != '.' {
		return jsLanguageCondition{}, false
	}
	i++
	nameStart := i
	for i < n && isJSIdentifierByte(source[i]) {
		i++
	}
	name := source[nameStart:i]
	if name != "startsWith" && name != "endsWith" && name != "includes" {
		return jsLanguageCondition{}, false
	}
	return jsParseMethodCallConditionAt(source, i)
}

func jsParseTrailingRegexMethodCondition(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	if i+1 < n && source[i] == '?' && source[i+1] == '.' {
		i++
	}
	if i >= n || source[i] != '.' {
		return jsLanguageCondition{}, false
	}
	i++
	nameStart := i
	for i < n && isJSIdentifierByte(source[i]) {
		i++
	}
	name := source[nameStart:i]
	if name == "match" {
		return parseSubjectRegexLanguageCondition(source, i)
	}
	if name == "search" {
		return parseSubjectRegexSearchCondition(source, i)
	}
	return jsLanguageCondition{}, false
}

func parseSubjectIndexOfLanguageCondition(source string, pos int) (jsLanguageCondition, bool) {
	openPos, ok := jsCallOpenParen(source, pos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	closeCall := jsSkipBalanced(source, openPos, '(', ')')
	if closeCall <= 0 {
		return jsLanguageCondition{}, false
	}
	i := jsSkipJSSpace(source, openPos+1)
	if i >= len(source) || (source[i] != '\'' && source[i] != '"' && source[i] != '`') {
		return jsLanguageCondition{}, false
	}
	value, _, _, next, interpolated := jsStringLiteralAt(source, i)
	if next <= i || interpolated || !jsIsLocaleCodeValue(value) {
		return jsLanguageCondition{}, false
	}
	i = jsSkipJSSpace(source, next)
	if i < closeCall-1 && source[i] != ',' {
		return jsLanguageCondition{}, false
	}
	after, ok := jsParseIndexOfComparison(source, closeCall)
	if !ok {
		return jsLanguageCondition{}, false
	}
	return jsParseLogicalTail(source, after)
}

func jsParseTrailingIndexOfCondition(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	if i+1 < n && source[i] == '?' && source[i+1] == '.' {
		i++
	}
	if i >= n || source[i] != '.' {
		return jsLanguageCondition{}, false
	}
	i++
	nameStart := i
	for i < n && isJSIdentifierByte(source[i]) {
		i++
	}
	name := source[nameStart:i]
	if name != "indexOf" && name != "lastIndexOf" {
		return jsLanguageCondition{}, false
	}
	return parseSubjectIndexOfLanguageCondition(source, i)
}

// jsParseSubjectExpression parses a language subject expression at pos
// (identifier chain, wrapper, parenthesized fallback, normalization suffixes)
// and returns the end offset and whether it is language-related.
func jsParseSubjectExpression(source string, pos int) (int, bool) {
	n := len(source)
	pos = jsSkipMapSpace(source, pos)
	if pos >= n {
		return 0, false
	}
	if source[pos] == '<' {
		if end := jsSkipTSGenericArgs(source, pos); end > pos && end < n {
			pos = jsSkipMapSpace(source, end)
		}
	}
	if pos >= n {
		return 0, false
	}
	if source[pos] == '(' {
		closePos := jsSkipBalanced(source, pos, '(', ')')
		if closePos <= 0 || !jsSubjectTextHasLanguage(source[pos+1:closePos-1]) {
			return 0, false
		}
		end, _ := jsConsumeNormalizationSuffix(source, closePos)
		return end, true
	}
	if !isJSIdentifierStart(source[pos]) {
		return 0, false
	}
	chainEnd := jsReadIdentifierChain(source, pos)
	chain := source[pos:chainEnd]
	if chain == "String" || chain == "Number" || chain == "Boolean" {
		j := jsSkipMapSpace(source, chainEnd)
		if j < n && source[j] == '(' {
			closePos := jsSkipBalanced(source, j, '(', ')')
			if closePos > 0 && jsSubjectTextHasLanguage(source[j+1:closePos-1]) {
				end, _ := jsConsumeNormalizationSuffix(source, closePos)
				return end, true
			}
		}
		return 0, false
	}
	base := chain
	chainPos := chainEnd
	method := jsChainMethodName(chain)
	if method == "" && strings.Contains(chain, ".") {
		if last := jsLastChainSegment(chain); last == "indexOf" || last == "lastIndexOf" {
			method = last
		}
	}
	if method != "" {
		suffix := "." + method
		if strings.HasSuffix(chain, "?."+method) {
			suffix = "?." + method
		}
		base = strings.TrimSuffix(strings.TrimSuffix(chain[:len(chain)-len(suffix)], "?"), "?")
		chainPos = pos + len(base)
	}
	hasLanguage := jsChainIsLanguageRelated(base)
	nextPos := chainPos
	if name := jsLastChainSegment(base); isNormalizationMethod(name) {
		j := jsSkipMapSpace(source, nextPos)
		if j < n && source[j] == '(' {
			if closePos := jsSkipBalanced(source, j, '(', ')'); closePos > 0 {
				nextPos = closePos
			}
		}
	}
	end, added := jsConsumeNormalizationSuffix(source, nextPos)
	if hasLanguage || added {
		return end, true
	}
	return 0, false
}

func jsSubjectTextHasLanguage(expr string) bool {
	for i := 0; i < len(expr); {
		c := expr[i]
		if c == '/' && i+1 < len(expr) {
			if expr[i+1] == '/' {
				i += 2
				for i < len(expr) && expr[i] != '\n' && expr[i] != '\r' {
					i++
				}
				continue
			}
			if expr[i+1] == '*' {
				i += 2
				for i+1 < len(expr) && !(expr[i] == '*' && expr[i+1] == '/') {
					i++
				}
				if i+1 < len(expr) {
					i += 2
				}
				continue
			}
		}
		if c == '`' {
			if _, _, end, _, ok := jsParseTemplateLiteral(expr, i); ok && end > i {
				i = end
				continue
			}
		}
		if c == '\'' || c == '"' {
			if _, _, _, next, _ := jsStringLiteralAt(expr, i); next > i {
				i = next
				continue
			}
		}
		if isJSIdentifierStart(c) {
			start := i
			i++
			for i < len(expr) && isJSIdentifierByte(expr[i]) {
				i++
			}
			if jsIdentifierHasLanguageToken(expr[start:i]) {
				return true
			}
			continue
		}
		i++
	}
	return false
}

// jsSkipBalanced returns the offset after the delimiter matching source[open],
// skipping strings, templates, comments and regex literals.
func jsSkipBalanced(source string, open int, openCh, closeCh byte) int {
	n := len(source)
	if open < 0 || open >= n || source[open] != openCh {
		return 0
	}
	depth := 0
	for i := open; i < n; {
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
		if c == '`' {
			if _, _, end, _, ok := jsParseTemplateLiteral(source, i); ok && end > i {
				i = end
				continue
			}
		}
		if c == '\'' || c == '"' {
			if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i {
				i = next
				continue
			}
		}
		if c == openCh {
			depth++
		} else if c == closeCh {
			depth--
			if depth == 0 {
				return i + 1
			}
		}
		i++
	}
	return 0
}

func jsRegexPatternLooksLocale(pattern string) bool {
	for i := 0; i < len(pattern); {
		c := pattern[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			start := i
			i++
			for i < len(pattern) && ((pattern[i] >= 'a' && pattern[i] <= 'z') || (pattern[i] >= 'A' && pattern[i] <= 'Z')) {
				i++
			}
			if jsCommonLocaleCodes[strings.ToLower(pattern[start:i])] {
				return true
			}
			continue
		}
		i++
	}
	return false
}

func jsSkipRegexFlags(source string, pos int) int {
	i := pos
	for i < len(source) && ((source[i] >= 'a' && source[i] <= 'z') || (source[i] >= 'A' && source[i] <= 'Z')) {
		i++
	}
	return i
}

// jsParseRegexTail parses the tail of a regex-based condition, including
// comparisons against boolean/null/number literals and `&&`/`||` continuations
// before the ternary '?'.
func jsParseLogicalTail(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	for {
		// Skip postfix member/optional-call chains (e.g. `?.toString()`).
		for {
			i = jsSkipMapSpace(source, i)
			if i+1 < n && source[i] == '?' && source[i+1] == '.' {
				i += 2
			} else if i < n && source[i] == '.' {
				i++
			} else {
				break
			}
			i = jsSkipMapSpace(source, i)
			if i < n && isJSIdentifierStart(source[i]) {
				for i < n && isJSIdentifierByte(source[i]) {
					i++
				}
			}
			if openPos, ok := jsCallOpenParen(source, i); ok {
				if closePos := jsSkipBalanced(source, openPos, '(', ')'); closePos > 0 {
					i = closePos
				}
			}
		}
		i = jsSkipJSSpace(source, i)
		if i+1 >= n || !((source[i] == '&' && source[i+1] == '&') || (source[i] == '|' && source[i+1] == '|')) {
			break
		}
		i += 2
		paren, bracket, brace := 0, 0, 0
		for i < n {
			c := source[i]
			if c == '\'' || c == '"' || c == '`' {
				if c == '`' {
					if _, _, next, _, ok := jsParseTemplateLiteral(source, i); ok && next > i {
						i = next
						continue
					}
				}
				if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i {
					i = next
					continue
				}
			}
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
				if jsLooksLikeRegexStart(source, i) {
					if next := jsSkipRegexLiteral(source, i); next > i {
						i = next
						continue
					}
				}
			}
			if paren == 0 && bracket == 0 && brace == 0 {
				if c == '?' && i+1 < n && (source[i+1] == '.' || source[i+1] == '?') {
					i += 2
					continue
				}
				if c == '?' || c == ')' || c == ',' || c == ';' || c == ':' || c == '\n' || c == '\r' {
					break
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
			i++
		}
	}
	return jsParseQuestionTail(source, i)
}

func jsParseRegexTail(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	for _, op := range []string{"===", "!==", "==", "!=", "<=", ">=", "<", ">"} {
		if !strings.HasPrefix(source[i:], op) {
			continue
		}
		j := jsSkipJSSpace(source, i+len(op))
		matched := false
		jStart := j
		if j < n && (source[j] == '-' || source[j] == '+') {
			j++
		}
		digitsStart := j
		for j < n && source[j] >= '0' && source[j] <= '9' {
			j++
		}
		if digitsStart < j {
			i = j
			matched = true
		} else {
			j = jStart
			for _, lit := range []string{"true", "false", "null", "undefined"} {
				if strings.HasPrefix(source[j:], lit) {
					after := j + len(lit)
					if after >= n || !isJSIdentifierByte(source[after]) {
						i = after
						matched = true
						break
					}
				}
			}
		}
		if !matched {
			return jsLanguageCondition{}, false
		}
		break
	}
	return jsParseLogicalTail(source, i)
}

func jsParseRegexTestAfterRegex(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	if i+1 < n && source[i] == '?' && source[i+1] == '.' {
		i++
	}
	if i >= n || source[i] != '.' {
		return jsLanguageCondition{}, false
	}
	i++
	nameStart := i
	for i < n && isJSIdentifierByte(source[i]) {
		i++
	}
	name := source[nameStart:i]
	if name != "test" && name != "exec" {
		return jsLanguageCondition{}, false
	}
	openPos, ok := jsCallOpenParen(source, i)
	if !ok {
		return jsLanguageCondition{}, false
	}
	endSubject, ok := jsParseSubjectExpression(source, openPos+1)
	if !ok {
		return jsLanguageCondition{}, false
	}
	i = jsSkipJSSpace(source, endSubject)
	if i >= n || source[i] != ')' {
		return jsLanguageCondition{}, false
	}
	return jsParseRegexTail(source, i+1)
}

// parseRegexLanguageCondition handles `/^zh/i.test(subject) ?` and
// `/^zh/i.exec(subject) ?` where the regex literal appears before the call.
func parseRegexLanguageCondition(source string, regexPos int) (jsLanguageCondition, bool) {
	n := len(source)
	end := jsSkipRegexLiteral(source, regexPos)
	if end <= regexPos+1 || end > n || source[end-1] != '/' {
		return jsLanguageCondition{}, false
	}
	if !jsRegexPatternLooksLocale(source[regexPos+1 : end-1]) {
		return jsLanguageCondition{}, false
	}
	i := jsSkipRegexFlags(source, end)
	return jsParseRegexTestAfterRegex(source, i)
}

func parseWrappedRegexLanguageCondition(source string, openPos int) (jsLanguageCondition, bool) {
	closePos := jsSkipBalanced(source, openPos, '(', ')')
	if closePos <= 0 {
		return jsLanguageCondition{}, false
	}
	i := jsSkipJSSpace(source, openPos+1)
	if i >= len(source) || source[i] != '/' {
		return jsLanguageCondition{}, false
	}
	end := jsSkipRegexLiteral(source, i)
	if end <= i+1 || end > len(source) || source[end-1] != '/' {
		return jsLanguageCondition{}, false
	}
	if !jsRegexPatternLooksLocale(source[i+1 : end-1]) {
		return jsLanguageCondition{}, false
	}
	j := jsSkipRegexFlags(source, end)
	if jsSkipJSSpace(source, j) != closePos-1 {
		return jsLanguageCondition{}, false
	}
	return jsParseRegexTestAfterRegex(source, closePos)
}

func parseSubjectRegexCall(source string, pos int) (afterCall int, ok bool) {
	openPos, ok := jsCallOpenParen(source, pos)
	if !ok {
		return 0, false
	}
	i := jsSkipJSSpace(source, openPos+1)
	if i >= len(source) || source[i] != '/' {
		return 0, false
	}
	end := jsSkipRegexLiteral(source, i)
	if end <= i+1 || end > len(source) || source[end-1] != '/' {
		return 0, false
	}
	if !jsRegexPatternLooksLocale(source[i+1 : end-1]) {
		return 0, false
	}
	i = jsSkipRegexFlags(source, end)
	i = jsSkipJSSpace(source, i)
	if i >= len(source) || source[i] != ')' {
		return 0, false
	}
	return i + 1, true
}

// parseSubjectRegexLanguageCondition handles `subject.match(/^zh/i) ?`.
func parseSubjectRegexLanguageCondition(source string, pos int) (jsLanguageCondition, bool) {
	after, ok := parseSubjectRegexCall(source, pos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	return jsParseRegexTail(source, after)
}

func parseSubjectRegexSearchCondition(source string, pos int) (jsLanguageCondition, bool) {
	after, ok := parseSubjectRegexCall(source, pos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	if end, ok := jsParseIndexOfComparison(source, after); ok {
		return jsParseLogicalTail(source, end)
	}
	return jsParseRegexTail(source, after)
}

// jsSkipTSAssertion skips a TypeScript `as <type>` or `satisfies <type>`
// assertion between a parenthesized array literal and its closing ')'.
func jsSkipTSAssertion(source string, pos int) int {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	for _, keyword := range []string{"as", "satisfies"} {
		if !strings.HasPrefix(source[i:], keyword) {
			continue
		}
		after := i + len(keyword)
		if after < n && isJSIdentifierByte(source[after]) {
			continue
		}
		if after >= n || (source[after] != ' ' && source[after] != '\t' && source[after] != '\r' && source[after] != '\n') {
			continue
		}
		j := jsSkipJSSpace(source, after)
		paren, bracket, brace, angle := 0, 0, 0, 0
		for j < n {
			c := source[j]
			if c == '\'' || c == '"' || c == '`' {
				if _, _, _, next, _ := jsStringLiteralAt(source, j); next > j {
					j = next
					continue
				}
			}
			switch c {
			case '(':
				paren++
			case ')':
				if paren > 0 {
					paren--
				} else if bracket == 0 && brace == 0 && angle == 0 {
					return j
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
			j++
		}
		return j
	}
	return i
}
