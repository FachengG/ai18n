package catalog

import (
	"strconv"
	"strings"

	scantext "github.com/FachengG/ai18n/internal/scan/text"
)

// The frontend dynamic-key scanner is intentionally lexical rather than a full
// TypeScript parser. It only needs to (a) narrow literal-union parameters and
// variables in the supported inline shapes and (b) extract literal-only
// ternaries. Anything ambiguous (comments, object literals, type aliases,
// cross-file types, optional annotations, mixed ternaries) must fall back to a
// wildcard prefix match so live keys are protected from unused/prune.

type frontendVueScriptRange struct {
	start int
	end   int
	setup bool
	jsx   bool
}

type frontendVueTemplateExprScan struct {
	start    int
	end      int
	analyzer *frontendDynamicAnalyzer
}

var frontendMultiCharOps = []string{"===", "!==", ">>>", "=>", "...", "?.", "??=", "||=", "&&=", "??", "==", "!=", "<=", ">=", "&&", "||", "++", "--", "+=", "-=", "*=", "/="}

type frontendTokKind int

const (
	frontendTokIdent frontendTokKind = iota
	frontendTokString
	frontendTokPunct
	frontendTokOther
)

type frontendTok struct {
	kind  frontendTokKind
	text  string
	start int
	end   int
	line  int
}

type frontendTypeDecl struct {
	name           string
	choices        []string
	start          int
	end            int
	vueSetupScript int // 1-based script-setup index; 0 means ordinary lexical range
}

// frontendDynamicAnalyzer holds one file's lexical analysis shared by all
// dynamic-key recognition calls in that file.
type frontendDynamicAnalyzer struct {
	context                 string
	vueScripts              []frontendVueScriptRange
	jsx                     bool
	jsxRanges               [][2]int
	templateExprs           []frontendVueTemplateExprScan
	templateDirectiveScopes []frontendVueDirectiveScope
	decls                   []frontendTypeDecl
	declsReady              bool
}

func newFrontendDynamicAnalyzer(context string, vueScripts ...frontendVueScriptRange) *frontendDynamicAnalyzer {
	return &frontendDynamicAnalyzer{context: context, vueScripts: vueScripts}
}

func frontendIsIdentStart(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c >= 0x80
}

func frontendIsIdentByte(c byte) bool {
	return frontendIsIdentStart(c) || (c >= '0' && c <= '9')
}

func frontendSkipTemplateSource(source string, start int) int {
	n := len(source)
	i := start + 1
	for i < n {
		switch source[i] {
		case '\\':
			i += 2
			continue
		case '`':
			return i + 1
		case '$':
			if i+1 < n && source[i+1] == '{' {
				closePos := scantext.SkipBraceExpression(source, i+1)
				if closePos > i+2 && closePos <= n && source[closePos-1] == '}' {
					i = closePos
					continue
				}
			}
		}
		i++
	}
	return n
}

func frontendLooksLikeRegexStart(toks []frontendTok) bool {
	if len(toks) == 0 {
		return true
	}
	last := toks[len(toks)-1]
	if last.kind == frontendTokIdent {
		switch last.text {
		case "return", "typeof", "instanceof", "in", "of", "new", "delete", "void", "throw",
			"case", "do", "else", "yield", "await", "export", "default", "if", "while", "for", "switch", "catch", "with":
			return true
		}
		return false
	}
	if last.kind == frontendTokString || last.kind == frontendTokOther {
		return false
	}
	switch last.text {
	case ")":
		depth := 1
		i := len(toks) - 2
		for i >= 0 && depth > 0 {
			if toks[i].kind == frontendTokPunct {
				switch toks[i].text {
				case ")":
					depth++
				case "(":
					depth--
				}
			}
			i--
		}
		if depth != 0 || i < 0 {
			return false
		}
		if toks[i].kind == frontendTokIdent {
			switch toks[i].text {
			case "if", "for", "while", "with", "switch", "catch":
				return true
			}
		}
		return false
	case "]", "++", "--":
		return false
	}
	return true
}

// frontendQuoteCanStartLiteral reports whether a single/double quote at pos
// can begin a JS string literal rather than being prose punctuation/apostrophe
// in JSX/Vue template text. A quote immediately after a non-keyword word (for
// example "It's" or 'He said "hi"') is treated as text, while normal JS
// positions (operators, delimiters, start of file) and keywords such as
// `return "x"` remain string starts.
func frontendQuoteCanStartLiteral(source string, pos int) bool {
	prev := pos - 1
	for prev >= 0 && (source[prev] == ' ' || source[prev] == '\t' || source[prev] == '\r' || source[prev] == '\n') {
		prev--
	}
	if prev < 0 || !frontendIsIdentByte(source[prev]) {
		return true
	}
	start := prev
	for start > 0 && frontendIsIdentByte(source[start-1]) {
		start--
	}
	switch source[start : prev+1] {
	case "return", "case", "throw", "typeof", "instanceof", "in", "of", "new", "delete", "void",
		"yield", "await", "else", "do", "from", "as", "satisfies", "assert", "with", "default", "import", "export":
		return true
	}
	return false
}

// frontendRegexStartsAt applies a conservative JS regex-literal heuristic
// based on the preceding significant token/word. It is used by the lexical
// literal/template scanners so a backtick or brace inside a regex literal (for
// example /`/ or /\{/ ) does not open a string/template/interpolation.
func frontendGreaterClosesJSXTag(source string, gtPos int) bool {
	p := gtPos - 1
	for p >= 0 && (source[p] == ' ' || source[p] == '\t' || source[p] == '\r' || source[p] == '\n') {
		p--
	}
	if p < 0 {
		return false
	}
	c := source[p]
	if c == '"' || c == '\'' || c == '}' || c == '/' {
		return true
	}
	if !frontendIsIdentByte(c) && c != '.' && c != '-' && c != ':' {
		return false
	}
	for p >= 0 && (frontendIsIdentByte(source[p]) || source[p] == '.' || source[p] == '-' || source[p] == ':') {
		p--
	}
	for p >= 0 && (source[p] == ' ' || source[p] == '\t' || source[p] == '\r' || source[p] == '\n') {
		p--
	}
	if p > 0 && source[p] == '/' && source[p-1] == '<' {
		return true
	}
	return p >= 0 && source[p] == '<'
}

func frontendParenFollowsControlKeyword(source string, closePos int) bool {
	if closePos < 0 || closePos >= len(source) || source[closePos] != ')' {
		return false
	}
	toks := frontendTokenize(source[:closePos+1])
	if len(toks) == 0 {
		return false
	}
	last := toks[len(toks)-1]
	if last.kind != frontendTokPunct || last.text != ")" || last.end != closePos+1 {
		return false
	}
	depth := 0
	for i := len(toks) - 1; i >= 0; i-- {
		t := toks[i]
		if t.kind != frontendTokPunct {
			continue
		}
		switch t.text {
		case ")":
			depth++
		case "(":
			depth--
			if depth != 0 {
				continue
			}
			if i == 0 {
				return false
			}
			prev := toks[i-1]
			if prev.kind != frontendTokIdent {
				return false
			}
			if i >= 2 && toks[i-2].kind == frontendTokPunct && (toks[i-2].text == "." || toks[i-2].text == "?.") {
				return false
			}
			switch prev.text {
			case "if", "for", "while", "with", "switch", "catch":
				return true
			}
			return false
		}
	}
	return false
}

func frontendBraceClosesBlock(source string, closePos int) bool {
	depth := 1
	i := closePos - 1
	for i >= 0 && depth > 0 {
		switch source[i] {
		case '}':
			depth++
		case '{':
			depth--
		}
		i--
	}
	if depth != 0 {
		return false
	}
	for i >= 0 && (source[i] == ' ' || source[i] == '\t' || source[i] == '\r' || source[i] == '\n') {
		i--
	}
	if i < 0 {
		return true
	}
	c := source[i]
	switch c {
	case ';', '{', '}', ')':
		return true
	case '>':
		return i > 0 && source[i-1] == '='
	}
	if frontendIsIdentByte(c) {
		end := i
		for i >= 0 && frontendIsIdentByte(source[i]) {
			i--
		}
		switch source[i+1 : end+1] {
		case "else", "try", "finally", "do":
			return true
		}
	}
	return false
}

type frontendRegexMode uint8

const (
	frontendRegexAllowStatement frontendRegexMode = 1 << iota
	frontendRegexAllowLoose
)

func frontendRegexStartsAt(source string, slashPos int) bool {
	return frontendRegexStartsAtMode(source, slashPos, 0)
}

// frontendRegexStartsAtMode applies a conservative JS regex-literal heuristic.
// frontendRegexAllowStatement enables regex-after-control-`)`/block-`}` forms
// in JS-like files; frontendRegexAllowLoose additionally permits leading-space
// and `{`-leading regex patterns (used for plain .ts where JSX text cannot
// appear).
func frontendRegexStartsAtMode(source string, slashPos int, mode frontendRegexMode) bool {
	allowStatement := mode&frontendRegexAllowStatement != 0
	allowLoose := mode&frontendRegexAllowLoose != 0
	if !allowLoose && slashPos+1 < len(source) {
		switch source[slashPos+1] {
		case ' ', '\t', '\r', '\n':
			return false
		}
	}
	// A slash followed by an interpolation brace such as `/{t(...)}` is
	// template/JSX text; plain .ts additionally allows quote/backtick regex
	// patterns such as /{`...`}/.
	look := slashPos + 1
	for look < len(source) && (source[look] == ' ' || source[look] == '\t' || source[look] == '\r' || source[look] == '\n') {
		look++
	}
	if look < len(source) && source[look] == '{' {
		if !allowLoose || look+1 >= len(source) {
			return false
		}
		switch source[look+1] {
		case '`', '"', '\'', '\\':
		default:
			return false
		}
	}
	prev := slashPos - 1
	for prev >= 0 && (source[prev] == ' ' || source[prev] == '\t' || source[prev] == '\r' || source[prev] == '\n') {
		prev--
	}
	if prev < 0 {
		return true
	}
	if source[prev] == '<' {
		// HTML/Vue closing tag (`</p>`), not a JS regex literal.
		return false
	}
	if (source[prev] == '+' || source[prev] == '-') && prev > 0 && source[prev-1] == source[prev] {
		// Postfix ++/--: the following slash is division.
		return false
	}
	if source[prev] == '!' && prev > 0 {
		c := source[prev-1]
		if frontendIsIdentByte(c) || c == ')' || c == ']' {
			// TypeScript non-null assertion followed by division.
			return false
		}
	}
	if source[prev] == '>' {
		if prev > 0 && source[prev-1] == '=' {
			return true
		}
		if frontendGreaterClosesJSXTag(source, prev) {
			return false
		}
		return true
	}
	switch source[prev] {
	case '(', ',', '=', ':', '[', '{', '!', '&', '|', '?', ';', '+', '-', '*', '%', '^', '~':
		return true
	}
	if allowStatement {
		if source[prev] == ')' && frontendParenFollowsControlKeyword(source, prev) {
			return true
		}
		if source[prev] == '}' && frontendBraceClosesBlock(source, prev) {
			return true
		}
	}
	if frontendIsIdentByte(source[prev]) {
		start := prev
		for start > 0 && frontendIsIdentByte(source[start-1]) {
			start--
		}
		switch source[start : prev+1] {
		case "return", "typeof", "instanceof", "in", "of", "new", "delete", "void", "throw",
			"case", "do", "else", "yield", "await", "export", "default":
			return true
		}
	}
	return false
}

func frontendSkipRegexSource(source string, start int) int {
	n := len(source)
	i := start + 1
	inClass := false
	for i < n {
		c := source[i]
		if c == '\\' {
			i += 2
			continue
		}
		if c == '\n' || c == '\r' {
			return start + 1
		}
		if c == '[' {
			inClass = true
			i++
			continue
		}
		if c == ']' {
			inClass = false
			i++
			continue
		}
		if c == '/' && !inClass {
			i++
			for i < n && (source[i] >= 'a' && source[i] <= 'z' || source[i] >= 'A' && source[i] <= 'Z') {
				i++
			}
			return i
		}
		i++
	}
	return start + 1
}

func frontendTokenize(source string) []frontendTok {
	var toks []frontendTok
	n := len(source)
	line := 1
	for i := 0; i < n; {
		c := source[i]
		if c == '\n' {
			line++
			i++
			continue
		}
		if c == '\r' || c == ' ' || c == '\t' || c == '\f' || c == '\v' {
			i++
			continue
		}
		if c == '/' && i+1 < n && source[i+1] == '/' {
			i += 2
			for i < n && source[i] != '\n' && source[i] != '\r' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < n && source[i+1] == '*' {
			start := i
			i += 2
			for i+1 < n && (source[i] != '*' || source[i+1] != '/') {
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			line += strings.Count(source[start:i], "\n")
			continue
		}
		if c == '<' && strings.HasPrefix(source[i:], "<!--") {
			start := i
			i += 4
			for i+3 < n && !strings.HasPrefix(source[i:], "-->") {
				i++
			}
			if i+3 <= n {
				i += 3
			} else {
				i = n
			}
			line += strings.Count(source[start:i], "\n")
			continue
		}
		start := i
		startLine := line
		if c == '\'' || c == '"' {
			if !frontendQuoteCanStartLiteral(source, i) {
				i++
				continue
			}
			val, next, ok := frontendDecodedQuotedLiteralAt(source, i)
			if ok {
				line += strings.Count(source[start:next], "\n")
				toks = append(toks, frontendTok{kind: frontendTokString, text: val, start: start, end: next, line: startLine})
				i = next
				continue
			}
			i++
			for i < n && source[i] != '\n' && source[i] != '\r' {
				i++
			}
			toks = append(toks, frontendTok{kind: frontendTokOther, text: source[start:i], start: start, end: i, line: startLine})
			continue
		}
		if c == '`' {
			next := frontendSkipTemplateSource(source, i)
			if next <= i {
				next = i + 1
			}
			line += strings.Count(source[start:next], "\n")
			kind := frontendTokOther
			text := "`"
			if next > start+1 && next <= n && source[next-1] == '`' {
				raw := source[start+1 : next-1]
				if len(scantext.TemplateInterpolationRanges(raw)) == 0 {
					kind = frontendTokString
					text = scantext.DecodeTemplateText(raw)
				}
			}
			toks = append(toks, frontendTok{kind: kind, text: text, start: start, end: next, line: startLine})
			i = next
			continue
		}
		if c == '/' && frontendLooksLikeRegexStart(toks) {
			next := frontendSkipRegexSource(source, i)
			if next > i+1 {
				line += strings.Count(source[start:next], "\n")
				toks = append(toks, frontendTok{kind: frontendTokOther, text: "regex", start: start, end: next, line: startLine})
				i = next
				continue
			}
		}
		if frontendIsIdentStart(c) {
			i++
			for i < n && frontendIsIdentByte(source[i]) {
				i++
			}
			toks = append(toks, frontendTok{kind: frontendTokIdent, text: source[start:i], start: start, end: i, line: startLine})
			continue
		}
		if c >= '0' && c <= '9' {
			i++
			for i < n && ((source[i] >= '0' && source[i] <= '9') || (source[i] >= 'a' && source[i] <= 'f') ||
				(source[i] >= 'A' && source[i] <= 'F') || source[i] == 'x' || source[i] == 'X' || source[i] == '_' || source[i] == '.') {
				i++
			}
			toks = append(toks, frontendTok{kind: frontendTokOther, text: source[start:i], start: start, end: i, line: startLine})
			continue
		}
		matched := false
		for _, op := range frontendMultiCharOps {
			if strings.HasPrefix(source[i:], op) {
				i += len(op)
				toks = append(toks, frontendTok{kind: frontendTokPunct, text: op, start: start, end: i, line: startLine})
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		i++
		toks = append(toks, frontendTok{kind: frontendTokPunct, text: source[start:i], start: start, end: i, line: startLine})
	}
	return toks
}

func frontendBracketMaps(toks []frontendTok) (map[int]int, map[int]int) {
	openToClose := map[int]int{}
	closeToOpen := map[int]int{}
	var stack []int
	pairs := map[string]string{")": "(", "]": "[", "}": "{"}
	for i, t := range toks {
		if t.kind != frontendTokPunct {
			continue
		}
		switch t.text {
		case "(", "[", "{":
			stack = append(stack, i)
		case ")", "]", "}":
			if len(stack) == 0 {
				continue
			}
			expected := pairs[t.text]
			idx := len(stack) - 1
			for idx >= 0 && toks[stack[idx]].text != expected {
				idx--
			}
			if idx >= 0 {
				open := stack[idx]
				openToClose[open] = i
				closeToOpen[i] = open
				// Discard stray openers above the match (for example prose
				// parentheses in JSX text) so valid outer groups still close.
				stack = stack[:idx]
			}
		}
	}
	return openToClose, closeToOpen
}

func frontendStripOuterParens(toks []frontendTok, openMap map[int]int, lo, hi int) (int, int) {
	for lo < hi {
		if toks[lo].kind != frontendTokPunct || toks[lo].text != "(" {
			break
		}
		closeIdx, ok := openMap[lo]
		if !ok || closeIdx != hi {
			break
		}
		lo++
		hi--
	}
	return lo, hi
}

// frontendLiteralUnionChoices parses a direct inline string-literal union such
// as `"week" | "month" | "year"` (optional undefined/null ignored) and returns
// its non-empty string choices. Any other type syntax returns nil.
func frontendLiteralUnionChoices(toks []frontendTok, from, to int) []string {
	if from >= to {
		return nil
	}
	var choices []string
	seen := map[string]bool{}
	idx := from
	first := true
	for idx < to {
		if !first {
			if idx >= to || toks[idx].kind != frontendTokPunct || toks[idx].text != "|" {
				return nil
			}
			idx++
			if idx >= to {
				return nil
			}
		}
		first = false
		t := toks[idx]
		switch {
		case t.kind == frontendTokString:
			if !seen[t.text] {
				seen[t.text] = true
				choices = append(choices, t.text)
			}
		case t.kind == frontendTokIdent && (t.text == "undefined" || t.text == "null"):
			// Allowed in a literal union; the runtime value must still be one
			// of the string choices for a key lookup, so they do not narrow keys.
		default:
			return nil
		}
		idx++
	}
	if len(choices) == 0 || len(choices) > 16 {
		return nil
	}
	return choices
}

func frontendPunctIs(toks []frontendTok, idx int, text string) bool {
	return idx >= 0 && idx < len(toks) && toks[idx].kind == frontendTokPunct && toks[idx].text == text
}

func frontendIdentIs(toks []frontendTok, idx int, text string) bool {
	return idx >= 0 && idx < len(toks) && toks[idx].kind == frontendTokIdent && toks[idx].text == text
}

func frontendControlKeyword(name string) bool {
	switch name {
	case "if", "else", "for", "while", "do", "switch", "case", "catch", "with", "return", "throw",
		"typeof", "instanceof", "in", "of", "new", "delete", "void", "yield", "await", "function",
		"class", "extends", "import", "export", "default", "try", "finally":
		return true
	}
	return false
}

// frontendIsFunctionParamList reports whether the parenthesized token group
// starting at open is a function/arrow/method parameter list (rather than a
// call or control-flow condition) and whether it belongs to an arrow function.
func frontendIsFunctionParamList(toks []frontendTok, openMap map[int]int, open int) (bool, bool) {
	closeIdx, ok := openMap[open]
	if !ok {
		return false, false
	}
	arrow := false
	j := closeIdx + 1
	if j < len(toks) && toks[j].kind == frontendTokPunct && toks[j].text == "=>" {
		arrow = true
	} else if j < len(toks) && toks[j].kind == frontendTokPunct && toks[j].text == ":" {
		for k := j + 1; k < len(toks); k++ {
			tt := toks[k]
			if tt.kind == frontendTokPunct && tt.text == "=>" {
				arrow = true
				break
			}
			if tt.kind == frontendTokPunct && (tt.text == "{" || tt.text == ";" || tt.text == "," || tt.text == "=" || tt.text == ")" || tt.text == "]" || tt.text == "}") {
				break
			}
			if c, ok := openMap[k]; ok {
				k = c
				continue
			}
		}
	}
	prev := open - 1
	if arrow {
		// Type-only aliases/interfaces/declare/interface member signatures are
		// filtered by frontendTypeOnlyTokens. Runtime arrows can follow `:` in
		// object literals, `return`, call arguments, etc.; ambiguous contexts
		// are recorded with nil choices in ensureDecls so they shadow outer
		// unions without narrowing.
		return true, true
	}
	if prev < 0 {
		return false, false
	}
	if frontendIdentIs(toks, prev, "function") {
		return true, false
	}
	methodName := false
	if toks[prev].kind == frontendTokIdent {
		if frontendControlKeyword(toks[prev].text) {
			return false, false
		}
		methodName = true
		p2 := prev - 1
		if frontendPunctIs(toks, p2, "*") {
			p2--
		}
		if frontendIdentIs(toks, p2, "function") {
			return true, false
		}
	} else if toks[prev].kind == frontendTokPunct && toks[prev].text == "]" {
		// Computed method name: { ["m"]() { ... } }.
		methodName = true
	} else if toks[prev].kind == frontendTokString ||
		(toks[prev].kind == frontendTokOther && toks[prev].text != "`" && toks[prev].text != "regex") {
		// String/numeric literal method name: class C { "m"() {} 1() {} }.
		methodName = true
	}
	if !methodName {
		return false, false
	}
	// Method definition: name(...) { ... } or name(...): ReturnType { ... }.
	k := closeIdx + 1
	if k < len(toks) && toks[k].kind == frontendTokPunct && toks[k].text == ":" {
		if _, ok := frontendReturnTypeBodyOpen(toks, openMap, k); ok {
			return true, false
		}
		return false, false
	}
	return k < len(toks) && toks[k].kind == frontendTokPunct && toks[k].text == "{", false
}

// frontendReturnTypeBodyOpen locates the runtime body `{` after a function or
// method return type. It rejects signatures without a body (overloads,
// interface/ambient/abstract declarations) and distinguishes object return
// types (`: { a: T } { ... }`) from the body brace.
func frontendReturnTypeBodyOpen(toks []frontendTok, openMap map[int]int, colonIdx int) (int, bool) {
	n := len(toks)
	for j := colonIdx + 1; j < n; {
		tt := toks[j]
		if j > colonIdx+1 && tt.line > toks[j-1].line && !frontendTokensContinueExpr(toks[j-1], tt) &&
			!(tt.kind == frontendTokPunct && tt.text == "{") {
			return 0, false
		}
		if tt.kind == frontendTokPunct {
			switch tt.text {
			case ";", "=", ",", ")", "]", "}":
				return 0, false
			case "(", "[":
				c, ok := openMap[j]
				if !ok {
					return 0, false
				}
				j = c + 1
				continue
			case "{":
				c, ok := openMap[j]
				if !ok {
					return 0, false
				}
				prev := toks[j-1]
				prevTypeCont := prev.kind == frontendTokPunct &&
					(prev.text == ":" || prev.text == "|" || prev.text == "&" || prev.text == "," || prev.text == "<")
				if prevTypeCont {
					j = c + 1
					continue
				}
				return j, true
			}
		}
		j++
	}
	return 0, false
}

// frontendTokensContinueExpr reports whether a line break between prev and
// next is an expression continuation rather than an ASI statement boundary.
// It is intentionally conservative for arrow-expression body scope ends.
func frontendTokensContinueExpr(prev, next frontendTok) bool {
	isContinuePunct := func(text string) bool {
		switch text {
		case "+", "-", "*", "/", "%", "&&", "||", "??", "?", ":", ",", ".", "?.",
			"=", "+=", "-=", "*=", "/=", "==", "===", "!=", "!==", "<", ">", "<=", ">=",
			"&", "|", "^", "!", "~", "=>", "...":
			return true
		}
		return false
	}
	if prev.kind == frontendTokPunct && isContinuePunct(prev.text) {
		return true
	}
	if next.kind == frontendTokPunct && (isContinuePunct(next.text) || next.text == "(" || next.text == "[") {
		return true
	}
	if next.kind == frontendTokOther && (next.text == "`" || next.text == "regex") {
		// Tagged template or regex continuation after a line break.
		return true
	}
	if prev.kind == frontendTokIdent {
		switch prev.text {
		case "in", "instanceof", "as", "satisfies", "of":
			return true
		}
	}
	if next.kind == frontendTokIdent {
		switch next.text {
		case "as", "satisfies", "instanceof", "in":
			return true
		}
	}
	return false
}

// frontendFunctionScopeEnd returns the source offset where a function's
// parameter scope ends. Arrow expression bodies end at the expression boundary.
func frontendArrowExpressionEnd(source string, toks []frontendTok, openMap map[int]int, start int) int {
	n := len(toks)
	if start >= n {
		return len(source)
	}
	for k := start; k < n; {
		if k > start && toks[k].line > toks[k-1].line && !frontendTokensContinueExpr(toks[k-1], toks[k]) {
			return toks[k].start
		}
		if c, ok := openMap[k]; ok {
			k = c + 1
			continue
		}
		tt := toks[k]
		if tt.kind == frontendTokPunct && (tt.text == ";" || tt.text == "," || tt.text == ")" || tt.text == "]" || tt.text == "}") {
			return tt.start
		}
		k++
	}
	return len(source)
}

func frontendFunctionScopeEnd(source string, toks []frontendTok, openMap map[int]int, closeIdx int, arrow bool) (int, bool) {
	n := len(toks)
	j := closeIdx + 1
	if arrow {
		if j < n && toks[j].kind == frontendTokPunct && toks[j].text == ":" {
			j++
			for j < n {
				if toks[j].kind == frontendTokPunct && toks[j].text == "=>" {
					break
				}
				if toks[j].kind == frontendTokPunct && (toks[j].text == ";" || toks[j].text == "=" || toks[j].text == "," || toks[j].text == "{") {
					return 0, false
				}
				if c, ok := openMap[j]; ok {
					j = c + 1
					continue
				}
				j++
			}
		}
		if j >= n || toks[j].kind != frontendTokPunct || toks[j].text != "=>" {
			return 0, false
		}
		j++
		if j >= n {
			return len(source), true
		}
		if toks[j].kind == frontendTokPunct && toks[j].text == "{" {
			if c, ok := openMap[j]; ok {
				return toks[c].end, true
			}
			return 0, false
		}
		return frontendArrowExpressionEnd(source, toks, openMap, j), true
	}
	bodyIdx := j
	if j < n && toks[j].kind == frontendTokPunct && toks[j].text == ":" {
		b, ok := frontendReturnTypeBodyOpen(toks, openMap, j)
		if !ok {
			return 0, false
		}
		bodyIdx = b
	}
	if bodyIdx >= n || toks[bodyIdx].kind != frontendTokPunct || toks[bodyIdx].text != "{" {
		return 0, false
	}
	c, ok := openMap[bodyIdx]
	if !ok {
		return 0, false
	}
	return toks[c].end, true
}

// frontendMarkVariableAnnotationTypes marks inline type annotations of
// const/let/var declarations (including generic/function-type/object types)
// so nested function-type arrows are treated as types, not runtime params.
func frontendMarkVariableAnnotationTypes(mark []bool, toks []frontendTok, openMap map[int]int) {
	n := len(toks)
	markRange := func(a, b int) {
		if a < 0 {
			a = 0
		}
		if b > len(mark) {
			b = len(mark)
		}
		for k := a; k < b; k++ {
			mark[k] = true
		}
	}
	for i := 0; i < n; i++ {
		t := toks[i]
		if t.kind != frontendTokIdent || (t.text != "const" && t.text != "let" && t.text != "var") {
			continue
		}
		if i > 0 && toks[i-1].kind == frontendTokPunct && (toks[i-1].text == "." || toks[i-1].text == "?.") {
			continue
		}
		j := i + 1
		for j < n {
			if toks[j].kind == frontendTokPunct && (toks[j].text == "{" || toks[j].text == "[") {
				c, ok := openMap[j]
				if !ok || c >= n {
					break
				}
				j = c + 1
			} else if toks[j].kind == frontendTokIdent {
				j++
			} else {
				break
			}
			if frontendPunctIs(toks, j, "?") {
				j++
			}
			if frontendPunctIs(toks, j, ":") {
				start := j
				k := j + 1
				for k < n {
					tt := toks[k]
					if tt.kind == frontendTokPunct && (tt.text == "=" || tt.text == "," || tt.text == ";" || tt.text == ")" || tt.text == "]" || tt.text == "}") {
						break
					}
					if k > start && tt.line > toks[k-1].line && !frontendTokensContinueExpr(toks[k-1], tt) &&
						!(tt.kind == frontendTokPunct && (tt.text == "{" || tt.text == "|" || tt.text == "&")) {
						break
					}
					if c, ok := openMap[k]; ok {
						k = c + 1
						continue
					}
					k++
				}
				markRange(start, k)
				j = k
			}
			done := false
			for j < n {
				if c, ok := openMap[j]; ok {
					j = c + 1
					continue
				}
				tt := toks[j]
				if tt.kind == frontendTokPunct && tt.text == "," {
					j++
					break
				}
				if tt.kind == frontendTokPunct && (tt.text == ";" || tt.text == ")" || tt.text == "]" || tt.text == "}") {
					done = true
					break
				}
				if j > i+1 && tt.line > toks[j-1].line {
					done = true
					break
				}
				j++
			}
			if done {
				break
			}
		}
	}
}

// frontendTypeOnlyTokens marks tokens inside TypeScript-only declarations
// (interface blocks, type aliases, ambient declare statements). Parameter
// lists found inside these ranges are never runtime bindings and must not
// narrow or shadow runtime identifiers.
func frontendTypeOnlyTokens(toks []frontendTok, openMap map[int]int) []bool {
	mark := make([]bool, len(toks))
	markRange := func(a, b int) {
		if a < 0 {
			a = 0
		}
		if b > len(toks) {
			b = len(toks)
		}
		for k := a; k < b; k++ {
			mark[k] = true
		}
	}
	frontendMarkVariableAnnotationTypes(mark, toks, openMap)
	isMemberAccess := func(i int) bool {
		return i > 0 && toks[i-1].kind == frontendTokPunct && (toks[i-1].text == "." || toks[i-1].text == "?.")
	}
	n := len(toks)
	for i := 0; i < n; i++ {
		t := toks[i]
		if t.kind != frontendTokIdent {
			continue
		}
		switch t.text {
		case "interface":
			if isMemberAccess(i) || i+1 >= n || toks[i+1].kind != frontendTokIdent {
				continue
			}
			for j := i + 2; j < n; j++ {
				if toks[j].kind == frontendTokPunct && toks[j].text == ";" {
					break
				}
				if toks[j].kind == frontendTokPunct && toks[j].text == "{" {
					if c, ok := openMap[j]; ok {
						markRange(i, c+1)
					}
					break
				}
			}
		case "type":
			if isMemberAccess(i) || i+1 >= n || toks[i+1].kind != frontendTokIdent {
				continue
			}
			k := i + 2
			for k < n {
				tt := toks[k]
				if tt.kind == frontendTokPunct && tt.text == "=" {
					break
				}
				if tt.kind == frontendTokPunct && (tt.text == ";" || tt.text == "{") {
					k = -1
					break
				}
				if k > i+2 && tt.line > toks[k-1].line {
					k = -1
					break
				}
				k++
			}
			if k < 0 || k >= n {
				continue
			}
			j := k + 1
			for j < n {
				tt := toks[j]
				if j > k+1 && tt.line > toks[j-1].line && !frontendTokensContinueExpr(toks[j-1], tt) &&
					!(tt.kind == frontendTokPunct && (tt.text == "{" || tt.text == "|" || tt.text == "&")) {
					break
				}
				if tt.kind == frontendTokPunct && tt.text == ";" {
					j++
					break
				}
				if c, ok := openMap[j]; ok {
					j = c + 1
					continue
				}
				if tt.kind == frontendTokPunct && (tt.text == "}" || tt.text == ")" || tt.text == "]") {
					break
				}
				j++
			}
			markRange(i, j)
		case "declare":
			if isMemberAccess(i) || i+1 >= n || toks[i+1].kind != frontendTokIdent {
				continue
			}
			j := i + 1
			for j < n {
				tt := toks[j]
				if c, ok := openMap[j]; ok {
					j = c + 1
					continue
				}
				if tt.kind == frontendTokPunct && tt.text == ";" {
					j++
					break
				}
				if j > i+1 && tt.line > toks[j-1].line && !frontendTokensContinueExpr(toks[j-1], tt) {
					break
				}
				j++
			}
			markRange(i, j)
		}
	}
	return mark
}

// frontendParamListIsAbstract reports whether a method parameter list is
// preceded by an abstract/declare modifier rather than a runtime method name.
func frontendParamListIsAbstract(toks []frontendTok, open int) bool {
	seenName := false
	for i := open - 1; i >= 0 && open-1-i < 12; i-- {
		t := toks[i]
		if t.kind == frontendTokPunct {
			if t.text == "*" && !seenName {
				continue
			}
			break
		}
		if t.kind != frontendTokIdent {
			break
		}
		if (t.text == "abstract" || t.text == "declare") && seenName {
			return true
		}
		if t.text == "function" {
			return false
		}
		seenName = true
	}
	return false
}

// frontendArrowInsideTypeArgs reports whether the arrow parameter list is
// inside angle-bracket type arguments (Record<string, (...) => ...>,
// class extends/implements, generic call type arguments, etc.). The backward
// scan is intentionally conservative: false positives only widen the nil
// fallback.
func frontendArrowInsideTypeArgs(toks []frontendTok, open int, closeMap map[int]int) bool {
	depth := 0
	for i := open - 1; i >= 0; {
		t := toks[i]
		if t.kind == frontendTokPunct {
			switch t.text {
			case ">":
				depth++
				i--
				continue
			case "<":
				if depth > 0 {
					depth--
					i--
					continue
				}
				return true
			case "}", "]", ")":
				// Skip a completed type-argument group such as {a: T}, string[],
				// or (T) so earlier type arguments in the same <...> are found.
				if o, ok := closeMap[i]; ok && o >= 0 && o < i {
					i = o - 1
					continue
				}
				return false
			case ";", "{", "[":
				return false
			case ",", "(":
				i--
				continue
			}
			i--
			continue
		}
		if t.kind == frontendTokIdent {
			switch t.text {
			case "return", "const", "let", "var", "function", "class", "if", "else", "for", "while", "switch", "case", "catch", "export", "import", "default", "new", "throw", "yield", "await", "extends", "implements", "type", "interface":
				return false
			}
		}
		i--
	}
	return false
}

// frontendArrowParamListAmbiguous reports whether an arrow parameter list
// follows a token that can also start a type annotation or expression
// keyword. Such parameters still shadow outer bindings (nil choices) but do
// not narrow.
func frontendArrowParamListAmbiguous(toks []frontendTok, open int, closeMap map[int]int) bool {
	if open <= 0 {
		return false
	}
	prev := toks[open-1]
	if prev.kind == frontendTokPunct {
		switch prev.text {
		case ":", "<":
			return true
		case ",", "(", "=":
			if frontendArrowInsideTypeArgs(toks, open, closeMap) {
				return true
			}
		}
	}
	if prev.kind == frontendTokIdent && (frontendControlKeyword(prev.text) || prev.text == "extends") {
		return true
	}
	return false
}

// frontendMarkParamAndReturnTypes marks parameter annotation and return type
// tokens of a recognized runtime function/method/arrow as type-only, so
// function-type arrows nested in annotations are not mistaken for runtime
// parameter bindings.
func frontendMarkParamAndReturnTypes(typeOnly []bool, toks []frontendTok, openMap map[int]int, open, closeIdx int, arrow bool) {
	markRange := func(a, b int) {
		if a < 0 {
			a = 0
		}
		if b > len(typeOnly) {
			b = len(typeOnly)
		}
		for k := a; k < b; k++ {
			typeOnly[k] = true
		}
	}
	for _, seg := range frontendParamSegments(toks, openMap, open, closeIdx) {
		i := frontendSkipParamDecorators(toks, openMap, seg[0], seg[1])
		for i < seg[1] && toks[i].kind == frontendTokIdent {
			switch toks[i].text {
			case "public", "private", "protected", "readonly", "override":
				i++
				continue
			}
			break
		}
		if frontendPunctIs(toks, i, "...") {
			i++
		}
		if i < seg[1] && toks[i].kind == frontendTokPunct && (toks[i].text == "{" || toks[i].text == "[") {
			if c, ok := openMap[i]; ok && c < seg[1] {
				i = c + 1
			} else {
				continue
			}
		} else if i < seg[1] && toks[i].kind == frontendTokIdent {
			i++
		} else {
			continue
		}
		if frontendPunctIs(toks, i, "?") {
			i++
		}
		if i < seg[1] && frontendPunctIs(toks, i, ":") {
			start := i
			j := i + 1
			for j < seg[1] {
				if frontendPunctIs(toks, j, "=") {
					break
				}
				if c, ok := openMap[j]; ok {
					j = c + 1
					continue
				}
				j++
			}
			markRange(start, j)
		}
	}
	if closeIdx+1 >= len(toks) || !frontendPunctIs(toks, closeIdx+1, ":") {
		return
	}
	colon := closeIdx + 1
	if arrow {
		for k := colon + 1; k < len(toks); {
			if frontendPunctIs(toks, k, "=>") {
				markRange(colon, k)
				return
			}
			if toks[k].kind == frontendTokPunct && (toks[k].text == ";" || toks[k].text == "=" || toks[k].text == "," || toks[k].text == "{") {
				markRange(colon, k)
				return
			}
			if c, ok := openMap[k]; ok {
				k = c + 1
				continue
			}
			k++
		}
		return
	}
	if body, ok := frontendReturnTypeBodyOpen(toks, openMap, colon); ok {
		markRange(colon, body)
	}
}

// frontendParamPatternNames collects destructured binding names from a
// parameter segment (for example `{ period = "x" }`).
func frontendParamPatternNames(toks []frontendTok, openMap map[int]int, from, to int) []frontendTok {
	start := frontendSkipParamDecorators(toks, openMap, from, to)
	for j := start; j < to; j++ {
		t := toks[j]
		if t.kind == frontendTokPunct && (t.text == "{" || t.text == "[") {
			if c, ok := openMap[j]; ok && c <= to {
				return frontendCollectPatternNames(toks, openMap, j+1, c)
			}
			return nil
		}
		if t.kind == frontendTokPunct && t.text == "=" {
			return nil
		}
	}
	return nil
}

func frontendEnclosingParenOpen(toks []frontendTok, openMap map[int]int, idx int) int {
	best := -1
	for open, closeIdx := range openMap {
		if toks[open].kind == frontendTokPunct && toks[open].text == "(" && open < idx && idx <= closeIdx {
			if open > best {
				best = open
			}
		}
	}
	return best
}

// frontendForHeaderScopeEnd returns the loop scope end when idx is inside a
// `for (...)` header, so for-init let/const/var annotations do not leak into
// the rest of the enclosing block.
func frontendForHeaderScopeEnd(toks []frontendTok, openMap map[int]int, idx int) (int, bool) {
	open := frontendEnclosingParenOpen(toks, openMap, idx)
	if open < 0 {
		return 0, false
	}
	prev := open - 1
	if prev < 0 {
		return 0, false
	}
	isFor := toks[prev].kind == frontendTokIdent && toks[prev].text == "for"
	if !isFor && toks[prev].kind == frontendTokIdent && toks[prev].text == "await" && prev > 0 &&
		toks[prev-1].kind == frontendTokIdent && toks[prev-1].text == "for" {
		isFor = true
	}
	if !isFor {
		return 0, false
	}
	closeIdx, ok := openMap[open]
	if !ok {
		return 0, false
	}
	n := len(toks)
	k := closeIdx + 1
	if k < n && toks[k].kind == frontendTokPunct && toks[k].text == "{" {
		if c, ok := openMap[k]; ok {
			return toks[c].end, true
		}
		return 0, false
	}
	for k < n {
		if c, ok := openMap[k]; ok {
			k = c + 1
			continue
		}
		tt := toks[k]
		if tt.kind == frontendTokPunct && (tt.text == ";" || tt.text == ")" || tt.text == "]" || tt.text == "}") {
			return tt.start, true
		}
		if k > closeIdx+1 && tt.line > toks[k-1].line && !frontendTokensContinueExpr(toks[k-1], tt) {
			return tt.start, true
		}
		k++
	}
	return len(toks), true
}

func frontendParamSegments(toks []frontendTok, openMap map[int]int, open, closeIdx int) [][2]int {
	var segs [][2]int
	start := open + 1
	for i := open + 1; i < closeIdx; {
		if c, ok := openMap[i]; ok {
			i = c + 1
			continue
		}
		if toks[i].kind == frontendTokPunct && toks[i].text == "," {
			if start < i {
				segs = append(segs, [2]int{start, i})
			}
			start = i + 1
			i++
			continue
		}
		i++
	}
	if start < closeIdx {
		segs = append(segs, [2]int{start, closeIdx})
	}
	return segs
}

// frontendSkipParamDecorators skips parameter decorators such as
// `@Inject() private readonly period` before modifiers/name parsing.
func frontendSkipParamDecorators(toks []frontendTok, openMap map[int]int, i, to int) int {
	for i < to && frontendPunctIs(toks, i, "@") {
		i++
		if i < to && toks[i].kind == frontendTokIdent {
			i++
			for i+1 < to && frontendPunctIs(toks, i, ".") && toks[i+1].kind == frontendTokIdent {
				i += 2
			}
		}
		if i < to && frontendPunctIs(toks, i, "(") {
			if c, ok := openMap[i]; ok && c < to {
				i = c + 1
			}
		}
	}
	return i
}

// frontendParseTypedParam extracts one simple parameter's name and inline
// literal-union choices. Complex/destructuring params are ignored.
func frontendParseTypedParam(toks []frontendTok, openMap map[int]int, from, to int) (string, []string, bool) {
	i := frontendSkipParamDecorators(toks, openMap, from, to)
	for i < to && toks[i].kind == frontendTokIdent {
		switch toks[i].text {
		case "public", "private", "protected", "readonly", "override":
			i++
			continue
		}
		break
	}
	if frontendPunctIs(toks, i, "...") {
		i++
	}
	if i >= to || toks[i].kind != frontendTokIdent {
		return "", nil, false
	}
	name := toks[i].text
	i++
	optional := false
	if frontendPunctIs(toks, i, "?") {
		optional = true
		i++
	}
	var choices []string
	if frontendPunctIs(toks, i, ":") {
		i++
		annStart := i
		j := i
		for j < to {
			if toks[j].kind == frontendTokPunct && toks[j].text == "=" {
				break
			}
			if c, ok := openMap[j]; ok {
				j = c + 1
				continue
			}
			j++
		}
		if !optional {
			choices = frontendLiteralUnionChoices(toks, annStart, j)
		}
	}
	return name, choices, true
}

func (a *frontendDynamicAnalyzer) topLevelScope(pos, start, end int) (int, int, int) {
	for idx, sc := range a.vueScripts {
		if pos >= sc.start && pos < sc.end {
			if sc.setup {
				return start, end, idx + 1
			}
			return sc.start, sc.end, 0
		}
	}
	return start, end, 0
}

type frontendVueDirectiveScope struct {
	start int
	end   int
	names map[string]bool
}

// frontendVueTemplateDirectiveScopes collects v-for and slot directive locals
// together with the element-subtree byte range in which they shadow outer
// setup/script bindings. Default expressions inside destructuring patterns
// are evaluated in the outer scope and are not collected as local names.
func frontendVueTemplateDirectiveScopes(text string, exprs []frontendVueExprRange) []frontendVueDirectiveScope {
	var out []frontendVueDirectiveScope
	for _, r := range exprs {
		if r.start < 0 || r.end <= r.start || r.end > len(text) {
			continue
		}
		dir := strings.ToLower(strings.TrimSpace(r.directive))
		isFor := dir == "v-for" || strings.HasPrefix(dir, "v-for:") || strings.HasPrefix(dir, "v-for.")
		isSlot := strings.HasPrefix(dir, "#") || dir == "v-slot" ||
			strings.HasPrefix(dir, "v-slot:") || strings.HasPrefix(dir, "v-slot.")
		if !isFor && !isSlot {
			continue
		}
		names := frontendVueDirectiveLocalNames(text[r.start:r.end], isFor)
		if len(names) == 0 {
			continue
		}
		scopeStart, scopeEnd := r.scopeStart, r.scopeEnd
		if scopeStart < 0 || scopeEnd <= scopeStart || scopeEnd > len(text) {
			scopeStart, scopeEnd = r.start, r.end
		}
		out = append(out, frontendVueDirectiveScope{start: scopeStart, end: scopeEnd, names: names})
	}
	return out
}

func frontendVueDirectiveLocalNames(exprText string, isFor bool) map[string]bool {
	toks := frontendTokenize(exprText)
	if len(toks) == 0 {
		return nil
	}
	openMap, _ := frontendBracketMaps(toks)
	from, to := 0, len(toks)
	if isFor {
		stop := len(toks)
		for i := 0; i < len(toks); {
			if c, ok := openMap[i]; ok && c > i {
				i = c + 1
				continue
			}
			if toks[i].kind == frontendTokIdent && (toks[i].text == "in" || toks[i].text == "of") {
				stop = i
				break
			}
			i++
		}
		to = stop
	} else {
		for from < to && toks[from].kind == frontendTokPunct && toks[from].text == "(" {
			if c, ok := openMap[from]; ok && c == to-1 {
				from++
				to--
				continue
			}
			break
		}
		if from >= to {
			return nil
		}
		if toks[from].kind == frontendTokIdent {
			return map[string]bool{toks[from].text: true}
		}
		if toks[from].kind == frontendTokPunct && (toks[from].text == "{" || toks[from].text == "[") {
			c, ok := openMap[from]
			if !ok || c <= from || c >= to {
				return nil
			}
			from, to = from+1, c
		} else {
			return nil
		}
	}
	for from < to && toks[from].kind == frontendTokPunct && toks[from].text == "(" {
		if c, ok := openMap[from]; ok && c == to-1 {
			from++
			to--
			continue
		}
		break
	}
	if from >= to {
		return nil
	}
	names := map[string]bool{}
	for _, bound := range frontendCollectPatternNames(toks, openMap, from, to) {
		names[bound.text] = true
	}
	return names
}

func (a *frontendDynamicAnalyzer) posInVueScript(pos int) bool {
	for _, sc := range a.vueScripts {
		if pos >= sc.start && pos < sc.end {
			return true
		}
	}
	return false
}

// vueTemplateLocalChoices resolves declarations local to the Vue template
// expression containing usePos (arrow/function params, const/let/catch, ...).
// found is true when the expression locally declares ident, even without
// narrowable choices; the caller must then block outer setup-script
// narrowing.
func (a *frontendDynamicAnalyzer) vueTemplateLocalChoices(ident string, usePos int) (choices []string, found bool) {
	for _, r := range a.templateExprs {
		if usePos < r.start || usePos >= r.end || r.analyzer == nil {
			continue
		}
		local := r.analyzer
		local.ensureDecls()
		localPos := usePos - r.start
		bestSize := -1
		var best []string
		ambiguous := false
		foundName := false
		for _, d := range local.decls {
			if d.name != ident {
				continue
			}
			foundName = true
			if localPos < d.start || localPos >= d.end {
				continue
			}
			size := d.end - d.start
			if bestSize == -1 || size < bestSize {
				bestSize = size
				best = d.choices
				ambiguous = false
			} else if size == bestSize && !frontendSameChoices(best, d.choices) {
				ambiguous = true
			}
		}
		if bestSize >= 0 {
			if ambiguous || len(best) == 0 || len(best) > 16 {
				return nil, true
			}
			return best, true
		}
		if foundName {
			return nil, true
		}
		return nil, false
	}
	return nil, false
}

func frontendInnermostFunctionScope(scopes [][2]int, pos int) (int, int, bool) {
	bestStart, bestEnd, bestSize := 0, 0, -1
	for _, sc := range scopes {
		if pos < sc[0] || pos >= sc[1] {
			continue
		}
		size := sc[1] - sc[0]
		if bestSize < 0 || size < bestSize {
			bestStart, bestEnd, bestSize = sc[0], sc[1], size
		}
	}
	return bestStart, bestEnd, bestSize >= 0
}

// frontendNarrowedDecls collects inline literal-union parameters and variable
// annotations with lexical scope ranges. Unannotated or non-literal
// declarations are recorded with nil choices so inner shadowing blocks
// narrowing from an outer annotation.
func (a *frontendDynamicAnalyzer) ensureDecls() {
	if a.declsReady {
		return
	}
	a.declsReady = true
	source := a.context
	declSource := source
	if a.jsx || len(a.jsxRanges) > 0 {
		var scanRanges [][2]int
		if a.jsx {
			scanRanges = append(scanRanges, [2]int{0, len(source)})
		}
		scanRanges = append(scanRanges, a.jsxRanges...)
		declSource = frontendMaskJSXText(source, scanRanges)
	}
	toks := frontendTokenize(declSource)
	openMap, closeMap := frontendBracketMaps(toks)
	fallback := len(source)
	enclosingEnd := make([]int, len(toks))
	outerStart := make([]int, len(toks))
	outerEnd := make([]int, len(toks))
	atTopLevel := make([]bool, len(toks))
	var stack []int
	for i, t := range toks {
		enclosingEnd[i] = fallback
		outerStart[i] = 0
		outerEnd[i] = fallback
		atTopLevel[i] = len(stack) == 0
		if len(stack) > 0 {
			if c, ok := openMap[stack[len(stack)-1]]; ok {
				enclosingEnd[i] = toks[c].end
			}
			if c, ok := openMap[stack[0]]; ok {
				outerStart[i] = toks[stack[0]].start
				outerEnd[i] = toks[c].end
			}
		}
		if t.kind == frontendTokPunct && t.text == "{" {
			stack = append(stack, i)
		} else if t.kind == frontendTokPunct && t.text == "}" {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	typeOnly := frontendTypeOnlyTokens(toks, openMap)
	var functionScopes [][2]int
	// Function/method/arrow parameter declarations.
	for open := 0; open < len(toks); open++ {
		if !frontendPunctIs(toks, open, "(") {
			continue
		}
		if typeOnly[open] {
			continue
		}
		closeIdx, ok := openMap[open]
		if !ok {
			continue
		}
		isParam, arrow := frontendIsFunctionParamList(toks, openMap, open)
		if !isParam {
			continue
		}
		if !arrow && frontendParamListIsAbstract(toks, open) {
			continue
		}
		scopeEnd, ok := frontendFunctionScopeEnd(source, toks, openMap, closeIdx, arrow)
		if !ok || scopeEnd <= toks[open].start {
			continue
		}
		functionScopes = append(functionScopes, [2]int{toks[open].start, scopeEnd})
		frontendMarkParamAndReturnTypes(typeOnly, toks, openMap, open, closeIdx, arrow)
		choicesAllowed := true
		if arrow && frontendArrowParamListAmbiguous(toks, open, closeMap) {
			choicesAllowed = false
		}
		for _, seg := range frontendParamSegments(toks, openMap, open, closeIdx) {
			name, choices, ok := frontendParseTypedParam(toks, openMap, seg[0], seg[1])
			if ok {
				if !choicesAllowed {
					choices = nil
				}
				a.decls = append(a.decls, frontendTypeDecl{
					name:    name,
					choices: choices,
					start:   toks[open].start,
					end:     scopeEnd,
				})
				continue
			}
			for _, bound := range frontendParamPatternNames(toks, openMap, seg[0], seg[1]) {
				a.decls = append(a.decls, frontendTypeDecl{
					name:    bound.text,
					choices: nil,
					start:   toks[open].start,
					end:     scopeEnd,
				})
			}
		}
	}
	// Single-identifier arrow parameters without parentheses (`period => ...`).
	for i := 0; i+1 < len(toks); i++ {
		if toks[i].kind != frontendTokIdent || !frontendPunctIs(toks, i+1, "=>") || typeOnly[i] {
			continue
		}
		j := i + 2
		var scopeEnd int
		switch {
		case j >= len(toks):
			scopeEnd = len(source)
		case toks[j].kind == frontendTokPunct && toks[j].text == "{":
			c, ok := openMap[j]
			if !ok {
				continue
			}
			scopeEnd = toks[c].end
		default:
			scopeEnd = frontendArrowExpressionEnd(source, toks, openMap, j)
		}
		if scopeEnd <= toks[i].start {
			continue
		}
		functionScopes = append(functionScopes, [2]int{toks[i].start, scopeEnd})
		a.decls = append(a.decls, frontendTypeDecl{
			name:    toks[i].text,
			choices: nil,
			start:   toks[i].start,
			end:     scopeEnd,
		})
	}
	// catch bindings shadow outer identifiers within the catch block.
	for i := 0; i < len(toks); i++ {
		if toks[i].kind != frontendTokIdent || toks[i].text != "catch" {
			continue
		}
		if i > 0 && toks[i-1].kind == frontendTokPunct && (toks[i-1].text == "." || toks[i-1].text == "?.") {
			continue
		}
		j := i + 1
		if j >= len(toks) || !frontendPunctIs(toks, j, "(") {
			continue
		}
		closeIdx, ok := openMap[j]
		if !ok {
			continue
		}
		var boundNames []frontendTok
		if closeIdx > j+1 && toks[j+1].kind == frontendTokIdent {
			boundNames = append(boundNames, toks[j+1])
		} else if closeIdx > j+2 && (frontendPunctIs(toks, j+1, "{") || frontendPunctIs(toks, j+1, "[")) {
			if c, ok := openMap[j+1]; ok && c < closeIdx {
				boundNames = frontendCollectPatternNames(toks, openMap, j+2, c)
			}
		}
		if len(boundNames) == 0 {
			continue
		}
		k := closeIdx + 1
		if k >= len(toks) || !frontendPunctIs(toks, k, "{") {
			continue
		}
		bodyClose, ok := openMap[k]
		if !ok {
			continue
		}
		for _, bound := range boundNames {
			a.decls = append(a.decls, frontendTypeDecl{
				name:    bound.text,
				choices: nil,
				start:   toks[j].start,
				end:     toks[bodyClose].end,
			})
		}
	}
	// Function/class declaration names shadow outer identifiers in their
	// enclosing scope (conservatively block narrowing there).
	for i := 0; i < len(toks); i++ {
		if toks[i].kind != frontendTokIdent || typeOnly[i] {
			continue
		}
		if i > 0 && toks[i-1].kind == frontendTokPunct && (toks[i-1].text == "." || toks[i-1].text == "?.") {
			continue
		}
		nameIdx := -1
		switch toks[i].text {
		case "function":
			j := i + 1
			if frontendPunctIs(toks, j, "*") {
				j++
			}
			if j < len(toks) && toks[j].kind == frontendTokIdent {
				nameIdx = j
			}
		case "class":
			if i+1 < len(toks) && toks[i+1].kind == frontendTokIdent {
				nameIdx = i + 1
			}
		}
		if nameIdx < 0 {
			continue
		}
		declStart, declEnd := outerStart[i], outerEnd[i]
		setupRegion := 0
		if atTopLevel[i] {
			declStart, declEnd, setupRegion = a.topLevelScope(toks[i].start, declStart, declEnd)
		}
		a.decls = append(a.decls, frontendTypeDecl{
			name:           toks[nameIdx].text,
			choices:        nil,
			start:          declStart,
			end:            declEnd,
			vueSetupScript: setupRegion,
		})
	}
	// const/let/var inline annotations.
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.kind != frontendTokIdent || (t.text != "const" && t.text != "let" && t.text != "var" && t.text != "using") {
			continue
		}
		if typeOnly[i] {
			continue
		}
		if i > 0 && toks[i-1].kind == frontendTokPunct && (toks[i-1].text == "." || toks[i-1].text == "?.") {
			continue
		}
		scopeEnd := enclosingEnd[i]
		isVar := t.text == "var"
		varScopeStart := outerStart[i]
		if isVar {
			// var is function-scoped (including hoisting): use the innermost
			// enclosing function scope so nested vars shadow outer narrowable
			// declarations; fall back to the outermost brace range outside
			// recognized functions.
			if fs, fe, ok := frontendInnermostFunctionScope(functionScopes, toks[i].start); ok {
				varScopeStart, scopeEnd = fs, fe
			} else {
				scopeEnd = outerEnd[i]
			}
		} else if loopEnd, ok := frontendForHeaderScopeEnd(toks, openMap, i); ok {
			scopeEnd = loopEnd
		}
		j := i + 1
		for j < len(toks) {
			simpleDecl := false
			hasAnnotation := false
			declIndex := -1
			if toks[j].kind == frontendTokPunct && (toks[j].text == "{" || toks[j].text == "[") {
				end, ok := openMap[j]
				if !ok || end >= len(toks) || end < j {
					break
				}
				for _, bound := range frontendCollectPatternNames(toks, openMap, j+1, end) {
					nameStart := bound.start
					declEnd := scopeEnd
					setupRegion := 0
					if atTopLevel[i] {
						nameStart, declEnd, setupRegion = a.topLevelScope(toks[i].start, 0, scopeEnd)
					} else if isVar {
						nameStart = varScopeStart
					}
					a.decls = append(a.decls, frontendTypeDecl{
						name:           bound.text,
						choices:        nil,
						start:          nameStart,
						end:            declEnd,
						vueSetupScript: setupRegion,
					})
				}
				j = end + 1
			} else if toks[j].kind == frontendTokIdent {
				name := toks[j].text
				nameStart := toks[j].start
				declEnd := scopeEnd
				setupRegion := 0
				if atTopLevel[i] {
					// Top-level declarations are visible to closures and, in
					// Vue setup scripts, bindings referenced from the template
					// (normal <script> top-level bindings stay module-scoped,
					// and setup bindings do not leak into normal script blocks).
					nameStart, declEnd, setupRegion = a.topLevelScope(toks[i].start, 0, scopeEnd)
				} else if isVar {
					nameStart = varScopeStart
				}
				j++
				optional := false
				if frontendPunctIs(toks, j, "?") {
					optional = true
					j++
				}
				var choices []string
				if frontendPunctIs(toks, j, ":") {
					hasAnnotation = true
					j++
					annStart := j
					for j < len(toks) {
						tt := toks[j]
						if tt.kind == frontendTokPunct && (tt.text == "=" || tt.text == "," || tt.text == ";" || tt.text == "{" || tt.text == "}") {
							break
						}
						if j > annStart && tt.line > toks[j-1].line {
							prev := toks[j-1]
							if !(prev.kind == frontendTokPunct && prev.text == "|") && !(tt.kind == frontendTokPunct && tt.text == "|") {
								break
							}
						}
						if c, ok := openMap[j]; ok {
							j = c + 1
							continue
						}
						j++
					}
					if !optional {
						choices = frontendLiteralUnionChoices(toks, annStart, j)
					}
				}
				simpleDecl = true
				declIndex = len(a.decls)
				a.decls = append(a.decls, frontendTypeDecl{
					name:           name,
					choices:        choices,
					start:          nameStart,
					end:            declEnd,
					vueSetupScript: setupRegion,
				})
			} else {
				break
			}
			// Unannotated `const name = "literal"` and literal-only ternary
			// initializers are runtime constants and safely narrow like inline
			// literal-union annotations. let/var can be reassigned and stay
			// wildcard (unless explicitly annotated), as do complex initializers.
			initializerStart := -1
			if simpleDecl && t.text == "const" && !hasAnnotation && frontendPunctIs(toks, j, "=") {
				initializerStart = j + 1
			}
			initializerEnd := -1
			// Skip initializer up to the next declarator or end of statement.
			done := false
			for j < len(toks) {
				if c, ok := openMap[j]; ok {
					j = c + 1
					continue
				}
				tt := toks[j]
				if tt.kind == frontendTokPunct && tt.text == "," {
					if initializerStart >= 0 && initializerEnd < 0 {
						initializerEnd = j
					}
					j++
					break
				}
				if tt.kind == frontendTokPunct && (tt.text == ";" || tt.text == ")" || tt.text == "]" || tt.text == "}") {
					if initializerStart >= 0 && initializerEnd < 0 {
						initializerEnd = j
					}
					done = true
					break
				}
				if j > i+1 && tt.line > toks[j-1].line {
					if initializerStart >= 0 && initializerEnd < 0 {
						initializerEnd = j
					}
					done = true
					break
				}
				j++
			}
			if initializerStart >= 0 {
				if initializerEnd < 0 {
					initializerEnd = j
				}
				if declIndex >= 0 && initializerEnd > initializerStart {
					if choices := frontendParseLiteralExpr(toks, openMap, initializerStart, initializerEnd-1); len(choices) > 0 {
						a.decls[declIndex].choices = choices
					}
				}
			}
			if done {
				break
			}
		}
	}
}

// frontendCollectPatternNames collects simple bound identifiers from a
// destructuring pattern (conservatively returning nil choices so an inner
// destructuring shadow blocks outer literal-union narrowing).
func frontendCollectPatternNames(toks []frontendTok, openMap map[int]int, from, to int) []frontendTok {
	var out []frontendTok
	if to > len(toks) {
		to = len(toks)
	}
	for i := from; i < to; {
		t := toks[i]
		if t.kind == frontendTokPunct {
			switch t.text {
			case "...":
				i++
				continue
			case "{", "[":
				if c, ok := openMap[i]; ok && c < to {
					if t.text == "[" && c+1 < to && toks[c+1].kind == frontendTokPunct && toks[c+1].text == ":" {
						// Computed object-pattern key `{ [expr]: binding }`: the
						// bracket expression is a key, not a bound local.
						i = c + 2
						continue
					}
					out = append(out, frontendCollectPatternNames(toks, openMap, i+1, c)...)
					i = c + 1
					continue
				}
			case ":":
				i++
				continue
			case "=":
				i++
				for i < to {
					if c, ok := openMap[i]; ok && c < to {
						i = c + 1
						continue
					}
					if toks[i].kind == frontendTokPunct && toks[i].text == "," {
						break
					}
					i++
				}
				continue
			}
			i++
			continue
		}
		if t.kind == frontendTokIdent {
			if i+1 < to && toks[i+1].kind == frontendTokPunct && toks[i+1].text == ":" {
				i++
				continue
			}
			out = append(out, t)
		}
		i++
	}
	return out
}

func frontendSameChoices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (a *frontendDynamicAnalyzer) declaredLiteralChoices(ident string, usePos int) []string {
	if len(a.templateExprs) > 0 {
		if choices, handled := a.vueTemplateLocalChoices(ident, usePos); handled {
			return choices
		}
	}
	if len(a.templateDirectiveScopes) > 0 && !a.posInVueScript(usePos) {
		for _, sc := range a.templateDirectiveScopes {
			if usePos >= sc.start && usePos < sc.end && sc.names[ident] {
				return nil
			}
		}
	}
	a.ensureDecls()
	bestSize := -1
	var best []string
	ambiguous := false
	for _, d := range a.decls {
		if d.name != ident || usePos < d.start || usePos >= d.end {
			continue
		}
		if d.vueSetupScript > 0 {
			visible := true
			for si, sc := range a.vueScripts {
				if usePos >= sc.start && usePos < sc.end {
					visible = si+1 == d.vueSetupScript
					break
				}
			}
			if !visible {
				continue
			}
		}
		size := d.end - d.start
		if bestSize == -1 || size < bestSize {
			bestSize = size
			best = d.choices
			ambiguous = false
		} else if size == bestSize && !frontendSameChoices(best, d.choices) {
			ambiguous = true
		}
	}
	if ambiguous || len(best) == 0 || len(best) > 16 {
		return nil
	}
	return best
}

// frontendValidTypeAssertionSuffix conservatively validates the type tokens
// after a top-level `as`/`satisfies` assertion. It accepts type names/unions,
// string/numeric literal types, bracket/paren/brace type groups, and generic
// angle-bracket arguments (including conditional types inside generics). Any
// top-level runtime operator/comma/conditional token after the assertion means
// the asserted value is only part of a larger runtime expression (for example
// `"week" as any ? "month" : "year"` or `("week" as const, "month")`), so the
// assertion must not be stripped for narrowing.
func frontendValidTypeAssertionSuffix(toks []frontendTok, openMap map[int]int, from, to int) bool {
	if from > to {
		return false
	}
	angleDepth := 0
	sawExtends := false
	for i := from; i <= to; {
		if c, ok := openMap[i]; ok && c <= to {
			i = c + 1
			continue
		}
		t := toks[i]
		if t.kind == frontendTokPunct {
			switch t.text {
			case "<":
				if i == from {
					return false
				}
				prev := toks[i-1]
				if prev.kind != frontendTokIdent && prev.text != ">" && prev.text != ")" && prev.text != "]" {
					return false
				}
				angleDepth++
				i++
				continue
			case ">":
				if angleDepth == 0 {
					return false
				}
				angleDepth--
				i++
				continue
			case ">>>":
				if angleDepth < 3 {
					return false
				}
				angleDepth -= 3
				i++
				continue
			case ",":
				if angleDepth == 0 {
					return false
				}
				i++
				continue
			case "|", "&", ".", "=>", "...":
				i++
				continue
			case "?", ":":
				if angleDepth == 0 && !sawExtends {
					return false
				}
				i++
				continue
			}
			return false
		}
		if t.kind == frontendTokIdent {
			switch t.text {
			case "extends":
				if angleDepth == 0 {
					sawExtends = true
				}
			case "in", "instanceof", "as", "satisfies":
				return false
			}
			i++
			continue
		}
		if t.kind == frontendTokString {
			i++
			continue
		}
		if t.kind == frontendTokOther {
			if t.text == "" || t.text == "`" || t.text == "regex" {
				return false
			}
			hasDigit := false
			for _, r := range t.text {
				if r >= '0' && r <= '9' {
					hasDigit = true
					continue
				}
				if (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') || r == '.' || r == 'x' || r == 'X' || r == '_' {
					continue
				}
				return false
			}
			if !hasDigit {
				return false
			}
			i++
			continue
		}
		return false
	}
	return angleDepth == 0
}

// frontendStripTopLevelTypeAssertion removes trailing top-level `as`/`satisfies`
// clauses from an initializer expression (for example `"week" as "week" |
// "month"` or `"week" satisfies string`). Type assertions do not change the
// runtime value, so the literal-only left side remains narrowable. Scanning
// stops at an earlier top-level ternary `?` so branch assertions are stripped
// recursively by the branch parser, and the type suffix must be a valid
// assertion suffix (no trailing runtime comma/conditional/operator).
func frontendTopLevelAssertionCut(toks []frontendTok, openMap map[int]int, lo, hi int) (int, bool) {
	var assertions []int
	for i := lo; i <= hi; {
		if c, ok := openMap[i]; ok && c <= hi {
			i = c + 1
			continue
		}
		t := toks[i]
		if t.kind == frontendTokPunct && t.text == "?" && len(assertions) == 0 {
			// A runtime conditional before any assertion is handled by the
			// ternary parser, not by assertion stripping.
			return 0, false
		}
		if t.kind == frontendTokIdent && (t.text == "as" || t.text == "satisfies") {
			assertions = append(assertions, i)
		}
		i++
	}
	if len(assertions) == 0 {
		return 0, false
	}
	for k, idx := range assertions {
		end := hi
		if k+1 < len(assertions) {
			end = assertions[k+1] - 1
		}
		if !frontendValidTypeAssertionSuffix(toks, openMap, idx+1, end) {
			return 0, false
		}
	}
	return assertions[0], true
}

func frontendStripTopLevelTypeAssertion(toks []frontendTok, openMap map[int]int, lo, hi int) (int, int, bool) {
	cut, ok := frontendTopLevelAssertionCut(toks, openMap, lo, hi)
	if !ok || cut <= lo {
		return lo, hi, false
	}
	return lo, cut - 1, true
}

func frontendStaticConditionTruthiness(toks []frontendTok, openMap map[int]int, lo, hi int) (bool, bool) {
	for {
		if lo > hi {
			return false, false
		}
		if nlo, nhi, ok := frontendStripTopLevelTypeAssertion(toks, openMap, lo, hi); ok {
			lo, hi = nlo, nhi
			continue
		}
		nlo, nhi := frontendStripOuterParens(toks, openMap, lo, hi)
		if nlo != lo || nhi != hi {
			lo, hi = nlo, nhi
			continue
		}
		break
	}
	if lo != hi {
		return false, false
	}
	t := toks[lo]
	if t.kind == frontendTokString {
		return t.text != "", true
	}
	if t.kind == frontendTokIdent {
		switch t.text {
		case "true":
			return true, true
		case "false", "null", "undefined":
			return false, true
		}
	}
	if t.kind == frontendTokOther && t.text != "`" && t.text != "regex" && len(t.text) > 0 {
		if t.text[0] >= '0' && t.text[0] <= '9' {
			return frontendNumericLiteralTruthy(t.text)
		}
	}
	return false, false
}

func frontendNumericLiteralTruthy(raw string) (bool, bool) {
	s := strings.ReplaceAll(raw, "_", "")
	s = strings.TrimSuffix(s, "n") // BigInt literal suffix if present
	if s == "" {
		return false, false
	}
	if v, err := strconv.ParseInt(s, 0, 64); err == nil {
		return v != 0, true
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		return v != 0, true
	} else if v != 0 {
		// Overflow/underflow ranges still tell truthiness when nonzero.
		return true, true
	}
	return false, false
}

func frontendFindTopLevelQuestion(toks []frontendTok, openMap map[int]int, lo, hi int) int {
	angleDepth := 0
	inTypeAssertion := false
	for i := lo; i <= hi; {
		if c, ok := openMap[i]; ok && c <= hi {
			i = c + 1
			continue
		}
		t := toks[i]
		if t.kind == frontendTokIdent && (t.text == "as" || t.text == "satisfies") {
			inTypeAssertion = true
			angleDepth = 0
			i++
			continue
		}
		if t.kind == frontendTokPunct {
			if inTypeAssertion {
				switch t.text {
				case "<":
					if angleDepth > 0 {
						angleDepth++
						i++
						continue
					}
					if i > lo {
						prev := toks[i-1]
						if prev.kind == frontendTokIdent || prev.text == ">" || prev.text == ")" || prev.text == "]" {
							angleDepth++
							i++
							continue
						}
					}
				case ">":
					if angleDepth > 0 {
						angleDepth--
						i++
						continue
					}
				case ">>>":
					if angleDepth >= 3 {
						angleDepth -= 3
						i++
						continue
					}
				case "?":
					if angleDepth == 0 {
						return i
					}
					i++
					continue
				case ":":
					if angleDepth > 0 {
						i++
						continue
					}
				case "+", "-", "*", "/", "%", "&&", "||", "??", "=", "==", "===", "!=", "!==", "<=", ">=", ",", ";", "!", "~", "^":
					if angleDepth == 0 {
						inTypeAssertion = false
					}
				}
				if angleDepth > 0 {
					i++
					continue
				}
			}
			if t.text == "?" {
				return i
			}
		}
		i++
	}
	return -1
}

func frontendParseLiteralExpr(toks []frontendTok, openMap map[int]int, lo, hi int) []string {
	for {
		if lo > hi {
			return nil
		}
		if nlo, nhi, ok := frontendStripTopLevelTypeAssertion(toks, openMap, lo, hi); ok {
			lo, hi = nlo, nhi
			continue
		}
		nlo, nhi := frontendStripOuterParens(toks, openMap, lo, hi)
		if nlo != lo || nhi != hi {
			lo, hi = nlo, nhi
			continue
		}
		break
	}
	if lo > hi {
		return nil
	}
	lastComma := -1
	for i := lo; i <= hi; {
		if c, ok := openMap[i]; ok && c <= hi {
			i = c + 1
			continue
		}
		if toks[i].kind == frontendTokPunct && toks[i].text == "," {
			lastComma = i
		}
		i++
	}
	if lastComma >= 0 && lastComma < hi {
		return frontendParseLiteralExpr(toks, openMap, lastComma+1, hi)
	}
	if lo == hi {
		if toks[lo].kind == frontendTokString && toks[lo].text != "" {
			return []string{toks[lo].text}
		}
		return nil
	}
	q := frontendFindTopLevelQuestion(toks, openMap, lo, hi)
	if q <= lo || q >= hi {
		return nil
	}
	nested := 0
	colon := -1
	for i := q + 1; i <= hi; {
		if c, ok := openMap[i]; ok && c <= hi {
			i = c + 1
			continue
		}
		if toks[i].kind == frontendTokPunct {
			if toks[i].text == "?" {
				nested++
			} else if toks[i].text == ":" {
				if nested == 0 {
					colon = i
					break
				}
				nested--
			}
		}
		i++
	}
	if colon <= q+1 || colon >= hi {
		return nil
	}
	if q > lo {
		if truthy, known := frontendStaticConditionTruthiness(toks, openMap, lo, q-1); known {
			if truthy {
				return frontendParseLiteralExpr(toks, openMap, q+1, colon-1)
			}
			return frontendParseLiteralExpr(toks, openMap, colon+1, hi)
		}
	}
	left := frontendParseLiteralExpr(toks, openMap, q+1, colon-1)
	if len(left) == 0 {
		return nil
	}
	right := frontendParseLiteralExpr(toks, openMap, colon+1, hi)
	if len(right) == 0 {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, choice := range append(left, right...) {
		if choice == "" || seen[choice] {
			continue
		}
		seen[choice] = true
		out = append(out, choice)
		if len(out) > 16 {
			return nil
		}
	}
	return out
}

func frontendTernaryLiteralChoices(expr string) []string {
	expr = strings.TrimSpace(expr)
	if expr == "" || !strings.Contains(expr, "?") {
		return nil
	}
	toks := frontendTokenize(expr)
	if len(toks) == 0 {
		return nil
	}
	openMap, _ := frontendBracketMaps(toks)
	return frontendParseLiteralExpr(toks, openMap, 0, len(toks)-1)
}

func frontendSimpleIdentifier(expr string) bool {
	if expr == "" || !frontendIsIdentStart(expr[0]) {
		return false
	}
	for i := 1; i < len(expr); i++ {
		if !frontendIsIdentByte(expr[i]) {
			return false
		}
	}
	return true
}

// narrowedChoices narrows an interpolation/operand expression to literal key
// choices. It returns nil (wildcard) unless the expression is a simple
// identifier with an inline literal-union annotation in scope or a
// literal-only ternary.
func (a *frontendDynamicAnalyzer) narrowedChoices(expr string, usePos int) []string {
	if a == nil {
		return nil
	}
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil
	}
	// Strip balanced outer parentheses around the whole expression.
	for {
		toks := frontendTokenize(expr)
		if len(toks) < 2 {
			break
		}
		openMap, _ := frontendBracketMaps(toks)
		if toks[0].kind != frontendTokPunct || toks[0].text != "(" {
			break
		}
		if c, ok := openMap[0]; !ok || c != len(toks)-1 {
			break
		}
		inner := strings.TrimSpace(expr[toks[0].end:toks[len(toks)-1].start])
		if inner == "" {
			break
		}
		expr = inner
	}
	if frontendSimpleIdentifier(expr) {
		return a.declaredLiteralChoices(expr, usePos)
	}
	if strings.Contains(expr, "?") && strings.Contains(expr, ":") {
		return frontendTernaryLiteralChoices(expr)
	}
	return nil
}
