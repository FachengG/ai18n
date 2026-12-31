package core

import "strings"

func parseArrayLocalePredicate(source string, openPos int) (method string, methodOpen, afterCall int, ok bool) {
	n := len(source)
	p := jsSkipJSSpace(source, openPos)
	wrappers := 0
	for p < n && source[p] == '(' && jsGroupingParenStart(source, p) {
		wrappers++
		p = jsSkipJSSpace(source, p+1)
	}
	if p >= n || source[p] != '[' {
		return "", 0, 0, false
	}
	i := p + 1
	values := 0
	for {
		i = jsSkipJSSpace(source, i)
		if i < n && source[i] == ']' {
			i++
			break
		}
		if i >= n || (source[i] != '\'' && source[i] != '"' && source[i] != '`') {
			return "", 0, 0, false
		}
		value, _, _, next, interpolated := jsStringLiteralAt(source, i)
		if next <= i || interpolated || !jsIsLocaleCodeValue(value) {
			return "", 0, 0, false
		}
		values++
		i = next
		i = jsSkipJSSpace(source, i)
		if i < n && source[i] == ',' {
			i++
			continue
		}
		if i < n && source[i] == ']' {
			i++
			break
		}
		return "", 0, 0, false
	}
	if values == 0 {
		return "", 0, 0, false
	}
	i = jsSkipJSSpace(source, i)
	closedBefore := 0
	for closedBefore < wrappers {
		j := jsSkipTSAssertion(source, i)
		if j < n && source[j] == ')' {
			closedBefore++
			i = jsSkipJSSpace(source, j+1)
			continue
		}
		break
	}
	j := i
	if j < n && source[j] == '?' && j+1 < n && source[j+1] == '.' {
		j++
	}
	if j >= n || source[j] != '.' {
		return "", 0, 0, false
	}
	j++
	nameStart := j
	for j < n && isJSIdentifierByte(source[j]) {
		j++
	}
	method = source[nameStart:j]
	callOpen, ok := jsCallOpenParen(source, j)
	if !ok {
		return "", 0, 0, false
	}
	methodOpen = callOpen
	closeCall := jsSkipBalanced(source, methodOpen, '(', ')')
	if closeCall <= 0 {
		return "", 0, 0, false
	}
	after := jsSkipJSSpace(source, closeCall)
	for w := closedBefore; w < wrappers; w++ {
		k := jsSkipTSAssertion(source, after)
		if k < n && source[k] == ')' {
			after = jsSkipJSSpace(source, k+1)
			continue
		}
		return "", 0, 0, false
	}
	return method, methodOpen, after, true
}

func parseArrayIncludesLanguageCondition(source string, openPos int) (jsLanguageCondition, bool) {
	method, methodOpen, afterCall, ok := parseArrayLocalePredicate(source, openPos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	switch method {
	case "includes":
		end, ok := jsParseSubjectExpression(source, methodOpen+1)
		if !ok {
			return jsLanguageCondition{}, false
		}
		i := jsSkipJSSpace(source, end)
		if i >= len(source) || (source[i] != ')' && source[i] != ',') {
			return jsLanguageCondition{}, false
		}
		return jsParseLogicalTail(source, afterCall)
	case "indexOf", "lastIndexOf":
		end, ok := jsParseSubjectExpression(source, methodOpen+1)
		if !ok {
			return jsLanguageCondition{}, false
		}
		i := jsSkipJSSpace(source, end)
		if i >= len(source) || (source[i] != ')' && source[i] != ',') {
			return jsLanguageCondition{}, false
		}
		after, ok := jsParseIndexOfComparison(source, afterCall)
		if !ok {
			return jsLanguageCondition{}, false
		}
		return jsParseLogicalTail(source, after)
	case "findIndex":
		param, body, _, ok := jsParseArrayCallback(source, methodOpen)
		if !ok || !jsCallbackBodyHasLanguageCheck(body, param) {
			return jsLanguageCondition{}, false
		}
		after, ok := jsParseIndexOfComparison(source, afterCall)
		if !ok {
			return jsLanguageCondition{}, false
		}
		return jsParseLogicalTail(source, after)
	case "some", "find", "every":
		param, body, _, ok := jsParseArrayCallback(source, methodOpen)
		if !ok || !jsCallbackBodyHasLanguageCheck(body, param) {
			return jsLanguageCondition{}, false
		}
		return jsParseLogicalTail(source, afterCall)
	}
	return jsLanguageCondition{}, false
}

func parseReversedArrayIndexOfCondition(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	if i < n && (source[i] == '-' || source[i] == '+') {
		i++
	}
	start := i
	for i < n && source[i] >= '0' && source[i] <= '9' {
		i++
	}
	if start == i {
		return jsLanguageCondition{}, false
	}
	i = jsSkipJSSpace(source, i)
	matched := false
	for _, op := range []string{"===", "!==", "==", "!=", ">=", "<=", ">", "<"} {
		if strings.HasPrefix(source[i:], op) {
			i += len(op)
			matched = true
			break
		}
	}
	if !matched {
		return jsLanguageCondition{}, false
	}
	i = jsSkipJSSpace(source, i)
	if i >= n {
		return jsLanguageCondition{}, false
	}
	method, methodOpen, afterCall, ok := parseArrayLocalePredicate(source, i)
	if !ok {
		return jsLanguageCondition{}, false
	}
	switch method {
	case "indexOf", "lastIndexOf":
		end, ok := jsParseSubjectExpression(source, methodOpen+1)
		if !ok {
			return jsLanguageCondition{}, false
		}
		j := jsSkipJSSpace(source, end)
		if j >= n || source[j] != ')' {
			return jsLanguageCondition{}, false
		}
		return jsParseLogicalTail(source, afterCall)
	case "findIndex":
		param, body, _, ok := jsParseArrayCallback(source, methodOpen)
		if !ok || !jsCallbackBodyHasLanguageCheck(body, param) {
			return jsLanguageCondition{}, false
		}
		return jsParseLogicalTail(source, afterCall)
	}
	return jsLanguageCondition{}, false
}

func jsParseIndexOfComparison(source string, pos int) (int, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	matched := false
	for _, op := range []string{"===", "!==", "==", "!=", ">=", "<=", ">", "<"} {
		if strings.HasPrefix(source[i:], op) {
			i += len(op)
			matched = true
			break
		}
	}
	if !matched {
		return pos, false
	}
	i = jsSkipJSSpace(source, i)
	if i < n && source[i] == '-' {
		i++
	}
	start := i
	for i < n && source[i] >= '0' && source[i] <= '9' {
		i++
	}
	if start == i {
		return pos, false
	}
	return jsSkipJSSpace(source, i), true
}

// jsParseArrayCallback parses the callback passed to array `.some()`/`.find()`.
// It returns the first parameter name, the callback body, and the offset after
// the closing method-call parenthesis.
func jsParseArrayCallback(source string, methodOpen int) (param, body string, closePos int, ok bool) {
	n := len(source)
	closePos = jsSkipBalanced(source, methodOpen, '(', ')')
	if closePos <= 0 {
		return "", "", 0, false
	}
	j := jsSkipJSSpace(source, methodOpen+1)
	if strings.HasPrefix(source[j:], "async") {
		after := j + len("async")
		if after < n && (source[after] == '(' || source[after] == ' ' || source[after] == '\t' || source[after] == '\r' || source[after] == '\n') {
			j = jsSkipJSSpace(source, after)
		}
	}
	if strings.HasPrefix(source[j:], "function") {
		after := j + len("function")
		if after < n && isJSIdentifierByte(source[after]) {
			return "", "", 0, false
		}
		j = jsSkipJSSpace(source, after)
		if j < n && isJSIdentifierStart(source[j]) {
			j++
			for j < n && isJSIdentifierByte(source[j]) {
				j++
			}
			j = jsSkipJSSpace(source, j)
		}
		if j >= n || source[j] != '(' {
			return "", "", 0, false
		}
		paramsEnd := jsSkipBalanced(source, j, '(', ')')
		if paramsEnd <= 0 {
			return "", "", 0, false
		}
		param, ok = jsFirstCallbackParam(source[j+1 : paramsEnd-1])
		if !ok {
			return "", "", 0, false
		}
		j = jsSkipJSSpace(source, paramsEnd)
		if j < n && source[j] == ':' {
			j = jsSkipJSSpace(source, jsSkipCallbackReturnType(source, j+1, true))
		}
		if j >= n || source[j] != '{' {
			return "", "", 0, false
		}
		braceEnd := jsSkipBalanced(source, j, '{', '}')
		if braceEnd <= 0 || braceEnd > closePos {
			return "", "", 0, false
		}
		return param, source[j+1 : braceEnd-1], closePos, true
	}
	if j < n && source[j] == '(' {
		paramsEnd := jsSkipBalanced(source, j, '(', ')')
		if paramsEnd <= 0 {
			return "", "", 0, false
		}
		param, ok = jsFirstCallbackParam(source[j+1 : paramsEnd-1])
		if !ok {
			return "", "", 0, false
		}
		j = jsSkipJSSpace(source, paramsEnd)
	} else {
		if j >= n || !isJSIdentifierStart(source[j]) {
			return "", "", 0, false
		}
		pStart := j
		j++
		for j < n && isJSIdentifierByte(source[j]) {
			j++
		}
		param = source[pStart:j]
		j = jsSkipJSSpace(source, j)
	}
	if j < n && source[j] == ':' {
		j = jsSkipJSSpace(source, jsSkipCallbackReturnType(source, j+1, false))
	}
	if j+1 >= n || source[j] != '=' || source[j+1] != '>' {
		return "", "", 0, false
	}
	bodyStart := j + 2
	if bodyStart >= closePos-1 {
		return "", "", 0, false
	}
	return param, source[bodyStart : closePos-1], closePos, true
}

func jsSkipCallbackTypeTail(source string, pos int, stopAtBrace, stopAtArrow bool) int {
	n := len(source)
	i := pos
	paren, bracket, brace, angle := 0, 0, 0, 0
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
		if paren == 0 && bracket == 0 && brace == 0 && angle == 0 {
			if stopAtBrace && c == '{' {
				return i
			}
			if stopAtArrow && c == '=' && i+1 < n && source[i+1] == '>' {
				return i
			}
			if !stopAtArrow && c == ',' {
				return i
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
		case '=':
			// Default value expressions extend to the top-level ','.
			if !stopAtBrace && !stopAtArrow && paren == 0 && bracket == 0 && brace == 0 && angle == 0 {
				for i < n && source[i] != ',' {
					c2 := source[i]
					if c2 == '\'' || c2 == '"' || c2 == '`' {
						if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i {
							i = next
							continue
						}
					}
					switch c2 {
					case '(', '[', '{':
						depth := 1
						openC, closeC := c2, byte(0)
						switch c2 {
						case '(':
							closeC = ')'
						case '[':
							closeC = ']'
						case '{':
							closeC = '}'
						}
						j := i + 1
						for j < n && depth > 0 {
							if source[j] == openC {
								depth++
							} else if source[j] == closeC {
								depth--
							}
							j++
						}
						i = j
						continue
					}
					i++
				}
				return i
			}
		}
		if stopAtBrace && c == '{' && paren == 0 && bracket == 0 && brace == 0 && angle == 0 {
			return i
		}
		i++
	}
	return i
}

func jsSkipCallbackReturnType(source string, pos int, stopAtBrace bool) int {
	return jsSkipCallbackTypeTail(source, pos, stopAtBrace, !stopAtBrace)
}

func jsFirstPatternBinding(pattern string) (string, bool) {
	i := jsSkipJSSpace(pattern, 0)
	for i < len(pattern) && pattern[i] == ',' {
		i = jsSkipJSSpace(pattern, i+1)
	}
	if i >= len(pattern) {
		return "", false
	}
	if strings.HasPrefix(pattern[i:], "...") {
		i += 3
		i = jsSkipJSSpace(pattern, i)
	}
	if i >= len(pattern) {
		return "", false
	}
	if pattern[i] == '[' || pattern[i] == '{' {
		openC, closeC := pattern[i], byte(']')
		if pattern[i] == '{' {
			closeC = '}'
		}
		closePos := jsSkipBalanced(pattern, i, openC, closeC)
		if closePos <= 0 {
			return "", false
		}
		return jsFirstPatternBinding(pattern[i+1 : closePos-1])
	}
	if !isJSIdentifierStart(pattern[i]) {
		return "", false
	}
	start := i
	i++
	for i < len(pattern) && isJSIdentifierByte(pattern[i]) {
		i++
	}
	name := pattern[start:i]
	j := jsSkipJSSpace(pattern, i)
	if j < len(pattern) && pattern[j] == ':' {
		alias, ok := jsFirstPatternBinding(pattern[j+1:])
		if ok {
			return alias, true
		}
	}
	return name, true
}

func jsFirstCallbackParam(params string) (string, bool) {
	first := ""
	i := 0
	for {
		i = jsSkipJSSpace(params, i)
		if i >= len(params) {
			return "", false
		}
		if strings.HasPrefix(params[i:], "...") {
			i += 3
			i = jsSkipJSSpace(params, i)
		}
		if i >= len(params) {
			return "", false
		}
		if params[i] == '[' || params[i] == '{' {
			openC, closeC := params[i], byte(']')
			if params[i] == '{' {
				closeC = '}'
			}
			closePos := jsSkipBalanced(params, i, openC, closeC)
			if closePos <= 0 {
				return "", false
			}
			name, ok := jsFirstPatternBinding(params[i+1 : closePos-1])
			if !ok {
				return "", false
			}
			if first == "" {
				first = name
			}
			i = closePos
		} else if isJSIdentifierStart(params[i]) {
			start := i
			i++
			for i < len(params) && isJSIdentifierByte(params[i]) {
				i++
			}
			if first == "" {
				first = params[start:i]
			}
		} else {
			return "", false
		}
		i = jsSkipJSSpace(params, i)
		if i < len(params) && params[i] == '?' {
			i = jsSkipJSSpace(params, i+1)
		}
		if i < len(params) && params[i] == ':' {
			i = jsSkipCallbackTypeTail(params, i+1, false, false)
		} else if i < len(params) && params[i] == '=' {
			i = jsSkipCallbackTypeTail(params, i, false, false)
		} else if i < len(params) && params[i] != ',' {
			return "", false
		}
		if i >= len(params) {
			return first, true
		}
		if params[i] != ',' {
			return "", false
		}
		i++
		if jsSkipJSSpace(params, i) >= len(params) {
			return "", false
		}
	}
}

func jsCallbackBodyHasLanguageCheck(body, param string) bool {
	param = strings.TrimSpace(param)
	if param == "" {
		return false
	}
	n := len(body)
	for i := 0; i < n; {
		c := body[i]
		if c == '/' && i+1 < n {
			if body[i+1] == '/' {
				i += 2
				for i < n && body[i] != '\n' && body[i] != '\r' {
					i++
				}
				continue
			}
			if body[i+1] == '*' {
				i += 2
				for i+1 < n && !(body[i] == '*' && body[i+1] == '/') {
					i++
				}
				if i+1 < n {
					i += 2
				}
				continue
			}
		}
		if c == '\'' || c == '"' || c == '`' {
			if _, _, _, next, _ := jsStringLiteralAt(body, i); next > i {
				i = next
				continue
			}
		}
		if isJSIdentifierStart(c) {
			identEnd := i + 1
			for identEnd < n && isJSIdentifierByte(body[identEnd]) {
				identEnd++
			}
			if body[i:identEnd] == param {
				afterParam := jsSkipCallbackParamAccess(body, identEnd)
				if jsCallbackReversedOperatorMatches(body, afterParam) {
					return true
				}
			}
		}
		if !isJSIdentifierStart(c) && c != '(' {
			i++
			continue
		}
		end, ok := jsParseSubjectExpression(body, i)
		if !ok || end <= i {
			i++
			continue
		}
		pos := jsSkipJSSpace(body, end)
		if jsCallbackMethodMatchesParam(body, pos, param) || jsCallbackOperatorMatchesParam(body, pos, param) {
			return true
		}
		i++
	}
	return false
}

func jsSkipNormalizationChain(source string, pos int) int {
	cur := pos
	for {
		i := jsSkipJSSpace(source, cur)
		if i >= len(source) {
			return i
		}
		k := i
		if k+1 < len(source) && source[k] == '?' && source[k+1] == '.' {
			k++
		}
		if k >= len(source) || source[k] != '.' {
			return i
		}
		nameStart := k + 1
		if nameStart >= len(source) || !isJSIdentifierStart(source[nameStart]) {
			return i
		}
		e := nameStart + 1
		for e < len(source) && isJSIdentifierByte(source[e]) {
			e++
		}
		if !isNormalizationMethod(source[nameStart:e]) {
			return i
		}
		openPos, ok := jsCallOpenParen(source, e)
		if !ok {
			return i
		}
		closePos := jsSkipBalanced(source, openPos, '(', ')')
		if closePos <= 0 {
			return i
		}
		cur = closePos
	}
}

func jsSkipCallbackParamAccess(source string, pos int) int {
	cur := pos
	for {
		next := jsSkipNormalizationChain(source, cur)
		p := jsSkipJSSpace(source, next)
		if p < len(source) && source[p] == '[' {
			closePos := jsSkipBalanced(source, p, '[', ']')
			if closePos > 0 {
				cur = closePos
				continue
			}
		}
		return next
	}
}

func jsCallbackReversedOperatorMatches(body string, pos int) bool {
	i := jsSkipJSSpace(body, pos)
	opStart := i
	for i < len(body) && (body[i] == '=' || body[i] == '!') {
		i++
	}
	op := body[opStart:i]
	if op != "===" && op != "!==" && op != "==" && op != "!=" {
		return false
	}
	i = jsSkipJSSpace(body, i)
	end, ok := jsParseSubjectExpression(body, i)
	return ok && end > i
}

func jsFirstTopLevelArg(s string) string {
	paren, bracket, brace := 0, 0, 0
	for i := 0; i < len(s); {
		c := s[i]
		if c == '\'' || c == '"' || c == '`' {
			if c == '`' {
				if _, _, next, _, ok := jsParseTemplateLiteral(s, i); ok && next > i {
					i = next
					continue
				}
			}
			if _, _, _, next, _ := jsStringLiteralAt(s, i); next > i {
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
		case ',':
			if paren == 0 && bracket == 0 && brace == 0 {
				return s[:i]
			}
		}
		i++
	}
	return s
}

func jsCallbackParamValueEnd(source string, pos int, param string) (int, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	if i >= n {
		return 0, false
	}
	for _, wrapper := range []string{"String", "Number", "Boolean"} {
		if strings.HasPrefix(source[i:], wrapper) {
			after := i + len(wrapper)
			if after < n && isJSIdentifierByte(source[after]) {
				continue
			}
			openPos, ok := jsCallOpenParen(source, after)
			if !ok {
				continue
			}
			closePos := jsSkipBalanced(source, openPos, '(', ')')
			if closePos <= 0 {
				continue
			}
			innerEnd, innerOK := jsCallbackParamValueEnd(source, openPos+1, param)
			if !innerOK || jsSkipJSSpace(source, innerEnd) != closePos-1 {
				continue
			}
			end, _ := jsConsumeNormalizationSuffix(source, closePos)
			return end, true
		}
	}
	if source[i] == '(' {
		closePos := jsSkipBalanced(source, i, '(', ')')
		if closePos > 0 {
			innerEnd, innerOK := jsCallbackParamValueEnd(source, i+1, param)
			if innerOK && jsSkipJSSpace(source, innerEnd) == closePos-1 {
				end, _ := jsConsumeNormalizationSuffix(source, closePos)
				return end, true
			}
		}
	}
	if !isJSIdentifierStart(source[i]) {
		return 0, false
	}
	j := i + 1
	for j < n && isJSIdentifierByte(source[j]) {
		j++
	}
	if source[i:j] != param {
		return 0, false
	}
	end, _ := jsConsumeNormalizationSuffix(source, j)
	return end, true
}

func jsCallbackMethodArgMatchesParam(arg, param string) bool {
	end, ok := jsCallbackParamValueEnd(arg, 0, param)
	if !ok {
		return false
	}
	return strings.TrimSpace(arg[end:]) == ""
}

func jsCallbackMethodMatchesParam(body string, pos int, param string) bool {
	i := jsSkipJSSpace(body, pos)
	if i+1 < len(body) && body[i] == '?' && body[i+1] == '.' {
		i++
	}
	if i >= len(body) || body[i] != '.' {
		return false
	}
	i++
	nameStart := i
	for i < len(body) && isJSIdentifierByte(body[i]) {
		i++
	}
	name := body[nameStart:i]
	if name != "startsWith" && name != "endsWith" && name != "includes" && name != "indexOf" && name != "lastIndexOf" {
		return false
	}
	openPos, ok := jsCallOpenParen(body, i)
	if !ok {
		return false
	}
	closePos := jsSkipBalanced(body, openPos, '(', ')')
	if closePos <= 0 {
		return false
	}
	arg := jsFirstTopLevelArg(body[openPos+1 : closePos-1])
	if !jsCallbackMethodArgMatchesParam(arg, param) {
		return false
	}
	if name == "indexOf" || name == "lastIndexOf" {
		_, ok := jsParseIndexOfComparison(body, closePos)
		return ok
	}
	return true
}

func jsCallbackOperatorMatchesParam(body string, pos int, param string) bool {
	i := jsSkipJSSpace(body, pos)
	opStart := i
	for i < len(body) && (body[i] == '=' || body[i] == '!') {
		i++
	}
	op := body[opStart:i]
	if op != "===" && op != "!==" && op != "==" && op != "!=" {
		return false
	}
	i = jsSkipJSSpace(body, i)
	end, ok := jsCallbackParamValueEnd(body, i, param)
	return ok && end > i
}

// parseParenthesizedLanguageCondition handles `(lang) === 'en' ?`,
// `((lang) === 'en') ?`, `(lang || 'en').toLowerCase() === 'zh' ?`, and
// nested grouping around a subject.
func parseParenthesizedLanguageCondition(source string, openPos int, context string) (jsLanguageCondition, bool) {
	closePos := jsSkipBalanced(source, openPos, '(', ')')
	if closePos <= 0 {
		return jsLanguageCondition{}, false
	}
	inner := source[openPos+1 : closePos-1]
	if !jsSubjectTextHasLanguage(inner) && !(context != "" && jsTextIsLanguageDerivedExpression(inner, context, map[string]bool{})) {
		return jsLanguageCondition{}, false
	}
	return jsParseConditionAfterSubject(source, closePos)
}

// jsParseConditionOperatorAndLiteral parses an equality operator and a
// locale-code literal starting at pos, returning the offset after the literal.
func jsParseConditionOperatorAndLiteral(source string, pos int) (int, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	opStart := i
	for i < n && (source[i] == '=' || source[i] == '!') {
		i++
	}
	op := source[opStart:i]
	if op != "===" && op != "!==" && op != "==" && op != "!=" {
		return pos, false
	}
	i = jsSkipJSSpace(source, i)
	if i >= n || (source[i] != '\'' && source[i] != '"' && source[i] != '`') {
		return pos, false
	}
	value, _, _, next, interpolated := jsStringLiteralAt(source, i)
	if next <= i || interpolated || !jsIsLocaleCodeValue(value) {
		return pos, false
	}
	return next, true
}

func jsParseQuestionTail(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	i := jsSkipJSSpace(source, pos)
	for i < n && source[i] == ')' {
		i = jsSkipJSSpace(source, i+1)
	}
	if i >= n || source[i] != '?' {
		return jsLanguageCondition{}, false
	}
	if i+1 < n && (source[i+1] == '.' || source[i+1] == '?') {
		return jsLanguageCondition{}, false
	}
	return jsLanguageCondition{questionPos: i, conditionEnd: i + 1}, true
}

// parseReversedLanguageCondition handles `'en' === lang ?` (including
// normalized subjects such as `'en' === lang.toLowerCase()` or
// `'en' === String(navigator.language || ”).toLowerCase()`) when a quoted
// locale code appears before the subject.
func parseReversedLanguageCondition(source string, quotePos int, context string) (jsLanguageCondition, bool) {
	value, _, _, next, interpolated := jsStringLiteralAt(source, quotePos)
	if next <= quotePos || interpolated || !jsIsLocaleCodeValue(value) {
		return jsLanguageCondition{}, false
	}
	n := len(source)
	i := jsSkipJSSpace(source, next)
	opStart := i
	for i < n && (source[i] == '=' || source[i] == '!') {
		i++
	}
	op := source[opStart:i]
	if op != "===" && op != "!==" && op != "==" && op != "!=" {
		return jsLanguageCondition{}, false
	}
	i = jsSkipJSSpace(source, i)
	end, ok := jsParseSubjectOrDerivedExpression(source, i, context)
	if !ok {
		return jsLanguageCondition{}, false
	}
	return jsParseQuestionTail(source, end)
}
