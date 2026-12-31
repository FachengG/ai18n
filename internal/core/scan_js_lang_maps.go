package core

import "strings"

type jsMapEntry struct {
	key          string
	hasKey       bool
	computedLang bool
	lit          jsLiteralSpan
	hasLit       bool
	nestedOpen   int
	nestedArray  int
}

type jsMapEmitFunc func(lit jsLiteralSpan, start, end int, localeMap bool)

func jsSkipMapSpace(source string, i int) int {
	for {
		i = jsSkipJSSpace(source, i)
		if i+1 >= len(source) || source[i] != '/' {
			return i
		}
		if source[i+1] == '/' {
			i += 2
			for i < len(source) && source[i] != '\n' && source[i] != '\r' {
				i++
			}
			continue
		}
		if source[i+1] == '*' {
			i += 2
			for i+1 < len(source) && !(source[i] == '*' && source[i+1] == '/') {
				i++
			}
			if i+1 < len(source) {
				i += 2
			}
			continue
		}
		return i
	}
}

// jsSkipMapValueToDelimiter skips a non-literal property value to the next
// top-level ',' or '}' while ignoring nested delimiters, strings, templates,
// regexes and comments.
func jsSkipMapValueToDelimiter(source string, pos int) int {
	n := len(source)
	paren, bracket, brace := 0, 0, 0
	for i := pos; i < n; {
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
		case ',':
			if paren == 0 && bracket == 0 && brace == 0 {
				return i
			}
		}
		i++
	}
	return n
}

func jsSkipMapTSAssertion(source string, pos int) int {
	n := len(source)
	i := jsSkipMapSpace(source, pos)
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
			if paren == 0 && bracket == 0 && brace == 0 && angle == 0 && (c == ',' || c == '}' || c == ']' || c == ')' || c == ';' || c == '\n' || c == '\r') {
				return j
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
			j++
		}
		return j
	}
	return i
}

// parseLocalePairArray parses `[['zh', 'value'], ['en', 'value']]` into value
// literals (direct strings/templates or nested object literal copy values).
func parseLocalePairArray(source string, arrayPos int) ([]jsLiteralSpan, int, bool) {
	n := len(source)
	if arrayPos < 0 || arrayPos >= n || source[arrayPos] != '[' {
		return nil, 0, false
	}
	arrayClose := jsSkipBalanced(source, arrayPos, '[', ']')
	if arrayClose <= 0 {
		return nil, 0, false
	}
	var values []jsLiteralSpan
	localeCount := 0
	for i := arrayPos + 1; i < arrayClose-1; {
		i = jsSkipMapSpace(source, i)
		if i < arrayClose-1 && source[i] == ',' {
			i++
			continue
		}
		if i >= arrayClose-1 {
			break
		}
		if strings.HasPrefix(source[i:], "...") {
			i = jsSkipMapValueToDelimiter(source, i+3)
			continue
		}
		if source[i] != '[' {
			return nil, 0, false
		}
		innerClose := jsSkipBalanced(source, i, '[', ']')
		if innerClose <= 0 || innerClose > arrayClose {
			return nil, 0, false
		}
		k := jsSkipMapSpace(source, i+1)
		keyLit, keyNext, ok := jsParseDirectLiteral(source, k)
		if !ok || keyLit.interpolated {
			return nil, 0, false
		}
		isLocaleKey := jsIsLocaleCodeValue(keyLit.value)
		isFallbackKey := false
		if !isLocaleKey {
			switch strings.ToLower(keyLit.value) {
			case "default", "fallback":
				isFallbackKey = true
			}
		}
		if !isLocaleKey && !isFallbackKey {
			return nil, 0, false
		}
		k = jsSkipMapSpace(source, keyNext)
		if k >= innerClose-1 || source[k] != ',' {
			return nil, 0, false
		}
		v := jsSkipMapSpace(source, k+1)
		var valLits []jsLiteralSpan
		var afterVal int
		if v < innerClose-1 && source[v] == '{' {
			lits, closePos, ok := jsCollectMapLiteralValueLits(source, v)
			if !ok || closePos <= v || closePos > innerClose {
				return nil, 0, false
			}
			valLits = lits
			afterVal = jsSkipMapSpace(source, jsSkipMapTSAssertion(source, closePos))
		} else {
			valLit, valNext, ok := jsParseDirectLiteral(source, v)
			if !ok {
				return nil, 0, false
			}
			valLits = []jsLiteralSpan{valLit}
			afterVal = jsSkipMapSpace(source, jsSkipMapTSAssertion(source, valNext))
		}
		if afterVal < innerClose-1 && source[afterVal] == ',' {
			afterVal = jsSkipMapSpace(source, afterVal+1)
		}
		if afterVal != innerClose-1 && !(afterVal < innerClose-1 && source[afterVal] == '+') {
			return nil, 0, false
		}
		if isLocaleKey {
			localeCount++
		}
		values = append(values, valLits...)
		i = innerClose
	}
	if localeCount < 2 {
		return nil, 0, false
	}
	return values, arrayClose, true
}

// parseObjectFromEntriesLanguageMap parses
// `Object.fromEntries([['zh', '...'], ['en', '...']])` and
// `Object.fromEntries(new Map([['zh', '...'], ['en', '...']]))`.
func parseObjectFromEntriesLanguageMap(source string, pos int) ([]jsLiteralSpan, int, bool) {
	chainEnd := jsReadIdentifierChain(source, pos)
	chain := strings.TrimSpace(source[pos:chainEnd])
	chain = strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "", "?.", ".").Replace(chain)
	if chainEnd <= pos || chain != "Object.fromEntries" {
		return nil, 0, false
	}
	callEnd := chainEnd
	if callEnd < len(source) && source[callEnd] == '<' {
		callEnd = jsSkipTSGenericArgs(source, callEnd)
	}
	openPos, ok := jsCallOpenParen(source, callEnd)
	if !ok {
		return nil, 0, false
	}
	closeCall := jsSkipBalanced(source, openPos, '(', ')')
	if closeCall <= 0 {
		return nil, 0, false
	}
	i := jsSkipMapSpace(source, openPos+1)
	if i < closeCall-1 && source[i] == '[' {
		values, arrayClose, ok := parseLocalePairArray(source, i)
		if !ok {
			return nil, 0, false
		}
		rest := jsSkipMapSpace(source, jsSkipMapTSAssertion(source, arrayClose))
		if rest != closeCall-1 && !(rest < closeCall-1 && source[rest] == ',') {
			return nil, 0, false
		}
		return values, closeCall, true
	}
	if i < closeCall-1 && jsKeywordAt(source, i, "new") {
		j := jsSkipMapSpace(source, i+len("new"))
		chainEnd2 := jsReadIdentifierChain(source, j)
		if strings.TrimSpace(source[j:chainEnd2]) != "Map" {
			return nil, 0, false
		}
		mapCallEnd := chainEnd2
		if mapCallEnd < len(source) && source[mapCallEnd] == '<' {
			mapCallEnd = jsSkipTSGenericArgs(source, mapCallEnd)
		}
		mapOpen, ok := jsCallOpenParen(source, mapCallEnd)
		if !ok {
			return nil, 0, false
		}
		mapClose := jsSkipBalanced(source, mapOpen, '(', ')')
		if mapClose <= 0 || mapClose > closeCall {
			return nil, 0, false
		}
		inner := jsSkipMapSpace(source, mapOpen+1)
		if inner >= mapClose-1 || source[inner] != '[' {
			return nil, 0, false
		}
		values, arrayClose, ok := parseLocalePairArray(source, inner)
		if !ok {
			return nil, 0, false
		}
		arrayRest := jsSkipMapSpace(source, jsSkipMapTSAssertion(source, arrayClose))
		if arrayRest != mapClose-1 && !(arrayRest < mapClose-1 && source[arrayRest] == ',') {
			return nil, 0, false
		}
		rest := jsSkipMapSpace(source, jsSkipMapTSAssertion(source, mapClose))
		if rest != closeCall-1 && !(rest < closeCall-1 && source[rest] == ',') {
			return nil, 0, false
		}
		return values, closeCall, true
	}
	return nil, 0, false
}

func jsParseMapGetLanguageAt(source string, pos int) bool {
	i := jsSkipMapSpace(source, pos)
	if i < len(source) && source[i] == '!' {
		i = jsSkipMapSpace(source, i+1)
	}
	if i+1 < len(source) && source[i] == '?' && source[i+1] == '.' {
		i++
	}
	if i >= len(source) || source[i] != '.' {
		return false
	}
	i = jsSkipMapSpace(source, i+1)
	nameStart := i
	for i < len(source) && isJSIdentifierByte(source[i]) {
		i++
	}
	if source[nameStart:i] != "get" {
		return false
	}
	openPos, ok := jsCallOpenParen(source, i)
	if !ok {
		return false
	}
	closeCall := jsSkipBalanced(source, openPos, '(', ')')
	if closeCall <= 0 {
		return false
	}
	arg := source[openPos+1 : closeCall-1]
	start := jsSkipMapSpace(arg, 0)
	end := jsSkipBackSpaceComments(arg, len(arg)-1)
	if start > end || start >= len(arg) {
		return false
	}
	arg = strings.TrimSpace(arg[start : end+1])
	if !jsSubjectTextHasLanguageStrict(arg) {
		return false
	}
	return jsTextIsLanguageSubject(arg, nil)
}

func jsIdentifierHasLanguageTokenStrict(ident string) bool {
	for _, tok := range jsSplitIdentifierTokens(ident) {
		switch strings.ToLower(tok) {
		case "lang", "language", "languages", "locale", "locales":
			return true
		}
	}
	return false
}

func jsSubjectTextHasLanguageStrict(expr string) bool {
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
			for _, tok := range jsSplitIdentifierTokens(expr[start:i]) {
				switch strings.ToLower(tok) {
				case "lang", "language", "languages", "locale", "locales":
					return true
				}
			}
			continue
		}
		i++
	}
	return false
}

func jsSkipBackSpaceComments(source string, j int) int {
	for j >= 0 {
		c := source[j]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			j--
			continue
		}
		if j >= 1 && source[j-1] == '*' && source[j] == '/' {
			idx := strings.LastIndex(source[:j-1], "/*")
			if idx >= 0 {
				j = idx - 1
				continue
			}
		}
		lineStart := strings.LastIndex(source[:j+1], "\n") + 1
		lineEnd := len(source)
		if idx := strings.IndexByte(source[j+1:], '\n'); idx >= 0 {
			lineEnd = j + 1 + idx
		}
		if lineStart < len(source) {
			if ci := strings.Index(source[lineStart:lineEnd], "//"); ci >= 0 {
				commentPos := lineStart + ci
				if j >= commentPos {
					if strings.TrimSpace(source[lineStart:commentPos]) != "" {
						j = commentPos - 1
					} else {
						j = lineStart - 1
					}
					continue
				}
			}
		}
		return j
	}
	return j
}

func jsScanIdentChainBackward(source string, pos int) (string, bool) {
	j := jsSkipBackSpaceComments(source, pos)
	if j < 0 || !isJSIdentifierByte(source[j]) {
		return "", false
	}
	end := j + 1
	for j >= 0 && isJSIdentifierByte(source[j]) {
		j--
	}
	start := j + 1
	for {
		k := jsSkipBackSpaceComments(source, j)
		if k < 0 || source[k] != '.' {
			break
		}
		k = jsSkipBackSpaceComments(source, k-1)
		if k < 0 || !isJSIdentifierByte(source[k]) {
			break
		}
		for k >= 0 && isJSIdentifierByte(source[k]) {
			k--
		}
		start = k + 1
		j = k
	}
	chain := source[start:end]
	chain = strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "", "?.", ".").Replace(chain)
	return chain, chain != ""
}

func jsParseMapGetLanguageAfterWrappedReceiver(source string, pos int) bool {
	i := jsSkipMapSpace(source, pos)
	for i < len(source) && source[i] == ')' {
		i = jsSkipMapSpace(source, i+1)
	}
	return jsParseMapGetLanguageAt(source, i)
}

func jsAssignmentVarNameBeforeAllowingParens(source string, pos int) string {
	j := jsSkipBackSpaceComments(source, pos-1)
	for j >= 0 && source[j] == '(' {
		j = jsSkipBackSpaceComments(source, j-1)
	}
	if j < 0 {
		return ""
	}
	return jsAssignmentVarNameBefore(source, j+1)
}

func jsParenthesizedReceiverMatches(source string, openPos, closePos int, varName string) bool {
	inner := strings.TrimSpace(source[openPos+1 : closePos-1])
	for {
		changed := false
		if strings.HasSuffix(inner, "!") {
			inner = strings.TrimSpace(strings.TrimSuffix(inner, "!"))
			changed = true
		}
		if idx := jsTopLevelTSAssertionIndex(inner); idx >= 0 {
			inner = strings.TrimSpace(inner[:idx])
			changed = true
		}
		if !changed {
			break
		}
	}
	return inner == varName
}

func jsAssignmentVarNameBefore(source string, pos int) string {
	j := jsSkipBackSpaceComments(source, pos-1)
	if j < 0 || source[j] != '=' {
		return ""
	}
	if j > 0 && (source[j-1] == '=' || source[j-1] == '!' || source[j-1] == '<' || source[j-1] == '>') {
		return ""
	}
	if j+1 < len(source) && (source[j+1] == '=' || source[j+1] == '>') {
		return ""
	}
	// Look for a top-level type-annotation colon between the variable and '='.
	k := jsSkipBackSpaceComments(source, j-1)
	angle, bracket, brace, paren := 0, 0, 0, 0
	colonPos := -1
	for k >= 0 {
		c := source[k]
		if c == '\'' || c == '"' || c == '`' {
			q := c
			k--
			for k >= 0 && source[k] != q {
				if source[k] == '\\' {
					k--
				}
				k--
			}
			k--
			continue
		}
		switch c {
		case '>':
			angle++
		case '<':
			if angle > 0 {
				angle--
			} else if bracket == 0 && brace == 0 && paren == 0 {
				k--
				goto afterColonScan
			}
		case ']':
			bracket++
		case '[':
			if bracket > 0 {
				bracket--
			}
		case '}':
			brace++
		case '{':
			if brace > 0 {
				brace--
			} else if angle == 0 && bracket == 0 && paren == 0 {
				k--
				goto afterColonScan
			}
		case ')':
			paren++
		case '(':
			if paren > 0 {
				paren--
			}
		case ':':
			if angle == 0 && bracket == 0 && brace == 0 && paren == 0 {
				colonPos = k
				goto afterColonScan
			}
		case ';', ',', '=', '\n', '\r':
			if angle == 0 && bracket == 0 && brace == 0 && paren == 0 {
				goto afterColonScan
			}
		}
		k--
	}
afterColonScan:
	scanFrom := j - 1
	if colonPos >= 0 {
		scanFrom = colonPos - 1
	}
	name, ok := jsScanIdentChainBackward(source, scanFrom)
	if ok {
		return name
	}
	return ""
}

func jsBodyDeclaresName(body, name string) bool {
	for i := 0; i < len(body); {
		c := body[i]
		if c == '/' && i+1 < len(body) {
			if body[i+1] == '/' {
				i += 2
				for i < len(body) && body[i] != '\n' && body[i] != '\r' {
					i++
				}
				continue
			}
			if body[i+1] == '*' {
				i += 2
				for i+1 < len(body) && !(body[i] == '*' && body[i+1] == '/') {
					i++
				}
				if i+1 < len(body) {
					i += 2
				}
				continue
			}
		}
		if c == '\'' || c == '"' || c == '`' {
			if c == '`' {
				if _, _, next, _, ok := jsParseTemplateLiteral(body, i); ok && next > i {
					i = next
					continue
				}
			}
			if _, _, _, next, _ := jsStringLiteralAt(body, i); next > i {
				i = next
				continue
			}
		}
		if isJSIdentifierStart(c) {
			start := i
			i++
			for i < len(body) && isJSIdentifierByte(body[i]) {
				i++
			}
			word := body[start:i]
			if word == "const" || word == "let" || word == "var" {
				j := jsSkipMapSpace(body, i)
				if j < len(body) && (body[j] == '[' || body[j] == '{') {
					if openCh := body[j]; openCh == '[' || openCh == '{' {
						closeCh := byte(']')
						if openCh == '{' {
							closeCh = '}'
						}
						if cp := jsSkipBalanced(body, j, openCh, closeCh); cp > 0 {
							if bound, ok := jsFirstPatternBinding(body[j+1 : cp-1]); ok && bound == name {
								return true
							}
							i = cp
							continue
						}
					}
				}
				if j < len(body) && isJSIdentifierStart(body[j]) {
					end := j + 1
					for end < len(body) && isJSIdentifierByte(body[end]) {
						end++
					}
					if body[j:end] == name {
						return true
					}
					i = end
				}
			}
			continue
		}
		i++
	}
	return false
}

func jsParamListContainsName(params, name string) bool {
	for i := 0; i < len(params); {
		start := i
		paren, bracket, brace := 0, 0, 0
		for i < len(params) {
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
					goto segDone
				}
			}
			i++
		}
	segDone:
		seg := strings.TrimSpace(params[start:i])
		if i < len(params) {
			i++
		}
		seg = strings.TrimPrefix(seg, "...")
		seg = strings.TrimSpace(seg)
		if strings.HasPrefix(seg, "[") || strings.HasPrefix(seg, "{") {
			if bound, ok := jsFirstPatternBinding(seg); ok && bound == name {
				return true
			}
			continue
		}
		if strings.HasPrefix(seg, name) {
			rest := seg[len(name):]
			if rest == "" || !isJSIdentifierByte(rest[0]) {
				return true
			}
		}
	}
	return false
}

func jsSourceHasMapGetLanguage(source string, varName string) bool {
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
		if c == '(' {
			if closeP := jsSkipBalanced(source, i, '(', ')'); closeP > 0 {
				if jsParenthesizedReceiverMatches(source, i, closeP, varName) &&
					jsParseMapGetLanguageAt(source, closeP) {
					return true
				}
				afterP := jsSkipMapSpace(source, closeP)
				if afterP+1 < n && source[afterP] == '=' && source[afterP+1] == '>' {
					bodyStart := jsSkipMapSpace(source, afterP+2)
					shadowed := jsParamListContainsName(source[i+1:closeP-1], varName)
					if bodyStart < n && source[bodyStart] == '{' {
						if bodyEnd := jsSkipBalanced(source, bodyStart, '{', '}'); bodyEnd > bodyStart {
							shadowed = shadowed || jsBodyDeclaresName(source[bodyStart+1:bodyEnd-1], varName)
							if shadowed {
								i = bodyEnd
								continue
							}
						}
					} else if shadowed {
						i = jsSkipStatementEnd(source, bodyStart, n)
						continue
					}
				}
			}
		}
		if isJSIdentifierStart(c) {
			start := i
			i++
			for i < n && isJSIdentifierByte(source[i]) {
				i++
			}
			if source[start:i] == varName {
				afterId := jsSkipMapSpace(source, i)
				if afterId+1 < n && source[afterId] == '=' && source[afterId+1] == '>' {
					bodyStart := jsSkipMapSpace(source, afterId+2)
					if bodyStart < n && source[bodyStart] == '{' {
						if bodyEnd := jsSkipBalanced(source, bodyStart, '{', '}'); bodyEnd > bodyStart {
							i = bodyEnd
							continue
						}
					}
					i = jsSkipStatementEnd(source, bodyStart, n)
					continue
				}
			}
			if source[start:i] == "function" {
				j := jsSkipMapSpace(source, i)
				if j < n && isJSIdentifierStart(source[j]) {
					j++
					for j < n && isJSIdentifierByte(source[j]) {
						j++
					}
					j = jsSkipMapSpace(source, j)
				}
				if j < n && source[j] == '(' {
					if paramsEnd := jsSkipBalanced(source, j, '(', ')'); paramsEnd > 0 {
						body := jsSkipMapSpace(source, paramsEnd)
						if body < n && source[body] == ':' {
							body = jsSkipMapSpace(source, jsSkipCallbackReturnType(source, body+1, true))
						}
						if body < n && source[body] == '{' {
							if bodyEnd := jsSkipBalanced(source, body, '{', '}'); bodyEnd > body {
								shadowed := jsParamListContainsName(source[j+1:paramsEnd-1], varName) ||
									jsBodyDeclaresName(source[body+1:bodyEnd-1], varName)
								if shadowed {
									i = bodyEnd
									continue
								}
							}
						}
					}
				}
			}
			prevDot := start > 0 && (source[start-1] == '.' || (start > 1 && source[start-1] == '?' && source[start-2] == '.'))
			chain := source[start:i]
			checkAt := i
			if !prevDot {
				if chain == varName && jsParseMapGetLanguageAt(source, checkAt) {
					return true
				}
				for {
					k := jsSkipMapSpace(source, checkAt)
					if k >= n || source[k] != '.' {
						break
					}
					k2 := jsSkipMapSpace(source, k+1)
					if k2 >= n || !isJSIdentifierStart(source[k2]) {
						break
					}
					segStart := k2
					k2++
					for k2 < n && isJSIdentifierByte(source[k2]) {
						k2++
					}
					chain += "." + source[segStart:k2]
					checkAt = k2
					if chain == varName && jsParseMapGetLanguageAt(source, checkAt) {
						return true
					}
					if strings.HasSuffix(chain, ".get") || strings.HasSuffix(chain, ".set") {
						break
					}
				}
			}
			continue
		}
		i++
	}
	return false
}

// parseNewMapLanguageMapLookup recognizes `new Map([['zh', '...'], ...])`
// when it is chained with `.get(language)` or assigned to a variable later
// accessed with `.get(language)`.
func parseNewMapLanguageMapLookup(source string, pos int) ([]jsLiteralSpan, int, bool) {
	if !jsKeywordAt(source, pos, "new") {
		return nil, 0, false
	}
	j := jsSkipMapSpace(source, pos+len("new"))
	chainEnd := jsReadIdentifierChain(source, j)
	if strings.TrimSpace(source[j:chainEnd]) != "Map" {
		return nil, 0, false
	}
	callEnd := chainEnd
	if callEnd < len(source) && source[callEnd] == '<' {
		callEnd = jsSkipTSGenericArgs(source, callEnd)
	}
	openPos, ok := jsCallOpenParen(source, callEnd)
	if !ok {
		return nil, 0, false
	}
	closeMap := jsSkipBalanced(source, openPos, '(', ')')
	if closeMap <= 0 {
		return nil, 0, false
	}
	inner := jsSkipMapSpace(source, openPos+1)
	if inner >= closeMap-1 || source[inner] != '[' {
		return nil, 0, false
	}
	values, arrayClose, ok := parseLocalePairArray(source, inner)
	if !ok {
		return nil, 0, false
	}
	arrayRest := jsSkipMapSpace(source, jsSkipMapTSAssertion(source, arrayClose))
	if arrayRest != closeMap-1 && !(arrayRest < closeMap-1 && source[arrayRest] == ',') {
		return nil, 0, false
	}
	if jsParseMapGetLanguageAfterWrappedReceiver(source, closeMap) {
		return values, closeMap, true
	}
	if varName := jsAssignmentVarNameBeforeAllowingParens(source, pos); varName != "" && jsSourceHasMapGetLanguage(source, varName) {
		return values, closeMap, true
	}
	return nil, 0, false
}

// parseJSObjectMap parses a flat object literal, retaining string-literal
// values and nested object-literal values while tolerating non-string
// properties (numbers, booleans, spreads, methods, computed keys), returning
// entries and the offset after the closing '}'.
func parseJSObjectMap(source string, openPos int) ([]jsMapEntry, int, bool) {
	n := len(source)
	if openPos < 0 || openPos >= n || source[openPos] != '{' {
		return nil, 0, false
	}
	i := openPos + 1
	var entries []jsMapEntry
	parsedAny := false
	for {
		i = jsSkipMapSpace(source, i)
		if i >= n {
			return nil, 0, false
		}
		if source[i] == '}' {
			i++
			break
		}
		if source[i] == ',' {
			i++
			continue
		}
		if strings.HasPrefix(source[i:], "...") {
			i = jsSkipMapValueToDelimiter(source, i+3)
			if i < n && source[i] == ',' {
				i++
				continue
			}
			if i < n && source[i] == '}' {
				i++
				break
			}
			return nil, 0, false
		}
		entry := jsMapEntry{nestedOpen: -1, nestedArray: -1}
		if source[i] == '\'' || source[i] == '"' {
			value, _, _, next, interpolated := jsStringLiteralAt(source, i)
			if next <= i || interpolated {
				i = jsSkipMapValueToDelimiter(source, i)
			} else {
				entry.key = value
				entry.hasKey = true
				i = next
			}
		} else if source[i] == '[' {
			closePos := jsSkipBalanced(source, i, '[', ']')
			if closePos <= 0 {
				return nil, 0, false
			}
			if jsTextIsLanguageSubject(source[i+1:closePos-1], nil) {
				entry.computedLang = true
			}
			i = closePos
		} else if isJSIdentifierStart(source[i]) {
			start := i
			i++
			for i < n && isJSIdentifierByte(source[i]) {
				i++
			}
			entry.key = source[start:i]
			entry.hasKey = true
		} else if source[i] >= '0' && source[i] <= '9' {
			start := i
			for i < n && ((source[i] >= '0' && source[i] <= '9') || source[i] == '.') {
				i++
			}
			entry.key = source[start:i]
			entry.hasKey = true
		} else {
			// Unexpected token (getter/method/computed/etc.); skip this
			// property rather than discarding the remaining map.
			i = jsSkipMapValueToDelimiter(source, i)
			if i < n && source[i] == ',' {
				i++
				continue
			}
			if i < n && source[i] == '}' {
				i++
				break
			}
			return nil, 0, false
		}
		i = jsSkipMapSpace(source, i)
		if i >= n {
			return nil, 0, false
		}
		if source[i] != ':' {
			// Shorthand or method property: no string value.
			i = jsSkipMapValueToDelimiter(source, i)
			parsedAny = true
			if i < n && source[i] == ',' {
				i++
				continue
			}
			if i < n && source[i] == '}' {
				i++
				break
			}
			return nil, 0, false
		}
		i = jsSkipMapSpace(source, i+1)
		if i >= n {
			return nil, 0, false
		}
		if source[i] == '\'' || source[i] == '"' {
			value, cs, ce, next, interpolated := jsStringLiteralAt(source, i)
			if next > i {
				after := jsSkipMapTSAssertion(source, next)
				after = jsSkipMapSpace(source, after)
				if after >= n || source[after] == ',' || source[after] == '}' {
					entry.lit = jsLiteralSpan{value: value, start: cs, end: ce, interpolated: interpolated}
					entry.hasLit = true
					parsedAny = true
					i = after
				} else {
					i = jsSkipMapValueToDelimiter(source, next)
				}
			} else {
				i = jsSkipMapValueToDelimiter(source, i)
			}
		} else if source[i] == '`' {
			cs, ce, next, interps, ok := jsParseTemplateLiteral(source, i)
			if ok && next > i {
				after := jsSkipMapTSAssertion(source, next)
				after = jsSkipMapSpace(source, after)
				if after >= n || source[after] == ',' || source[after] == '}' {
					entry.lit = jsLiteralSpan{value: source[cs:ce], start: cs, end: ce, template: true, interpolated: len(interps) > 0}
					entry.hasLit = true
					parsedAny = true
					i = after
				} else {
					i = jsSkipMapValueToDelimiter(source, next)
				}
			} else {
				i = jsSkipMapValueToDelimiter(source, i)
			}
		} else if source[i] == '{' {
			entry.nestedOpen = i
			parsedAny = true
			i = jsSkipMapValueToDelimiter(source, i)
		} else if source[i] == '[' {
			entry.nestedArray = i
			parsedAny = true
			i = jsSkipMapValueToDelimiter(source, i)
		} else {
			parsedAny = true
			i = jsSkipMapValueToDelimiter(source, i)
		}
		entries = append(entries, entry)
		if i < n && source[i] == ',' {
			i++
			continue
		}
		if i < n && source[i] == '}' {
			i++
			break
		}
		return nil, 0, false
	}
	if !parsedAny || len(entries) == 0 {
		return nil, 0, false
	}
	return entries, i, true
}

var jsMapTechnicalKeys = map[string]bool{
	"method": true, "mode": true, "path": true, "url": true, "uri": true, "href": true,
	"src": true, "headers": true, "header": true, "query": true, "params": true,
	"options": true, "color": true, "background": true, "backgroundcolor": true,
	"fontweight": true, "fontsize": true, "fontfamily": true, "border": true, "margin": true,
	"padding": true, "display": true, "position": true, "width": true, "height": true,
	"class": true, "classname": true, "style": true, "type": true, "status": true, "code": true,
	"id": true, "key": true, "token": true, "locale": true, "lang": true, "language": true,
	"timezone": true, "currency": true, "direction": true, "format": true, "date": true,
	"time": true, "event": true, "action": true, "channel": true, "endpoint": true,
	"host": true, "port": true, "protocol": true, "scheme": true, "accept": true,
	"contenttype": true, "cache": true, "credentials": true, "redirect": true, "referrer": true,
}

func jsMapKeyIsTechnical(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	k = strings.ReplaceAll(k, "-", "")
	k = strings.ReplaceAll(k, "_", "")
	return jsMapTechnicalKeys[k]
}

func jsMapIsLocaleKeyed(entries []jsMapEntry) bool {
	localeCount := 0
	hasComputedLang := false
	hasInvalid := false
	for _, entry := range entries {
		if entry.computedLang {
			hasComputedLang = true
			continue
		}
		if !entry.hasKey {
			hasInvalid = true
			continue
		}
		if jsIsLocaleCodeValue(entry.key) {
			localeCount++
			continue
		}
		switch strings.ToLower(entry.key) {
		case "default", "fallback":
			continue
		}
		hasInvalid = true
	}
	if hasComputedLang {
		return true
	}
	return !hasInvalid && len(entries) >= 2 && localeCount >= 2
}
