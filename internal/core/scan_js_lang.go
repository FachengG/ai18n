package core

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	jsDottedKeyPattern  = regexp.MustCompile(`^[A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)+$`)
	jsKebabClassPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[-_][a-z0-9]+)+$`)
	jsVueInterpolation  = regexp.MustCompile(`(?s)\{\{(.*?)\}\}`)
	jsCommonLocaleCodes = map[string]bool{
		"en": true, "zh": true, "ja": true, "ko": true, "fr": true, "de": true,
		"es": true, "it": true, "pt": true, "ru": true, "ar": true, "tr": true,
		"nl": true, "pl": true, "sv": true, "da": true, "fi": true, "cs": true,
		"el": true, "he": true, "th": true, "vi": true, "id": true, "ms": true,
		"uk": true, "ro": true, "hu": true, "bg": true, "sk": true, "hr": true,
	}
)

type jsLanguageCondition struct {
	questionPos  int
	conditionEnd int
}

type jsLiteralSpan struct {
	value        string
	start        int
	end          int
	template     bool
	interpolated bool
}

// scanJSLanguageTernaries reports hardcoded user-facing string literals in
// language-condition ternaries such as
// `lang === 'en' ? 'Hardcoded copy' : t('nav.title')`.
// It covers JS/TS/JSX/TSX syntax and Vue <script>, template interpolations and
// bound attribute expressions. Branch literals nested inside calls
// (for example t('key') arguments), arrays/objects/parentheses, comments,
// regex literals, JSX/HTML text, <pre>/<code> code samples and locale-code
// tokens are skipped; findings honor ai18n-ignore lines, scan_allowlist and
// scan_ignore_kinds.
func scanJSLanguageTernaries(rel, text, ext string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	emit := func(lit jsLiteralSpan, base int) {
		value := lit.value
		check := value
		switch {
		case lit.interpolated:
			check = jsTemplateStaticText(value)
		case lit.template:
			check = strings.Join(strings.Fields(jsTemplateStaticText(value)), " ")
		}
		if !looksLikeUserText(check) || looksLikeCode(check) || looksLikeJSTechnicalLiteral(check) || looksLikeJSCSSStyling(check) ||
			(lit.interpolated && looksLikeJSInterpolatedCSSClassTemplate(value)) {
			return
		}
		start := base + lit.start
		end := base + lit.end
		line := lineAt(text, start)
		if ignoredLine(line) {
			report.noteIgnoredLine()
			return
		}
		message := "potential hardcoded user-facing text in language-condition ternary; use the catalog (t(...)) for both language branches"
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
			message = fmt.Sprintf("potential hardcoded user-facing text with template interpolation in language-condition ternary; convert it to a catalog message with placeholder(s) %s and call t(key, params)", placeholderDesc)
			suggestion = fmt.Sprintf("ain add %s, then replace the interpolated template branch with t(\"<tag-or-key>\", { %s })", quoteJSForSuggestion(sourceSample), strings.Join(params, ", "))
		}
		add(ScanFinding{
			Severity:   "warning",
			File:       rel,
			Line:       line,
			StartByte:  start,
			EndByte:    end,
			Kind:       "js_language_ternary",
			Text:       value,
			Message:    message,
			Suggestion: suggestion,
		})
	}

	mapEmitted := map[string]bool{}
	emitMap := func(lit jsLiteralSpan, start, end int, localeMap bool) {
		line := lineAt(text, start)
		if ignoredLine(line) {
			report.noteIgnoredLine()
			return
		}
		value := lit.value
		message := "potential hardcoded language-branch object-map copy; store each value in the catalog and select it with t(...) instead of a language-condition object map"
		suggestion := fmt.Sprintf("ain add %s; add this language-branch value to the catalog and replace the object-map entry with t(...)", quoteJSForSuggestion(value))
		if localeMap {
			message = "potential hardcoded locale-map copy; store each locale value in the catalog and select it with t(...) instead of an object keyed by locale code"
			suggestion = fmt.Sprintf("ain add %s; add every locale value to the catalog and replace this locale map with t(...) keyed by the active locale", quoteJSForSuggestion(value))
		}
		if lit.interpolated {
			sourceSample, placeholders, params := jsInterpolatedCatalogTemplate(value)
			placeholderList := make([]string, 0, len(placeholders))
			for _, name := range placeholders {
				placeholderList = append(placeholderList, "{"+name+"}")
			}
			placeholderDesc := strings.Join(placeholderList, ", ")
			value = sourceSample
			if localeMap {
				message = fmt.Sprintf("potential hardcoded locale-map copy with template interpolation; convert it to a catalog message with placeholder(s) %s and call t(key, params)", placeholderDesc)
				suggestion = fmt.Sprintf("ain add %s, then replace this locale-map value with t(\"<tag-or-key>\", { %s })", quoteJSForSuggestion(sourceSample), strings.Join(params, ", "))
			} else {
				message = fmt.Sprintf("potential hardcoded language-branch object-map copy with template interpolation; convert it to a catalog message with placeholder(s) %s and call t(key, params)", placeholderDesc)
				suggestion = fmt.Sprintf("ain add %s, then replace this object-map value with t(\"<tag-or-key>\", { %s })", quoteJSForSuggestion(sourceSample), strings.Join(params, ", "))
			}
		}
		add(ScanFinding{
			Severity:   "warning",
			File:       rel,
			Line:       line,
			StartByte:  start,
			EndByte:    end,
			Kind:       "js_language_map",
			Text:       value,
			Message:    message,
			Suggestion: suggestion,
		})
	}
	scanBranchMaps := func(source string, base int, questionPos int) {
		trueStart, colonPos, falseStart, falseEnd, ok := jsLanguageTernaryBranchRanges(source, questionPos)
		if !ok {
			return
		}
		scanJSObjectMapsInRange(source, base, trueStart, colonPos, mapEmitted, emitMap)
		scanJSObjectMapsInRange(source, base, falseStart, falseEnd, mapEmitted, emitMap)
	}

	var scanRange func(source string, base int)
	scanRange = func(source string, base int) {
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
			if c == '<' && strings.HasPrefix(source[i:], "<!--") {
				i += 4
				for i+3 < n && !strings.HasPrefix(source[i:], "-->") {
					i++
				}
				if i+3 <= n {
					i += 3
				}
				continue
			}
			if c == '/' && jsLooksLikeRegexStart(source, i) {
				if cond, ok := parseRegexLanguageCondition(source, i); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if next := jsSkipRegexLiteral(source, i); next > i {
					i = next
					continue
				}
			}
			if c == '`' {
				if cond, ok := parseReversedLanguageCondition(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if _, _, end, interps, ok := jsParseTemplateLiteral(source, i); ok {
					for _, r := range interps {
						scanRange(source[r[0]:r[1]], base+r[0])
					}
					if end > i {
						i = end
					} else {
						i++
					}
					continue
				}
				i++
				continue
			}
			if c == '\'' || c == '"' {
				if cond, ok := parseReversedLanguageCondition(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if _, _, _, next, _ := jsStringLiteralAt(source, i); next > i {
					i = next
				} else {
					i++
				}
				continue
			}
			if (c >= '0' && c <= '9') || (c == '-' && i+1 < n && source[i+1] >= '0' && source[i+1] <= '9') {
				if cond, ok := parseReversedArrayIndexOfCondition(source, i); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
			}
			if c == '{' {
				if cond, ok := parseInlineLocaleObjectIndexConditionAt(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				emitJSObjectMapAt(source, base, i, false, false, mapEmitted, emitMap)
				i++
				continue
			}
			if c == '[' {
				if cond, ok := parseArrayIncludesLanguageCondition(source, i); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				i++
				continue
			}
			if c == '(' {
				if cond, ok := parseInlineLocaleObjectIndexConditionAt(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseWrappedLocaleArrayMethodCondition(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseWrappedHasOwnPropertyCondition(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseInLanguageConditionAt(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseWrappedHasLanguageCondition(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseWrappedRegexLanguageCondition(source, i); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseArrayIncludesLanguageCondition(source, i); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if jsGroupingParenStart(source, i) {
					if cond, ok := parseParenthesizedLanguageCondition(source, i, text); ok {
						for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
							emit(lit, base)
						}
						scanBranchMaps(source, base, cond.questionPos)
						if cond.conditionEnd > i {
							i = cond.conditionEnd
						} else {
							i++
						}
						continue
					}
				}
				i++
				continue
			}
			if isJSIdentifierStart(c) {
				if cond, ok := parseObjectKeysLanguageConditionAt(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseLocaleObjectIndexConditionAt(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseInLanguageConditionAt(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseObjectHasOwnLanguageCondition(source, i, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if cond, ok := parseNewMapSetHasLanguageCondition(source, i); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i++
					}
					continue
				}
				if lits, endPos, ok := parseObjectFromEntriesLanguageMap(source, i); ok {
					for _, lit := range lits {
						if !jsMapValueLooksLikeCopy(lit) {
							continue
						}
						start := base + lit.start
						end := base + lit.end
						key := fmt.Sprintf("%d:%d", start, end)
						if mapEmitted[key] {
							continue
						}
						mapEmitted[key] = true
						emitMap(lit, start, end, true)
					}
					if endPos > i {
						i = endPos
						continue
					}
				}
				if lits, endPos, ok := parseNewMapLanguageMapLookup(source, i); ok {
					for _, lit := range lits {
						if !jsMapValueLooksLikeCopy(lit) {
							continue
						}
						start := base + lit.start
						end := base + lit.end
						key := fmt.Sprintf("%d:%d", start, end)
						if mapEmitted[key] {
							continue
						}
						mapEmitted[key] = true
						emitMap(lit, start, end, true)
					}
					if endPos > i {
						i = endPos
						continue
					}
				}
				chainEnd := jsReadIdentifierChain(source, i)
				chain := source[i:chainEnd]
				if cond, ok := jsParseLanguageConditionContext(source, chainEnd, chain, text); ok {
					for _, lit := range jsLanguageTernaryLiterals(source, cond.questionPos) {
						emit(lit, base)
					}
					scanBranchMaps(source, base, cond.questionPos)
					if cond.conditionEnd > i {
						i = cond.conditionEnd
					} else {
						i = chainEnd
					}
					continue
				}
				if chainEnd > i {
					i = chainEnd
				} else {
					i++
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
			scanRange(text[loc[0]:loc[1]], loc[0])
		}
		for _, loc := range jsVueInterpolation.FindAllStringSubmatchIndex(template, -1) {
			if len(loc) >= 4 && loc[2] >= 0 {
				scanRange(text[loc[2]:loc[3]], loc[2])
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
			scanRange(text[start:end], start)
		}
	case ".jsx", ".tsx":
		masked := maskJSXText(maskCodePreContent(text))
		scanRange(masked, 0)
	default:
		scanRange(text, 0)
	}
}
