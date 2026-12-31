package core

import "strings"

// parseObjectKeysLanguageConditionAt handles
// `Object.keys(labels).includes(lang)` / `.some(k => k === lang)` when
// `labels` is a locale-keyed object literal or binding.
func parseObjectKeysLanguageConditionAt(source string, pos int, context string) (jsLanguageCondition, bool) {
	if !isJSIdentifierStart(source[pos]) {
		return jsLanguageCondition{}, false
	}
	chainEnd, chain := jsReadNormalizedChain(source, pos)
	if chain != "Object.keys" {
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
	arg := jsTrimExprComments(source[openPos+1 : closeCall-1])
	if !jsExpressionTextHasLocaleObject(arg, context) {
		return jsLanguageCondition{}, false
	}
	method, callPos, ok := jsParseArrayMethodSuffix(source, closeCall)
	if !ok {
		return jsLanguageCondition{}, false
	}
	return parseReceiverArrayMethodCondition(source, callPos, method, context)
}

func jsLocaleIndexSubjectValid(inner, context string) bool {
	s := jsStripReceiverWrappersText(strings.TrimSpace(inner))
	if s == "" {
		return false
	}
	if isSimpleJSIdentifier(s) {
		return jsTextIsLanguageDerivedExpression(s, context, map[string]bool{})
	}
	base := s
	hasCall := strings.Contains(s, "(")
	if !hasCall {
		if idx := strings.LastIndexByte(base, '['); idx > 0 && strings.HasSuffix(base, "]") {
			base = strings.TrimSpace(base[:idx])
		}
		if idx := strings.LastIndexByte(base, '.'); idx >= 0 {
			last := strings.TrimSpace(base[idx+1:])
			if idx := strings.LastIndexAny(last, "?."); idx >= 0 {
				last = strings.TrimSpace(last[idx+1:])
			}
			if last != "" && !jsIdentifierHasLanguageTokenStrict(last) {
				return false
			}
		}
	}
	if jsSubjectTextHasLanguageStrict(s) && jsTextIsLanguageSubject(s, nil) {
		return true
	}
	return jsTextIsLanguageDerivedExpression(s, context, map[string]bool{})
}

func jsLocaleIndexConditionTail(source string, closePos int) (jsLanguageCondition, bool) {
	i := jsSkipMapSpace(source, closePos)
	if i < len(source) {
		if source[i] == '.' {
			return jsLanguageCondition{}, false
		}
		if source[i] == '?' && i+1 < len(source) && source[i+1] == '.' {
			return jsLanguageCondition{}, false
		}
		if (source[i] == '=' || source[i] == '!') && i+1 < len(source) && source[i+1] == '=' {
			return jsLanguageCondition{}, false
		}
	}
	return jsParseLogicalTail(source, closePos)
}

func jsParseLocaleObjectIndexAfterReceiver(source string, recvEnd int, context string) (jsLanguageCondition, bool) {
	i := jsSkipMapSpace(source, recvEnd)
	if i+1 < len(source) && source[i] == '?' && source[i+1] == '.' {
		i = jsSkipMapSpace(source, i+2)
	}
	if i >= len(source) || source[i] != '[' {
		return jsLanguageCondition{}, false
	}
	closePos := jsSkipBalanced(source, i, '[', ']')
	if closePos <= 0 {
		return jsLanguageCondition{}, false
	}
	inner := strings.TrimSpace(source[i+1 : closePos-1])
	if inner == "" || !jsLocaleIndexSubjectValid(inner, context) {
		return jsLanguageCondition{}, false
	}
	return jsLocaleIndexConditionTail(source, closePos)
}

// parseLocaleObjectIndexConditionAt handles truthy locale-map checks such as
// `labels[lang] ? ... : ...` when `labels` is a locale-keyed object.
func parseLocaleObjectIndexConditionAt(source string, pos int, context string) (jsLanguageCondition, bool) {
	if !isJSIdentifierStart(source[pos]) {
		return jsLanguageCondition{}, false
	}
	chainEnd := jsReadIdentifierChain(source, pos)
	receiver := strings.TrimSpace(source[pos:chainEnd])
	if !isSimpleJSIdentifier(receiver) {
		return jsLanguageCondition{}, false
	}
	if !jsExpressionTextHasLocaleObject(receiver, context) {
		return jsLanguageCondition{}, false
	}
	return jsParseLocaleObjectIndexAfterReceiver(source, chainEnd, context)
}

// parseInlineLocaleObjectIndexConditionAt handles
// `({ zh: true, en: true })[lang] ? ...` and `{ zh: true, en: true }[lang] ? ...`.
func parseInlineLocaleObjectIndexConditionAt(source string, pos int, context string) (jsLanguageCondition, bool) {
	i := jsSkipMapSpace(source, pos)
	if i >= len(source) {
		return jsLanguageCondition{}, false
	}
	objOpen := -1
	recvEnd := 0
	if source[i] == '{' {
		objOpen = i
		if !jsObjectLiteralHasLocaleKeysOnly(source, i) {
			return jsLanguageCondition{}, false
		}
		_, closePos, ok := parseJSObjectMap(source, i)
		if !ok || closePos <= i {
			return jsLanguageCondition{}, false
		}
		recvEnd = closePos
	} else if source[i] == '(' && jsGroupingParenStart(source, i) {
		closeParen := jsSkipBalanced(source, i, '(', ')')
		if closeParen <= 0 {
			return jsLanguageCondition{}, false
		}
		innerStart := jsSkipMapSpace(source, i+1)
		if innerStart >= closeParen-1 || source[innerStart] != '{' {
			return jsLanguageCondition{}, false
		}
		if !jsObjectLiteralHasLocaleKeysOnly(source, innerStart) {
			return jsLanguageCondition{}, false
		}
		_, objClose, ok := parseJSObjectMap(source, innerStart)
		if !ok || jsSkipMapSpace(source, objClose) != closeParen-1 {
			return jsLanguageCondition{}, false
		}
		recvEnd = closeParen
	} else {
		_ = objOpen
		return jsLanguageCondition{}, false
	}
	return jsParseLocaleObjectIndexAfterReceiver(source, recvEnd, context)
}

func jsObjectLiteralHasLocaleKeysOnly(source string, pos int) bool {
	_, ok := jsObjectLiteralHasLocaleKeys(source, pos)
	return ok
}
