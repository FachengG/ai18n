package core

import "strings"

func jsArrayLiteralHasLocaleCodes(source string, pos int) (int, bool) {
	closePos := jsSkipBalanced(source, pos, '[', ']')
	if closePos <= 0 {
		return 0, false
	}
	i := pos + 1
	localeCount := 0
	for i < closePos-1 {
		i = jsSkipMapSpace(source, i)
		if i < closePos-1 && source[i] == ',' {
			i++
			continue
		}
		if i >= closePos-1 {
			break
		}
		lit, next, ok := jsParseDirectLiteral(source, i)
		if !ok || lit.interpolated || !jsIsLocaleCodeValue(lit.value) {
			return 0, false
		}
		localeCount++
		i = jsSkipMapSpace(source, next)
		if i < closePos-1 && source[i] == ',' {
			i++
			continue
		}
		if i != closePos-1 {
			return 0, false
		}
	}
	if localeCount < 1 {
		return 0, false
	}
	return closePos, true
}

func jsMapPairArrayHasLocaleKeys(source string, arrayPos int) (int, bool) {
	arrayClose := jsSkipBalanced(source, arrayPos, '[', ']')
	if arrayClose <= 0 {
		return 0, false
	}
	i := arrayPos + 1
	localeCount := 0
	for i < arrayClose-1 {
		i = jsSkipMapSpace(source, i)
		if i < arrayClose-1 && source[i] == ',' {
			i++
			continue
		}
		if i >= arrayClose-1 {
			break
		}
		if source[i] != '[' {
			return 0, false
		}
		innerClose := jsSkipBalanced(source, i, '[', ']')
		if innerClose <= 0 || innerClose > arrayClose {
			return 0, false
		}
		k := jsSkipMapSpace(source, i+1)
		keyLit, keyNext, ok := jsParseDirectLiteral(source, k)
		if !ok || keyLit.interpolated {
			return 0, false
		}
		isLocale := jsIsLocaleCodeValue(keyLit.value)
		isFallback := false
		if !isLocale {
			switch strings.ToLower(keyLit.value) {
			case "default", "fallback":
				isFallback = true
			}
		}
		if !isLocale && !isFallback {
			return 0, false
		}
		if isLocale {
			localeCount++
		}
		k = jsSkipMapSpace(source, keyNext)
		if k >= innerClose-1 || source[k] != ',' {
			return 0, false
		}
		i = innerClose
	}
	if localeCount < 1 {
		return 0, false
	}
	return arrayClose, true
}

func jsNewMapSetHasLocaleLiterals(source string, pos int) (int, bool) {
	if !jsKeywordAt(source, pos, "new") {
		return 0, false
	}
	n := len(source)
	j := jsSkipMapSpace(source, pos+len("new"))
	chainEnd := jsReadIdentifierChain(source, j)
	ctor := strings.TrimSpace(source[j:chainEnd])
	if ctor != "Map" && ctor != "Set" {
		return 0, false
	}
	callEnd := chainEnd
	if callEnd < n && source[callEnd] == '<' {
		callEnd = jsSkipTSGenericArgs(source, callEnd)
	}
	openPos, ok := jsCallOpenParen(source, callEnd)
	if !ok {
		return 0, false
	}
	closeCall := jsSkipBalanced(source, openPos, '(', ')')
	if closeCall <= 0 {
		return 0, false
	}
	inner := jsSkipMapSpace(source, openPos+1)
	if inner >= closeCall-1 {
		return 0, false
	}
	switch ctor {
	case "Map":
		if source[inner] != '[' {
			return 0, false
		}
		arrayClose, ok := jsMapPairArrayHasLocaleKeys(source, inner)
		if !ok {
			return 0, false
		}
		rest := jsSkipMapSpace(source, jsSkipMapTSAssertion(source, arrayClose))
		if rest != closeCall-1 && !(rest < closeCall-1 && source[rest] == ',') {
			return 0, false
		}
	case "Set":
		if source[inner] != '[' {
			return 0, false
		}
		arrayClose, ok := jsArrayLiteralHasLocaleCodes(source, inner)
		if !ok {
			return 0, false
		}
		rest := jsSkipMapSpace(source, jsSkipMapTSAssertion(source, arrayClose))
		if rest != closeCall-1 && !(rest < closeCall-1 && source[rest] == ',') {
			return 0, false
		}
	}
	return closeCall, true
}

func jsObjectLiteralHasLocaleKeys(source string, pos int) (int, bool) {
	entries, closePos, ok := parseJSObjectMap(source, pos)
	if !ok {
		return 0, false
	}
	localeCount := 0
	for _, entry := range entries {
		if !entry.hasKey {
			return 0, false
		}
		if jsIsLocaleCodeValue(entry.key) {
			localeCount++
			continue
		}
		switch strings.ToLower(entry.key) {
		case "default", "fallback":
			continue
		}
		return 0, false
	}
	if localeCount < 1 {
		return 0, false
	}
	return closePos, true
}

func jsFindVariableBindingRHS(source, varName string) int {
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
			if jsLooksLikeRegexStart(source, i) {
				if next := jsSkipRegexLiteral(source, i); next > i {
					i = next
					continue
				}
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
		if isJSIdentifierStart(c) {
			start := i
			i++
			for i < n && isJSIdentifierByte(source[i]) {
				i++
			}
			word := source[start:i]
			if word == varName {
				prevDot := start > 0 && (source[start-1] == '.' || (start > 1 && source[start-1] == '?' && source[start-2] == '.'))
				if !prevDot {
					if eq := jsFindBranchAssignmentEquals(source, i, n); eq >= 0 {
						return jsSkipMapSpace(source, eq+1)
					}
				}
			}
			continue
		}
		i++
	}
	return -1
}

func jsSkipLeadingRSHParens(source string, p int) int {
	if p < 0 || p >= len(source) {
		return p
	}
	for p < len(source) && source[p] == '(' {
		closePos := jsSkipBalanced(source, p, '(', ')')
		if closePos <= p {
			break
		}
		p = jsSkipMapSpace(source, p+1)
	}
	return p
}

func jsVariableHasLocaleContainer(source, varName string) bool {
	if source == "" || varName == "" {
		return false
	}
	p := jsFindVariableBindingRHS(source, varName)
	if p < 0 || p >= len(source) {
		return false
	}
	p = jsSkipLeadingRSHParens(source, p)
	if p >= len(source) {
		return false
	}
	switch {
	case source[p] == '[':
		_, ok := jsArrayLiteralHasLocaleCodes(source, p)
		return ok
	case source[p] == '{':
		_, ok := jsObjectLiteralHasLocaleKeys(source, p)
		return ok
	case jsKeywordAt(source, p, "new"):
		_, ok := jsNewMapSetHasLocaleLiterals(source, p)
		return ok
	}
	return false
}

func jsVariableHasLocaleObject(source, varName string) bool {
	return jsVariableHasLocaleObjectVisited(source, varName, map[string]bool{})
}

func jsVariableHasLocaleObjectVisited(source, varName string, visited map[string]bool) bool {
	if source == "" || varName == "" || visited[varName] {
		return false
	}
	visited[varName] = true
	p := jsSkipLeadingRSHParens(source, jsFindVariableBindingRHS(source, varName))
	if p < 0 || p >= len(source) {
		return false
	}
	if source[p] == '{' {
		_, ok := jsObjectLiteralHasLocaleKeys(source, p)
		return ok
	}
	if isJSIdentifierStart(source[p]) {
		chainEnd := jsReadIdentifierChain(source, p)
		norm := strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "", "?.", ".").Replace(strings.TrimSpace(source[p:chainEnd]))
		if norm == "Object.freeze" {
			openPos, ok := jsCallOpenParen(source, chainEnd)
			if !ok {
				return false
			}
			closeCall := jsSkipBalanced(source, openPos, '(', ')')
			if closeCall <= 0 {
				return false
			}
			inner := jsTrimExprComments(source[openPos+1 : closeCall-1])
			if inner == "" {
				return false
			}
			if isSimpleJSIdentifier(inner) {
				return jsVariableHasLocaleObjectVisited(source, inner, visited)
			}
			if inner[0] == '{' {
				_, ok := jsObjectLiteralHasLocaleKeys(inner, 0)
				return ok
			}
			return false
		}
		if isSimpleJSIdentifier(norm) {
			return jsVariableHasLocaleObjectVisited(source, norm, visited)
		}
	}
	return false
}

func jsVariableHasLocaleArray(source, varName string) bool {
	if source == "" || varName == "" {
		return false
	}
	p := jsSkipLeadingRSHParens(source, jsFindVariableBindingRHS(source, varName))
	if p < 0 || p >= len(source) || source[p] != '[' {
		return false
	}
	_, ok := jsArrayLiteralHasLocaleCodes(source, p)
	return ok
}

func jsStripReceiverWrappersText(s string) string {
	for {
		s = jsTrimExprComments(s)
		s = jsStripBalancedOuterParens(s)
		changed := false
		if strings.HasSuffix(s, "!") {
			s = jsTrimExprComments(strings.TrimSuffix(s, "!"))
			changed = true
		}
		if idx := jsTopLevelTSAssertionIndex(s); idx >= 0 {
			s = jsTrimExprComments(s[:idx])
			changed = true
		}
		if !changed {
			return s
		}
	}
}

func jsExpressionTextHasLocaleContainer(text, context string) bool {
	s := jsStripReceiverWrappersText(strings.TrimSpace(text))
	if s == "" {
		return false
	}
	if isSimpleJSIdentifier(s) {
		if context == "" {
			context = text
		}
		return jsVariableHasLocaleContainer(context, s)
	}
	p := jsSkipMapSpace(s, 0)
	if p >= len(s) {
		return false
	}
	switch {
	case s[p] == '[':
		_, ok := jsArrayLiteralHasLocaleCodes(s, p)
		return ok
	case s[p] == '{':
		_, ok := jsObjectLiteralHasLocaleKeys(s, p)
		return ok
	case jsKeywordAt(s, p, "new"):
		_, ok := jsNewMapSetHasLocaleLiterals(s, p)
		return ok
	}
	return false
}

func jsExpressionTextHasLocaleObject(text, context string) bool {
	s := jsStripReceiverWrappersText(strings.TrimSpace(text))
	if s == "" {
		return false
	}
	if isSimpleJSIdentifier(s) {
		if context == "" {
			context = text
		}
		return jsVariableHasLocaleObject(context, s)
	}
	if s[0] == '{' {
		_, ok := jsObjectLiteralHasLocaleKeys(s, 0)
		return ok
	}
	return false
}

func jsExpressionTextHasLocaleArray(text, context string) bool {
	s := jsStripReceiverWrappersText(strings.TrimSpace(text))
	if s == "" {
		return false
	}
	if isSimpleJSIdentifier(s) {
		if context == "" {
			context = text
		}
		return jsVariableHasLocaleArray(context, s)
	}
	if s[0] == '[' {
		_, ok := jsArrayLiteralHasLocaleCodes(s, 0)
		return ok
	}
	return false
}

func isSimpleJSIdentifier(s string) bool {
	if s == "" || !isJSIdentifierStart(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !isJSIdentifierByte(s[i]) {
			return false
		}
	}
	return true
}

func jsReceiverNameHasLocaleContainer(source, receiver, context string) bool {
	r := strings.TrimSpace(receiver)
	if !isSimpleJSIdentifier(r) {
		return false
	}
	if context == "" {
		context = source
	}
	return jsVariableHasLocaleContainer(context, r)
}

func jsReceiverNameHasLocaleArray(source, receiver, context string) bool {
	r := strings.TrimSpace(receiver)
	if !isSimpleJSIdentifier(r) {
		return false
	}
	if context == "" {
		context = source
	}
	return jsVariableHasLocaleArray(context, r)
}

func jsHasChainReceiver(chain string) (string, bool) {
	trimmed := strings.TrimSpace(chain)
	for _, suffix := range []string{"?.has", ".has"} {
		if strings.HasSuffix(trimmed, suffix) {
			recv := strings.TrimSpace(strings.TrimSuffix(trimmed, suffix))
			return recv, recv != ""
		}
	}
	return "", false
}

func jsIncludesChainReceiver(chain string) (string, bool) {
	trimmed := strings.TrimSpace(chain)
	for _, suffix := range []string{"?.includes", ".includes"} {
		if strings.HasSuffix(trimmed, suffix) {
			recv := strings.TrimSpace(strings.TrimSuffix(trimmed, suffix))
			return recv, recv != ""
		}
	}
	return "", false
}

func jsParseLocaleObjectReceiverEnd(source string, pos int) (int, bool) {
	n := len(source)
	i := jsSkipMapSpace(source, pos)
	if i >= n {
		return 0, false
	}
	var end int
	if source[i] == '{' {
		closePos := jsSkipBalanced(source, i, '{', '}')
		if closePos <= 0 {
			return 0, false
		}
		end = closePos
	} else if source[i] == '(' {
		closePos := jsSkipBalanced(source, i, '(', ')')
		if closePos <= 0 {
			return 0, false
		}
		end = closePos
	} else if isJSIdentifierStart(source[i]) {
		end = jsReadIdentifierChain(source, i)
		if end <= i {
			return 0, false
		}
	} else {
		return 0, false
	}
	return jsSkipTSTrailingSuffix(source, end), true
}

func jsSkipTSTrailingSuffix(source string, pos int) int {
	n := len(source)
	i := pos
	for {
		j := jsSkipMapSpace(source, i)
		if j < n && source[j] == '!' {
			i = jsSkipMapSpace(source, j+1)
			continue
		}
		matched := false
		for _, kw := range []string{"as", "satisfies"} {
			if !jsKeywordAt(source, j, kw) {
				continue
			}
			k := jsSkipMapSpace(source, j+len(kw))
			paren, bracket, brace, angle := 0, 0, 0, 0
			for k < n {
				c := source[k]
				if c == '\'' || c == '"' || c == '`' {
					if c == '`' {
						if _, _, next, _, ok := jsParseTemplateLiteral(source, k); ok && next > k {
							k = next
							continue
						}
					}
					if _, _, _, next, _ := jsStringLiteralAt(source, k); next > k {
						k = next
						continue
					}
				}
				if paren == 0 && bracket == 0 && brace == 0 && angle == 0 {
					if c == '?' && !(k+1 < n && (source[k+1] == '.' || source[k+1] == '?')) {
						break
					}
					if c == ')' || c == ',' || c == ';' || c == '\n' || c == '\r' {
						break
					}
					if c == '&' && k+1 < n && source[k+1] == '&' {
						break
					}
					if c == '|' && k+1 < n && source[k+1] == '|' {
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
				case '<':
					angle++
				case '>':
					if angle > 0 {
						angle--
					}
				}
				k++
			}
			i = k
			matched = true
			break
		}
		if !matched {
			return i
		}
	}
}

func parseInExpressionAt(source string, pos int, context string) (int, bool) {
	endSubject, ok := jsParseSubjectOrDerivedExpression(source, pos, context)
	if !ok || endSubject <= pos {
		return 0, false
	}
	subjectText := strings.TrimSpace(source[pos:endSubject])
	if !jsSubjectTextHasLanguageStrict(subjectText) && !jsTextIsLanguageDerivedExpression(subjectText, context, map[string]bool{}) {
		return 0, false
	}
	j := jsSkipMapSpace(source, endSubject)
	if !jsKeywordAt(source, j, "in") {
		return 0, false
	}
	r := jsSkipMapSpace(source, j+len("in"))
	recvEnd, ok := jsParseLocaleObjectReceiverEnd(source, r)
	if !ok {
		return 0, false
	}
	recvText := strings.TrimSpace(source[r:recvEnd])
	if !jsExpressionTextHasLocaleObject(recvText, context) {
		return 0, false
	}
	return recvEnd, true
}

func parseInLanguageConditionAt(source string, pos int, context string) (jsLanguageCondition, bool) {
	i := jsSkipMapSpace(source, pos)
	if i >= len(source) {
		return jsLanguageCondition{}, false
	}
	if source[i] == '(' {
		closePos := jsSkipBalanced(source, i, '(', ')')
		if closePos <= 0 {
			return jsLanguageCondition{}, false
		}
		inner := source[i+1 : closePos-1]
		end, ok := parseInExpressionAt(inner, 0, context)
		if !ok || jsSkipMapSpace(inner, end) < len(inner) {
			return jsLanguageCondition{}, false
		}
		return jsParseRegexTail(source, closePos)
	}
	end, ok := parseInExpressionAt(source, i, context)
	if !ok {
		return jsLanguageCondition{}, false
	}
	return jsParseRegexTail(source, end)
}

func jsReadNormalizedChain(source string, pos int) (int, string) {
	i := jsSkipMapSpace(source, pos)
	if i >= len(source) || !isJSIdentifierStart(source[i]) {
		return pos, ""
	}
	var b strings.Builder
	start := i
	i++
	for i < len(source) && isJSIdentifierByte(source[i]) {
		i++
	}
	b.WriteString(source[start:i])
	end := i
	for {
		j := jsSkipMapSpace(source, i)
		if j+1 < len(source) && source[j] == '?' && source[j+1] == '.' {
			j++
		}
		if j >= len(source) || source[j] != '.' {
			break
		}
		k := jsSkipMapSpace(source, j+1)
		if k >= len(source) || !isJSIdentifierStart(source[k]) {
			break
		}
		sStart := k
		k++
		for k < len(source) && isJSIdentifierByte(source[k]) {
			k++
		}
		b.WriteByte('.')
		b.WriteString(source[sStart:k])
		end = k
		i = k
	}
	return end, b.String()
}

func jsSplitCallArgsTopLevel(content string) []string {
	var parts []string
	start := 0
	paren, bracket, brace, angle := 0, 0, 0, 0
	typeMode := false
	for i := 0; i < len(content); {
		c := content[i]
		if c == '/' && i+1 < len(content) {
			if content[i+1] == '/' {
				i += 2
				for i < len(content) && content[i] != '\n' && content[i] != '\r' {
					i++
				}
				continue
			}
			if content[i+1] == '*' {
				i += 2
				for i+1 < len(content) && !(content[i] == '*' && content[i+1] == '/') {
					i++
				}
				if i+1 < len(content) {
					i += 2
				}
				continue
			}
		}
		if c == '\'' || c == '"' || c == '`' {
			if c == '`' {
				if _, _, next, _, ok := jsParseTemplateLiteral(content, i); ok && next > i {
					i = next
					continue
				}
			}
			if _, _, _, next, _ := jsStringLiteralAt(content, i); next > i {
				i = next
				continue
			}
		}
		if isJSIdentifierStart(c) {
			startIdent := i
			i++
			for i < len(content) && isJSIdentifierByte(content[i]) {
				i++
			}
			word := content[startIdent:i]
			if word == "as" || word == "satisfies" {
				typeMode = true
			}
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
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			}
		case '<':
			if typeMode {
				angle++
			}
		case '>':
			if angle > 0 {
				angle--
			}
		case ',':
			if paren == 0 && bracket == 0 && brace == 0 && angle == 0 {
				parts = append(parts, content[start:i])
				start = i + 1
				typeMode = false
			}
		}
		i++
	}
	parts = append(parts, content[start:])
	return parts
}

func jsTrimExprComments(s string) string {
	start := jsSkipMapSpace(s, 0)
	end := jsSkipBackSpaceComments(s, len(s)-1)
	if start > end || start >= len(s) {
		return ""
	}
	return strings.TrimSpace(s[start : end+1])
}

func parseObjectHasOwnLanguageCondition(source string, pos int, context string) (jsLanguageCondition, bool) {
	if !isJSIdentifierStart(source[pos]) {
		return jsLanguageCondition{}, false
	}
	chainEnd, chain := jsReadNormalizedChain(source, pos)
	if chain != "Object.hasOwn" && chain != "Object.prototype.hasOwnProperty.call" {
		return jsLanguageCondition{}, false
	}
	openPos, ok := jsCallOpenParen(source, chainEnd)
	if !ok {
		return jsLanguageCondition{}, false
	}
	closeCall := jsSkipBalanced(source, openPos, '(', ')')
	if closeCall <= 0 {
		return jsLanguageCondition{}, false
	}
	content := source[openPos+1 : closeCall-1]
	parts := jsSplitCallArgsTopLevel(content)
	if len(parts) < 2 {
		return jsLanguageCondition{}, false
	}
	first := jsTrimExprComments(parts[0])
	second := jsTrimExprComments(parts[1])
	if first == "" || second == "" {
		return jsLanguageCondition{}, false
	}
	if !jsExpressionTextHasLocaleObject(first, context) {
		return jsLanguageCondition{}, false
	}
	validSubject := jsSubjectTextHasLanguageStrict(second) && jsTextIsLanguageSubject(second, nil)
	if !validSubject && !jsTextIsLanguageDerivedExpression(second, context, map[string]bool{}) {
		return jsLanguageCondition{}, false
	}
	return jsParseRegexTail(source, closeCall)
}

func parseHasCallAfterReceiver(source string, pos int) (jsLanguageCondition, bool) {
	n := len(source)
	i := jsSkipMapSpace(source, pos)
	if i < n && source[i] == '!' {
		i = jsSkipMapSpace(source, i+1)
	}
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
	if source[nameStart:i] != "has" {
		return jsLanguageCondition{}, false
	}
	return parseHasLanguageCondition(source, i)
}

func parseWrappedHasLanguageCondition(source string, openPos int, context string) (jsLanguageCondition, bool) {
	if !jsGroupingParenStart(source, openPos) {
		return jsLanguageCondition{}, false
	}
	closePos := jsSkipBalanced(source, openPos, '(', ')')
	if closePos <= 0 {
		return jsLanguageCondition{}, false
	}
	if !jsExpressionTextHasLocaleContainer(source[openPos+1:closePos-1], context) {
		return jsLanguageCondition{}, false
	}
	return parseHasCallAfterReceiver(source, closePos)
}

func jsDerivedGetterCalleeAllowed(expr string) bool {
	s := strings.TrimSpace(expr)
	open := strings.IndexByte(s, '(')
	if open <= 0 {
		return false
	}
	callee := strings.TrimSpace(s[:open])
	callee = strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "", "?.", ".").Replace(callee)
	idx := strings.LastIndexByte(callee, '.')
	if idx >= 0 {
		callee = callee[idx+1:]
	}
	switch callee {
	case "getItem", "get", "readStorage", "getSetting", "getPreference", "getStoredValue", "getLocalizedValue":
		return true
	}
	return false
}

func jsExpressionHasLanguageStringLiteral(expr string) bool {
	for i := 0; i < len(expr); {
		c := expr[i]
		if c == '\'' || c == '"' || c == '`' {
			value, _, _, next, interpolated := jsStringLiteralAt(expr, i)
			if next > i && !interpolated {
				lower := strings.ToLower(value)
				for _, tok := range strings.FieldsFunc(lower, func(r rune) bool {
					return !(r >= 'a' && r <= 'z')
				}) {
					switch tok {
					case "lang", "language", "languages", "locale", "locales":
						return true
					}
				}
			}
			if next > i {
				i = next
				continue
			}
		}
		i++
	}
	return false
}

func jsVariableBindingRHSExpr(context, varName string) string {
	if context == "" || varName == "" {
		return ""
	}
	p := jsFindVariableBindingRHS(context, varName)
	if p < 0 || p >= len(context) {
		return ""
	}
	end := jsSkipStatementEnd(context, p, len(context))
	rhs := strings.TrimSpace(context[p:end])
	rhs = strings.TrimRight(rhs, "; \t\r\n")
	return jsTrimExprComments(rhs)
}

func jsLeadingVarNormalizationCall(s string) (root, method string, ok bool) {
	if s == "" || !isJSIdentifierStart(s[0]) {
		return "", "", false
	}
	i := 1
	for i < len(s) && isJSIdentifierByte(s[i]) {
		i++
	}
	root = s[:i]
	rest := strings.TrimSpace(s[i:])
	if strings.HasPrefix(rest, "?.") {
		rest = rest[2:]
	} else if strings.HasPrefix(rest, ".") {
		rest = rest[1:]
	} else {
		return "", "", false
	}
	rest = strings.TrimSpace(rest)
	if rest == "" || !isJSIdentifierStart(rest[0]) {
		return "", "", false
	}
	j := 1
	for j < len(rest) && isJSIdentifierByte(rest[j]) {
		j++
	}
	method = rest[:j]
	return root, method, true
}

func jsTextIsLanguageDerivedExpression(text, context string, visited map[string]bool) bool {
	s := jsStripReceiverWrappersText(strings.TrimSpace(text))
	if s == "" {
		return false
	}
	segments := jsTopLevelLogicalSegments(s)
	if len(segments) > 1 {
		for _, seg := range segments {
			if jsTextIsLanguageDerivedExpression(seg, context, visited) {
				return true
			}
		}
	}
	if jsTextIsLanguageSubject(s, nil) && jsSubjectTextHasLanguageStrict(s) {
		return true
	}
	if q := jsTopLevelQuestionIndex(s); q > 0 {
		if colon := jsTopLevelTernaryColon(s, q+1); colon > q {
			if jsTextIsLanguageDerivedExpression(s[q+1:colon], context, visited) ||
				jsTextIsLanguageDerivedExpression(s[colon+1:], context, visited) {
				return true
			}
		}
	}
	if isSimpleJSIdentifier(s) {
		if visited[s] || context == "" {
			return false
		}
		visited[s] = true
		defer delete(visited, s)
		rhs := jsVariableBindingRHSExpr(context, s)
		if rhs != "" && rhs != s {
			return jsTextIsLanguageDerivedExpression(rhs, context, visited)
		}
		return false
	}
	if root, method, ok := jsLeadingVarNormalizationCall(s); ok && isNormalizationMethod(method) {
		if visited[root] || context == "" {
			return false
		}
		visited[root] = true
		defer delete(visited, root)
		rhs := jsVariableBindingRHSExpr(context, root)
		return rhs != "" && rhs != root && jsTextIsLanguageDerivedExpression(rhs, context, visited)
	}
	if strings.Contains(s, "(") && !strings.ContainsAny(s, "?:=&|+*-<>") && jsExpressionHasLanguageStringLiteral(s) && jsDerivedGetterCalleeAllowed(s) {
		// Recognize storage/getter style lookups such as
		// `localStorage.getItem('language')`.
		return true
	}
	return false
}

func jsParseSubjectOrDerivedExpression(source string, pos int, context string) (int, bool) {
	if end, ok := jsParseSubjectExpression(source, pos); ok {
		return end, true
	}
	if context == "" {
		return 0, false
	}
	n := len(source)
	i := jsSkipMapSpace(source, pos)
	if i >= n {
		return 0, false
	}
	if source[i] == '(' {
		closePos := jsSkipBalanced(source, i, '(', ')')
		if closePos <= 0 {
			return 0, false
		}
		if jsTextIsLanguageDerivedExpression(source[i+1:closePos-1], context, map[string]bool{}) {
			end, _ := jsConsumeNormalizationSuffix(source, closePos)
			return end, true
		}
		return 0, false
	}
	if !isJSIdentifierStart(source[i]) {
		return 0, false
	}
	chainEnd := jsReadIdentifierChain(source, i)
	chain := strings.TrimSpace(source[i:chainEnd])
	if chain == "String" || chain == "Number" || chain == "Boolean" {
		j := jsSkipMapSpace(source, chainEnd)
		if j < n && source[j] == '(' {
			closePos := jsSkipBalanced(source, j, '(', ')')
			if closePos > 0 && jsTextIsLanguageDerivedExpression(source[j+1:closePos-1], context, map[string]bool{}) {
				end, _ := jsConsumeNormalizationSuffix(source, closePos)
				return end, true
			}
		}
		return 0, false
	}
	if jsTextIsLanguageDerivedExpression(chain, context, map[string]bool{}) {
		end := jsSkipTSTrailingSuffix(source, chainEnd)
		return end, true
	}
	if jsTextIsLanguageDerivedExpression(source[i:chainEnd], context, map[string]bool{}) {
		end := jsSkipTSTrailingSuffix(source, chainEnd)
		return end, true
	}
	return 0, false
}

func jsChainSubjectDerivedLanguage(chain, context string) bool {
	if context == "" {
		return false
	}
	norm := strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "", "?.", ".").Replace(strings.TrimSpace(chain))
	if idx := strings.IndexByte(norm, '.'); idx >= 0 {
		norm = norm[:idx]
	}
	if !isSimpleJSIdentifier(norm) {
		return false
	}
	return jsTextIsLanguageDerivedExpression(norm, context, map[string]bool{})
}

func jsArrayChainMethod(chain string) (receiver, method string, ok bool) {
	trimmed := strings.TrimSpace(chain)
	for _, m := range []string{"includes", "indexOf", "lastIndexOf", "some", "find", "every", "findIndex"} {
		for _, sep := range []string{"?.", "."} {
			suffix := sep + m
			if strings.HasSuffix(trimmed, suffix) {
				recv := strings.TrimSpace(strings.TrimSuffix(trimmed, suffix))
				if recv != "" {
					return recv, m, true
				}
			}
		}
	}
	return "", "", false
}

func jsHasOwnPropertyChainReceiver(chain string) (string, bool) {
	trimmed := strings.TrimSpace(chain)
	for _, suffix := range []string{"?.hasOwnProperty", ".hasOwnProperty"} {
		if strings.HasSuffix(trimmed, suffix) {
			recv := strings.TrimSpace(strings.TrimSuffix(trimmed, suffix))
			return recv, recv != ""
		}
	}
	return "", false
}

func jsReceiverNameHasLocaleObject(source, receiver, context string) bool {
	r := strings.TrimSpace(receiver)
	if !isSimpleJSIdentifier(r) {
		return false
	}
	if context == "" {
		context = source
	}
	return jsVariableHasLocaleObject(context, r)
}

func parseStrictSubjectArg(source string, openPos int) (int, bool) {
	end, ok := jsParseSubjectExpression(source, openPos+1)
	if !ok || end <= openPos+1 {
		return 0, false
	}
	argText := strings.TrimSpace(source[openPos+1 : end])
	if !jsSubjectTextHasLanguageStrict(argText) {
		return 0, false
	}
	return end, true
}

func parseDerivedSubjectArg(source string, openPos int, context string) bool {
	end, ok := jsParseSubjectOrDerivedExpression(source, openPos+1, context)
	if !ok || end <= openPos+1 {
		return false
	}
	argText := strings.TrimSpace(source[openPos+1 : end])
	return jsTextIsLanguageDerivedExpression(argText, context, map[string]bool{})
}

func jsParseArrayMethodSuffix(source string, pos int) (method string, callPos int, ok bool) {
	i := jsSkipMapSpace(source, pos)
	for i < len(source) && source[i] == '!' {
		i = jsSkipMapSpace(source, i+1)
	}
	if i+1 < len(source) && source[i] == '?' && source[i+1] == '.' {
		i++
	}
	if i >= len(source) || source[i] != '.' {
		return "", 0, false
	}
	i++
	nameStart := i
	for i < len(source) && isJSIdentifierByte(source[i]) {
		i++
	}
	name := source[nameStart:i]
	switch name {
	case "includes", "indexOf", "lastIndexOf", "some", "find", "every", "findIndex":
		return name, i, true
	}
	return "", 0, false
}

func parseWrappedLocaleArrayMethodCondition(source string, openPos int, context string) (jsLanguageCondition, bool) {
	if !jsGroupingParenStart(source, openPos) {
		return jsLanguageCondition{}, false
	}
	closePos := jsSkipBalanced(source, openPos, '(', ')')
	if closePos <= 0 {
		return jsLanguageCondition{}, false
	}
	if !jsExpressionTextHasLocaleArray(source[openPos+1:closePos-1], context) {
		return jsLanguageCondition{}, false
	}
	method, callPos, ok := jsParseArrayMethodSuffix(source, closePos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	return parseReceiverArrayMethodCondition(source, callPos, method, context)
}

func jsParseHasOwnPropertyMethodSuffix(source string, pos int) (callPos int, ok bool) {
	i := jsSkipMapSpace(source, pos)
	for i < len(source) && source[i] == '!' {
		i = jsSkipMapSpace(source, i+1)
	}
	if i+1 < len(source) && source[i] == '?' && source[i+1] == '.' {
		i++
	}
	if i >= len(source) || source[i] != '.' {
		return 0, false
	}
	i++
	nameStart := i
	for i < len(source) && isJSIdentifierByte(source[i]) {
		i++
	}
	if source[nameStart:i] != "hasOwnProperty" {
		return 0, false
	}
	return i, true
}

func parseWrappedHasOwnPropertyCondition(source string, openPos int, context string) (jsLanguageCondition, bool) {
	if !jsGroupingParenStart(source, openPos) {
		return jsLanguageCondition{}, false
	}
	closePos := jsSkipBalanced(source, openPos, '(', ')')
	if closePos <= 0 {
		return jsLanguageCondition{}, false
	}
	if !jsExpressionTextHasLocaleObject(source[openPos+1:closePos-1], context) {
		return jsLanguageCondition{}, false
	}
	callPos, ok := jsParseHasOwnPropertyMethodSuffix(source, closePos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	return parseSubjectCheckMethodConditionContext(source, callPos, context)
}

func jsTopLevelTernaryColon(expr string, start int) int {
	paren, bracket, brace, ternary := 0, 0, 0, 0
	for i := start; i < len(expr); i++ {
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
					ternary++
				}
			}
		case ':':
			if paren == 0 && bracket == 0 && brace == 0 {
				if ternary == 0 {
					return i
				}
				ternary--
			}
		}
	}
	return -1
}

func parseReceiverArrayMethodCondition(source string, pos int, method string, context string) (jsLanguageCondition, bool) {
	openPos, ok := jsCallOpenParen(source, pos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	closeCall := jsSkipBalanced(source, openPos, '(', ')')
	if closeCall <= 0 {
		return jsLanguageCondition{}, false
	}
	switch method {
	case "includes":
		if _, ok := parseStrictSubjectArg(source, openPos); !ok {
			if context == "" || !parseDerivedSubjectArg(source, openPos, context) {
				return jsLanguageCondition{}, false
			}
		}
		return jsParseRegexTail(source, closeCall)
	case "indexOf", "lastIndexOf":
		if _, ok := parseStrictSubjectArg(source, openPos); !ok {
			if context == "" || !parseDerivedSubjectArg(source, openPos, context) {
				return jsLanguageCondition{}, false
			}
		}
		after, ok := jsParseIndexOfComparison(source, closeCall)
		if !ok {
			return jsLanguageCondition{}, false
		}
		return jsParseLogicalTail(source, after)
	case "some", "find", "every":
		param, body, _, ok := jsParseArrayCallback(source, openPos)
		if !ok || !jsCallbackBodyHasLanguageCheck(body, param) {
			return jsLanguageCondition{}, false
		}
		return jsParseLogicalTail(source, closeCall)
	case "findIndex":
		param, body, _, ok := jsParseArrayCallback(source, openPos)
		if !ok || !jsCallbackBodyHasLanguageCheck(body, param) {
			return jsLanguageCondition{}, false
		}
		after, ok := jsParseIndexOfComparison(source, closeCall)
		if !ok {
			return jsLanguageCondition{}, false
		}
		return jsParseLogicalTail(source, after)
	}
	return jsLanguageCondition{}, false
}

func parseSubjectCheckMethodCondition(source string, pos int) (jsLanguageCondition, bool) {
	return parseSubjectCheckMethodConditionContext(source, pos, "")
}

func parseSubjectCheckMethodConditionContext(source string, pos int, context string) (jsLanguageCondition, bool) {
	openPos, ok := jsCallOpenParen(source, pos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	closeCall := jsSkipBalanced(source, openPos, '(', ')')
	if closeCall <= 0 {
		return jsLanguageCondition{}, false
	}
	end, ok := jsParseSubjectOrDerivedExpression(source, openPos+1, context)
	if !ok {
		return jsLanguageCondition{}, false
	}
	argText := strings.TrimSpace(source[openPos+1 : end])
	if !jsSubjectTextHasLanguageStrict(argText) && !(context != "" && jsTextIsLanguageDerivedExpression(argText, context, map[string]bool{})) {
		return jsLanguageCondition{}, false
	}
	return jsParseRegexTail(source, closeCall)
}

func parseHasLanguageCondition(source string, pos int) (jsLanguageCondition, bool) {
	return parseSubjectCheckMethodCondition(source, pos)
}

func jsChainHasMethod(chain, method string) bool {
	if !strings.Contains(chain, ".") {
		return false
	}
	return jsLastChainSegment(chain) == method
}

// parseNewMapSetHasLanguageCondition handles
// `new Map([...]).has(subject)` and `new Set([...]).has(subject)` only when
// the constructor contains locale keys/values.
func parseNewMapSetHasLanguageCondition(source string, pos int) (jsLanguageCondition, bool) {
	nextPos, ok := jsNewMapSetHasLocaleLiterals(source, pos)
	if !ok {
		return jsLanguageCondition{}, false
	}
	return parseHasCallAfterReceiver(source, nextPos)
}
