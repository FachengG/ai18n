// Package js implements the parser-backed rules for JavaScript, TypeScript,
// JSX/TSX and Vue SFC language-switching copy detection.
package js

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/FachengG/ai18n/internal/scan"
	"github.com/FachengG/ai18n/internal/scan/jsparse"
	"github.com/FachengG/ai18n/internal/scan/text"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/ast"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/js_ast"
)

type boundValue struct {
	expr     js_ast.Expr
	assigned bool
}

type analyzer struct {
	rel        string
	fullText   string
	unitText   string
	unit       *jsparse.Unit
	mapFull    func(local int) int
	lineStarts []int

	bindings       map[ast.Ref][]boundValue
	declBindings   map[ast.Ref]js_ast.Expr
	memberInits    map[string][]boundValue
	inFunctionBody int
	subjectState   map[ast.Ref]uint8

	findings []scan.Finding
	seen     map[string]bool
	mapSeen  map[string]bool

	// vueCopyKind is set for parsed Vue template expression units whose
	// rendered result is copy-like (jsx_text for mustaches, jsx_attribute for
	// copy-like bound attributes).
	vueCopyKind string
	settings    scanSettings
}

func newAnalyzer(rel, fullText string, unit *jsparse.Unit, mapFull func(int) int) *analyzer {
	a := &analyzer{
		rel:          rel,
		fullText:     fullText,
		unitText:     unit.Text,
		unit:         unit,
		mapFull:      mapFull,
		bindings:     map[ast.Ref][]boundValue{},
		declBindings: map[ast.Ref]js_ast.Expr{},
		memberInits:  map[string][]boundValue{},
		subjectState: map[ast.Ref]uint8{},
		seen:         map[string]bool{},
		mapSeen:      map[string]bool{},
		settings:     resolveScanSettings(ScanOptions{}),
	}
	a.lineStarts = append(a.lineStarts, 0)
	for i := 0; i < len(fullText); i++ {
		if fullText[i] == '\n' {
			a.lineStarts = append(a.lineStarts, i+1)
		}
	}
	return a
}

// ScanFile scans one JS/JSX/TS/TSX/Vue source file and returns raw findings
// (no ignore/allowlist filtering; the caller applies project filters).
func ScanFile(rel, ext, src string) ([]scan.Finding, error) {
	return ScanFileWithOptions(rel, ext, src, ScanOptions{})
}

// ScanFileWithOptions is ScanFile with project extension vocabulary options.
func ScanFileWithOptions(rel, ext, src string, opts ScanOptions) ([]scan.Finding, error) {
	settings := resolveScanSettings(opts)
	ext = strings.ToLower(ext)
	if ext == ".vue" {
		return scanVueFile(rel, src, settings)
	}
	lang, ok := jsparse.LangForExt(ext)
	if !ok {
		return nil, nil
	}
	unit, err := parseWithFallback(rel, src, lang, ext)
	if err != nil {
		return []scan.Finding{parseErrorFinding(rel, src, lineStartsFor(src), 0, err)}, nil
	}
	a := newAnalyzer(rel, src, unit, func(local int) int { return local })
	a.settings = settings
	a.run()
	return a.findings, nil
}

// candidateLangs lists parser grammars to try for a file extension. Trying
// JS/JSX/TS/TSX variants recovers common real-world cases such as TS syntax
// inside .js files or JSX in .jsx without a silent whole-file drop.
func candidateLangs(ext string, primary jsparse.Lang) []jsparse.Lang {
	ext = strings.ToLower(ext)
	var out []jsparse.Lang
	add := func(l jsparse.Lang) {
		for _, existing := range out {
			if existing == l {
				return
			}
		}
		out = append(out, l)
	}
	add(primary)
	switch ext {
	case ".jsx":
		add(jsparse.LangTSX)
		add(jsparse.LangTS)
		add(jsparse.LangJS)
	case ".ts", ".mts", ".cts":
		add(jsparse.LangTSX)
		add(jsparse.LangJSX)
		add(jsparse.LangJS)
	case ".tsx":
		add(jsparse.LangTS)
		add(jsparse.LangJSX)
		add(jsparse.LangJS)
	default:
		add(jsparse.LangJSX)
		add(jsparse.LangTS)
		add(jsparse.LangTSX)
	}
	return out
}

func parseErrorFirstOffset(err error) int {
	var pe *jsparse.ParseError
	if errors.As(err, &pe) && len(pe.Messages) > 0 {
		return pe.Messages[0].Offset
	}
	return -1
}

// parseWithFallback tries the grammar cascade and, when every grammar fails,
// returns the error that got furthest into the source (ties prefer the earlier,
// more specific grammar). This avoids reporting a plain-JS parser error at a
// valid TypeScript annotation or JSX construct in a .ts/.tsx/.jsx file.
func parseWithFallback(path, text string, primary jsparse.Lang, ext string) (*jsparse.Unit, error) {
	var bestErr error
	bestOffset := -1
	for _, lang := range candidateLangs(ext, primary) {
		unit, err := jsparse.Parse(path, text, lang)
		if err == nil {
			return unit, nil
		}
		offset := parseErrorFirstOffset(err)
		if bestErr == nil || offset > bestOffset {
			bestErr = err
			bestOffset = offset
		}
	}
	return nil, bestErr
}

type offsetMapError struct {
	err       error
	mapOffset func(int) int
}

func (e *offsetMapError) Error() string { return e.err.Error() }
func (e *offsetMapError) Unwrap() error { return e.err }

func wrapOffsetMap(err error, fn func(int) int) error {
	if err == nil {
		return nil
	}
	return &offsetMapError{err: err, mapOffset: fn}
}

func clampOffset(offset, max int) int {
	if offset < 0 {
		return 0
	}
	if offset > max {
		return max
	}
	return offset
}

func lineStartsFor(src string) []int {
	starts := []int{0}
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

func parseErrorFinding(rel, src string, lineStarts []int, defaultOffset int, err error) scan.Finding {
	offset := clampOffset(defaultOffset, len(src))
	mapOffset := func(o int) int { return clampOffset(o, len(src)) }
	var mapped *offsetMapError
	hasMapped := false
	if errors.As(err, &mapped) && mapped.mapOffset != nil {
		mapOffset = mapped.mapOffset
		hasMapped = true
	}
	detail := ""
	var pe *jsparse.ParseError
	if errors.As(err, &pe) {
		parts := make([]string, 0, len(pe.Messages))
		for _, pm := range pe.Messages {
			off := clampOffset(mapOffset(pm.Offset), len(src))
			line := lineFromStarts(lineStarts, off)
			col := utf8.RuneCountInString(src[lineStarts[line-1]:off]) + 1
			if col < 1 {
				col = 1
			}
			parts = append(parts, fmt.Sprintf("%s (%d:%d)", pm.Text, line, col))
		}
		if len(pe.Messages) > 0 {
			offset = clampOffset(mapOffset(pe.Messages[0].Offset), len(src))
		}
		if len(parts) > 0 {
			detail = rel + ": " + strings.Join(parts, "; ")
		}
	} else if err != nil {
		if hasMapped {
			offset = clampOffset(defaultOffset, len(src))
		}
		detail = err.Error()
	}
	msg := "could not parse source; JS/TS/Vue copy rules were not evaluated for this unit"
	if detail != "" {
		msg += ": " + detail
	}
	return scan.Finding{
		Severity:   "warning",
		File:       rel,
		Line:       lineFromStarts(lineStarts, offset),
		StartByte:  offset,
		EndByte:    offset,
		Kind:       scan.KindJSParseError,
		Text:       "",
		Message:    msg,
		Suggestion: "fix the syntax error or exclude this file from scanning (ignore/scan_dirs) if it is intentionally non-standard",
	}
}
func scanVueFile(rel, src string, settings scanSettings) ([]scan.Finding, error) {
	sfc := jsparse.SplitVue(src)
	var out []scan.Finding
	addFindings := func(fs []scan.Finding) { out = append(out, fs...) }

	lineStarts := lineStartsFor(src)
	for _, script := range sfc.Scripts {
		unit, err := parseWithFallback(rel, script.Content, script.Lang, vueScriptExt(script.Lang))
		if err != nil {
			base, contentLen := script.Start, len(script.Content)
			mapped := wrapOffsetMap(err, func(o int) int {
				return base + clampOffset(o, contentLen)
			})
			out = append(out, parseErrorFinding(rel, src, lineStarts, base, mapped))
			continue
		}
		base := script.Start
		a := newAnalyzer(rel, src, unit, func(local int) int { return base + local })
		a.settings = settings
		a.run()
		addFindings(a.findings)
	}
	for _, expr := range sfc.Exprs {
		if expr.CodeSample {
			// <pre>/<code> samples: keep copy findings skipped; frontend
			// usage scanning still counts executable calls in these exprs.
			continue
		}
		units, err := parseVueExprUnits(rel, expr, settings.vueCopyAttrs)
		if err != nil {
			out = append(out, parseErrorFinding(rel, src, lineStarts, expr.Start, err))
			continue
		}
		for _, parsed := range units {
			a := newAnalyzer(rel, src, parsed.unit, parsed.mapFull)
			a.settings = settings
			a.vueCopyKind = parsed.copyKind
			a.run()
			addFindings(a.findings)
		}
	}
	for _, te := range sfc.TemplateErrors {
		if te.CodeSample {
			continue
		}
		pe := &jsparse.ParseError{
			Path:     rel,
			Messages: []jsparse.ParseMessage{{Text: te.Message, Offset: te.Start}},
		}
		out = append(out, parseErrorFinding(rel, src, lineStarts, te.Start, pe))
	}
	addFindings(scanVueTemplateGeneric(rel, src, sfc, settings))
	sortFindings(out)
	return out, nil
}

func vueScriptExt(lang jsparse.Lang) string {
	switch lang {
	case jsparse.LangTS:
		return ".ts"
	case jsparse.LangTSX:
		return ".tsx"
	case jsparse.LangJSX:
		return ".jsx"
	default:
		return ".js"
	}
}

func vueDirectiveAllowsStatements(directive string) bool {
	d := strings.ToLower(strings.TrimSpace(directive))
	return strings.HasPrefix(d, "@") || strings.HasPrefix(d, "v-on:")
}

func vueDirectiveIsSlot(directive string) bool {
	d := strings.ToLower(strings.TrimSpace(directive))
	return strings.HasPrefix(d, "#") || d == "v-slot" || strings.HasPrefix(d, "v-slot:") || strings.HasPrefix(d, "v-slot.")
}

func vueDirectiveIsVFor(directive string) bool {
	d := strings.ToLower(strings.TrimSpace(directive))
	return d == "v-for" || strings.HasPrefix(d, "v-for:") || strings.HasPrefix(d, "v-for.")
}

func trimOuterParens(s string) (string, int) {
	start, end := 0, len(s)
	for start < end && isSpace(s[start]) {
		start++
	}
	for end > start && isSpace(s[end-1]) {
		end--
	}
	inner := s[start:end]
	if len(inner) >= 2 && inner[0] == '(' && inner[len(inner)-1] == ')' {
		// Make sure the opening paren matches the final one.
		depth := 0
		matched := true
		for i := 0; i < len(inner); i++ {
			c := inner[i]
			if c == '\'' || c == '"' || c == '`' {
				quote := c
				i++
				for i < len(inner) {
					if inner[i] == '\\' {
						i += 2
						continue
					}
					if inner[i] == quote {
						break
					}
					i++
				}
				continue
			}
			switch c {
			case '(', '[', '{':
				depth++
			case ')', ']', '}':
				depth--
				if depth == 0 && i != len(inner)-1 {
					matched = false
				}
			}
			if depth < 0 {
				matched = false
				break
			}
		}
		if matched && depth == 0 {
			return inner[1 : len(inner)-1], start + 1
		}
	}
	return inner, start
}

// splitVueVForExpr splits a Vue v-for value into the alias pattern and the
// iterable expression at the top-level " in " / " of " keyword.
func splitVueVForExpr(expr string) (ls, le, rs, re int, ok bool) {
	n := len(expr)
	depth := 0
	for i := 0; i < n; {
		c := expr[i]
		switch c {
		case '\'', '"', '`':
			quote := c
			i++
			for i < n {
				if expr[i] == '\\' {
					i += 2
					continue
				}
				if expr[i] == quote {
					i++
					break
				}
				i++
			}
			continue
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		}
		if depth == 0 && (c == 'i' || c == 'o') && (i == 0 || isSpace(expr[i-1])) {
			j := i
			for j < n && ((expr[j] >= 'a' && expr[j] <= 'z') || (expr[j] >= 'A' && expr[j] <= 'Z')) {
				j++
			}
			word := expr[i:j]
			if (word == "in" || word == "of") && j < n && isSpace(expr[j]) {
				lhs := strings.TrimRight(expr[:i], " \t\n\r\f")
				ls, le = 0, len(lhs)
				rhsStart := j
				for rhsStart < n && isSpace(expr[rhsStart]) {
					rhsStart++
				}
				rhsEnd := n
				for rhsEnd > rhsStart && isSpace(expr[rhsEnd-1]) {
					rhsEnd--
				}
				if le > 0 && rhsEnd > rhsStart {
					return ls, le, rhsStart, rhsEnd, true
				}
			}
		}
		i++
	}
	return 0, 0, 0, 0, false
}

type vueExprUnit struct {
	unit     *jsparse.Unit
	mapFull  func(int) int
	copyKind string
}

func parseVueVForExpr(rel string, expr jsparse.VueTemplateExpr) ([]vueExprUnit, error) {
	ls, le, rs, re, ok := splitVueVForExpr(expr.Expr)
	if !ok {
		return nil, nil
	}
	lhs := expr.Expr[ls:le]
	rhs := expr.Expr[rs:re]
	pattern, patternOffset := trimOuterParens(lhs)
	patternPrefix := "function __ai18n_vfor("
	patternWrapper := patternPrefix + pattern + ") { return []; }"
	patternUnit, err := jsparse.Parse(rel, patternWrapper, jsparse.LangTS)
	if err != nil {
		prefixLen := len(patternPrefix)
		mapped := wrapOffsetMap(err, func(o int) int {
			return expr.Start + patternOffset + clampOffset(o-prefixLen, len(pattern))
		})
		return nil, mapped
	}
	prefix := "const __ai18n_expr = ("
	wrapper := prefix + rhs + ");"
	rhsUnit, err := jsparse.Parse(rel, wrapper, jsparse.LangTS)
	if err != nil {
		prefixLen := len(prefix)
		mapped := wrapOffsetMap(err, func(o int) int {
			return expr.Start + rs + clampOffset(o-prefixLen, len(rhs))
		})
		return nil, mapped
	}
	patternPrefixLen := len(patternPrefix)
	rhsPrefixLen := len(prefix)
	patternStart := expr.Start + patternOffset
	rhsStart := expr.Start + rs
	return []vueExprUnit{
		{
			unit: patternUnit,
			mapFull: func(local int) int {
				return patternStart + (local - patternPrefixLen)
			},
		},
		{
			unit: rhsUnit,
			mapFull: func(local int) int {
				return rhsStart + (local - rhsPrefixLen)
			},
		},
	}, nil
}

func parseVueExprUnits(rel string, expr jsparse.VueTemplateExpr, vueCopyAttrs map[string]bool) ([]vueExprUnit, error) {
	if vueDirectiveIsVFor(expr.Directive) {
		units, err := parseVueVForExpr(rel, expr)
		if err != nil {
			return nil, err
		}
		if units != nil {
			return units, nil
		}
		// Malformed v-for without a top-level in/of delimiter: fall through to
		// the regular expression parser for a clear error.
	}
	exprStart, exprLen := expr.Start, len(expr.Expr)
	mapOffset := func(prefixLen int) func(int) int {
		return func(o int) int {
			return exprStart + clampOffset(o-prefixLen, exprLen)
		}
	}
	prefix := "const __ai18n_expr = ("
	wrapper := prefix + expr.Expr + ");"
	unit, err := jsparse.Parse(rel, wrapper, jsparse.LangTS)
	if err == nil {
		plen := len(prefix)
		return []vueExprUnit{{unit: unit, mapFull: func(local int) int { return exprStart + (local - plen) }, copyKind: vueExprCopyKind(expr.Directive, vueCopyAttrs)}}, nil
	}
	if vueDirectiveIsSlot(expr.Directive) {
		slotPrefix := "const __ai18n_slot = ("
		slotWrapper := slotPrefix + expr.Expr + ") => {};"
		if slotUnit, slotErr := jsparse.Parse(rel, slotWrapper, jsparse.LangTS); slotErr == nil {
			plen := len(slotPrefix)
			return []vueExprUnit{{unit: slotUnit, mapFull: func(local int) int { return exprStart + (local - plen) }}}, nil
		} else {
			return nil, wrapOffsetMap(slotErr, mapOffset(len(slotPrefix)))
		}
	}
	if vueDirectiveAllowsStatements(expr.Directive) {
		prefix2 := "function __ai18n_handler() {\n"
		wrapper2 := prefix2 + expr.Expr + "\n}"
		if unit2, err2 := jsparse.Parse(rel, wrapper2, jsparse.LangTS); err2 == nil {
			plen2 := len(prefix2)
			return []vueExprUnit{{unit: unit2, mapFull: func(local int) int { return exprStart + (local - plen2) }}}, nil
		} else {
			return nil, wrapOffsetMap(err2, mapOffset(len(prefix2)))
		}
	}
	return nil, wrapOffsetMap(err, mapOffset(len(prefix)))
}

func sortFindings(items []scan.Finding) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Line != items[j].Line {
			return items[i].Line < items[j].Line
		}
		if items[i].StartByte != items[j].StartByte {
			return items[i].StartByte < items[j].StartByte
		}
		if items[i].Kind != items[j].Kind {
			return items[i].Kind < items[j].Kind
		}
		return items[i].Text < items[j].Text
	})
}

func (a *analyzer) run() {
	a.collectBindings(a.unit.Stmts())
	a.walkStmtList(a.unit.Stmts(), condCtx{})
	if a.vueCopyKind != "" {
		a.emitVueRenderCopy()
	}
	sortFindings(a.findings)
}

// --- Binding prepass ---

func (a *analyzer) recordBinding(b js_ast.Binding, value js_ast.Expr) {
	if b.Data == nil {
		return
	}
	switch v := b.Data.(type) {
	case *js_ast.BIdentifier:
		if value.Data != nil {
			a.bindings[v.Ref] = append(a.bindings[v.Ref], boundValue{expr: value})
			a.declBindings[v.Ref] = value
		}
	case *js_ast.BArray:
		for _, item := range v.Items {
			a.recordBinding(item.Binding, js_ast.Expr{})
		}
	case *js_ast.BObject:
		for _, prop := range v.Properties {
			a.recordBinding(prop.Value, js_ast.Expr{})
		}
	}
}

func (a *analyzer) recordMemberInit(e js_ast.Expr) {
	bin, ok := unwrapExpr(e).Data.(*js_ast.EBinary)
	if !ok || !isBindingAssignOp(bin.Op) {
		return
	}
	dot, ok := unwrapExpr(bin.Left).Data.(*js_ast.EDot)
	if !ok {
		return
	}
	base, ok := a.identifierName(dot.Target)
	if !ok || bin.Right.Data == nil {
		return
	}
	key := base + "." + dot.Name
	a.memberInits[key] = append(a.memberInits[key], boundValue{expr: bin.Right, assigned: true})
}

func (a *analyzer) collectBindings(stmts []js_ast.Stmt) {
	for _, st := range stmts {
		a.collectBindingsStmt(st)
	}
}

func (a *analyzer) collectBindingsStmt(st js_ast.Stmt) {
	if st.Data == nil {
		return
	}
	switch v := st.Data.(type) {
	case *js_ast.SLocal:
		for _, d := range v.Decls {
			a.recordBinding(d.Binding, d.ValueOrNil)
			a.collectBindingsExpr(d.ValueOrNil)
		}
	case *js_ast.SFunction:
		for _, arg := range v.Fn.Args {
			a.recordBinding(arg.Binding, js_ast.Expr{})
			a.collectBindingExprs(arg.Binding)
			for _, dec := range arg.Decorators {
				a.collectBindingsExpr(dec.Value)
			}
			a.collectBindingsExpr(arg.DefaultOrNil)
		}
		a.collectBindings(v.Fn.Body.Block.Stmts)
	case *js_ast.SClass:
		a.collectBindingsClass(&v.Class)
	case *js_ast.SBlock:
		a.collectBindings(v.Stmts)
	case *js_ast.SIf:
		a.collectBindingsExpr(v.Test)
		a.collectBindingsStmt(v.Yes)
		if v.NoOrNil.Data != nil {
			a.collectBindingsStmt(v.NoOrNil)
		}
	case *js_ast.SFor:
		if v.InitOrNil.Data != nil {
			a.collectBindingsStmt(v.InitOrNil)
		}
		a.collectBindingsExpr(v.TestOrNil)
		a.collectBindingsExpr(v.UpdateOrNil)
		a.collectBindingsStmt(v.Body)
	case *js_ast.SForIn:
		if v.Init.Data != nil {
			a.collectBindingsStmt(v.Init)
		}
		a.collectBindingsExpr(v.Value)
		a.collectBindingsStmt(v.Body)
	case *js_ast.SForOf:
		if v.Init.Data != nil {
			a.collectBindingsStmt(v.Init)
		}
		a.collectBindingsExpr(v.Value)
		a.collectBindingsStmt(v.Body)
	case *js_ast.SWhile:
		a.collectBindingsExpr(v.Test)
		a.collectBindingsStmt(v.Body)
	case *js_ast.SDoWhile:
		a.collectBindingsStmt(v.Body)
		a.collectBindingsExpr(v.Test)
	case *js_ast.SWith:
		a.collectBindingsExpr(v.Value)
		a.collectBindingsStmt(v.Body)
	case *js_ast.STry:
		a.collectBindings(v.Block.Stmts)
		if v.Catch != nil {
			a.recordBinding(v.Catch.BindingOrNil, js_ast.Expr{})
			a.collectBindings(v.Catch.Block.Stmts)
		}
		if v.Finally != nil {
			a.collectBindings(v.Finally.Block.Stmts)
		}
	case *js_ast.SSwitch:
		a.collectBindingsExpr(v.Test)
		for _, c := range v.Cases {
			a.collectBindingsExpr(c.ValueOrNil)
			a.collectBindings(c.Body)
		}
	case *js_ast.SLabel:
		a.collectBindingsStmt(v.Stmt)
	case *js_ast.SExportDefault:
		a.collectBindingsStmt(v.Value)
	case *js_ast.SExpr:
		a.recordMemberInit(v.Value)
		a.collectBindingsExpr(v.Value)
	case *js_ast.SReturn:
		a.collectBindingsExpr(v.ValueOrNil)
	case *js_ast.SThrow:
		a.collectBindingsExpr(v.Value)
	case *js_ast.SExportEquals:
		a.collectBindingsExpr(v.Value)
	case *js_ast.SLazyExport:
		a.collectBindingsExpr(v.Value)
	case *js_ast.SNamespace:
		a.collectBindings(v.Stmts)
	}
}

func (a *analyzer) collectBindingsClass(c *js_ast.Class) {
	a.collectBindingsExpr(c.ExtendsOrNil)
	for _, dec := range c.Decorators {
		a.collectBindingsExpr(dec.Value)
	}
	for _, prop := range c.Properties {
		for _, dec := range prop.Decorators {
			a.collectBindingsExpr(dec.Value)
		}
		if prop.ClassStaticBlock != nil {
			a.collectBindings(prop.ClassStaticBlock.Block.Stmts)
		}
		a.collectBindingsExpr(prop.Key)
		a.collectBindingsExpr(prop.ValueOrNil)
		a.collectBindingsExpr(prop.InitializerOrNil)
	}
}

// collectBindingExprs records expressions embedded in binding patterns
// (destructuring default values and computed keys) during the prepass.
func (a *analyzer) collectBindingExprs(b js_ast.Binding) {
	if b.Data == nil {
		return
	}
	switch v := b.Data.(type) {
	case *js_ast.BArray:
		for _, item := range v.Items {
			a.collectBindingExprs(item.Binding)
			a.collectBindingsExpr(item.DefaultValueOrNil)
		}
	case *js_ast.BObject:
		for _, prop := range v.Properties {
			a.collectBindingsExpr(prop.Key)
			a.collectBindingExprs(prop.Value)
			a.collectBindingsExpr(prop.DefaultValueOrNil)
		}
	}
}

// walkBindingExprs walks expressions embedded in binding patterns (default
// values and computed keys) so language ternary/copy rules cover them.
func (a *analyzer) walkBindingExprs(b js_ast.Binding, ctx condCtx) {
	if b.Data == nil {
		return
	}
	switch v := b.Data.(type) {
	case *js_ast.BArray:
		for _, item := range v.Items {
			a.walkBindingExprs(item.Binding, ctx)
			a.walkExpr(item.DefaultValueOrNil, ctx)
		}
	case *js_ast.BObject:
		for _, prop := range v.Properties {
			if prop.IsComputed {
				a.walkExpr(prop.Key, ctx)
			}
			a.walkBindingExprs(prop.Value, ctx)
			a.walkExpr(prop.DefaultValueOrNil, ctx)
		}
	}
}

func (a *analyzer) collectBindingsExpr(e js_ast.Expr) {
	if e.Data == nil {
		return
	}
	switch v := e.Data.(type) {
	case *js_ast.EArrow:
		for _, arg := range v.Args {
			a.recordBinding(arg.Binding, js_ast.Expr{})
			a.collectBindingExprs(arg.Binding)
			for _, dec := range arg.Decorators {
				a.collectBindingsExpr(dec.Value)
			}
			a.collectBindingsExpr(arg.DefaultOrNil)
		}
		a.collectBindings(v.Body.Block.Stmts)
	case *js_ast.EFunction:
		for _, arg := range v.Fn.Args {
			a.recordBinding(arg.Binding, js_ast.Expr{})
			a.collectBindingExprs(arg.Binding)
			for _, dec := range arg.Decorators {
				a.collectBindingsExpr(dec.Value)
			}
			a.collectBindingsExpr(arg.DefaultOrNil)
		}
		a.collectBindings(v.Fn.Body.Block.Stmts)
	case *js_ast.EClass:
		a.collectBindingsClass(&v.Class)
	case *js_ast.EBinary:
		if isBindingAssignOp(v.Op) {
			if id, ok := unwrapExpr(v.Left).Data.(*js_ast.EIdentifier); ok && v.Right.Data != nil {
				a.bindings[id.Ref] = append(a.bindings[id.Ref], boundValue{expr: v.Right, assigned: true})
			}
		}
		forEachChildExpr(e, a.collectBindingsExpr)
	default:
		forEachChildExpr(e, a.collectBindingsExpr)
	}
}

// --- Child iteration ---

func forEachChildExpr(e js_ast.Expr, fn func(js_ast.Expr)) {
	if e.Data == nil {
		return
	}
	visit := func(x js_ast.Expr) {
		if x.Data != nil {
			fn(x)
		}
	}
	switch v := e.Data.(type) {
	case *js_ast.EArray:
		for _, it := range v.Items {
			visit(it)
		}
	case *js_ast.EUnary:
		visit(v.Value)
	case *js_ast.EBinary:
		visit(v.Left)
		visit(v.Right)
	case *js_ast.EIf:
		visit(v.Test)
		visit(v.Yes)
		visit(v.No)
	case *js_ast.ECall:
		visit(v.Target)
		for _, arg := range v.Args {
			visit(arg)
		}
	case *js_ast.ENew:
		visit(v.Target)
		for _, arg := range v.Args {
			visit(arg)
		}
	case *js_ast.EDot:
		visit(v.Target)
	case *js_ast.EIndex:
		visit(v.Target)
		visit(v.Index)
	case *js_ast.ESpread:
		visit(v.Value)
	case *js_ast.ETemplate:
		visit(v.TagOrNil)
		for _, part := range v.Parts {
			visit(part.Value)
		}
	case *js_ast.EAnnotation:
		visit(v.Value)
	case *js_ast.EInlinedEnum:
		visit(v.Value)
	case *js_ast.EAwait:
		visit(v.Value)
	case *js_ast.EYield:
		visit(v.ValueOrNil)
	case *js_ast.EImportCall:
		visit(v.Expr)
		visit(v.OptionsOrNil)
	case *js_ast.EObject:
		for _, prop := range v.Properties {
			visit(prop.Key)
			visit(prop.ValueOrNil)
			visit(prop.InitializerOrNil)
		}
	case *js_ast.EJSXElement:
		visit(v.TagOrNil)
		for _, prop := range v.Properties {
			visit(prop.Key)
			visit(prop.ValueOrNil)
			visit(prop.InitializerOrNil)
		}
		for _, child := range v.NullableChildren {
			visit(child)
		}
	case *js_ast.EArrow:
		for _, arg := range v.Args {
			visit(arg.DefaultOrNil)
		}
	case *js_ast.EFunction:
		for _, arg := range v.Fn.Args {
			visit(arg.DefaultOrNil)
		}
	case *js_ast.EClass:
		visit(v.Class.ExtendsOrNil)
		for _, dec := range v.Class.Decorators {
			visit(dec.Value)
		}
		for _, prop := range v.Class.Properties {
			for _, dec := range prop.Decorators {
				visit(dec.Value)
			}
			visit(prop.Key)
			visit(prop.ValueOrNil)
			visit(prop.InitializerOrNil)
		}
	}
}

// --- Rule walker ---

func (a *analyzer) walkStmtList(stmts []js_ast.Stmt, ctx condCtx) {
	for i, st := range stmts {
		if ifStmt, ok := st.Data.(*js_ast.SIf); ok {
			var following []js_ast.Stmt
			if i+1 < len(stmts) {
				following = stmts[i+1:]
			}
			a.handleIfStatement(ifStmt, following, ctx)
		}
		if sw, ok := st.Data.(*js_ast.SSwitch); ok {
			a.handleSwitch(sw, ctx)
		}
		a.walkStmt(st, ctx)
	}
}

func (a *analyzer) walkStmt(st js_ast.Stmt, ctx condCtx) {
	if st.Data == nil {
		return
	}
	switch v := st.Data.(type) {
	case *js_ast.SBlock:
		a.walkStmtList(v.Stmts, ctx)
	case *js_ast.SExpr:
		a.walkExpr(v.Value, ctx)
	case *js_ast.SLocal:
		a.checkStringAssignment(v)
		for _, d := range v.Decls {
			a.walkExpr(d.ValueOrNil, ctx)
		}
	case *js_ast.SFunction:
		a.inFunctionBody++
		for _, arg := range v.Fn.Args {
			a.walkBindingExprs(arg.Binding, condCtx{})
			for _, dec := range arg.Decorators {
				a.walkExpr(dec.Value, condCtx{})
			}
			a.walkExpr(arg.DefaultOrNil, condCtx{})
		}
		a.walkStmtList(v.Fn.Body.Block.Stmts, condCtx{})
		a.inFunctionBody--
	case *js_ast.SClass:
		a.walkClass(&v.Class)
	case *js_ast.SIf:
		if a.isLanguageCondition(v.Test, ctx) {
			a.handleIfStatement(v, nil, ctx)
		}
		a.walkExpr(v.Test, ctx)
		a.walkStmt(v.Yes, ctx)
		if v.NoOrNil.Data != nil {
			a.walkStmt(v.NoOrNil, ctx)
		}
	case *js_ast.SFor:
		a.walkStmt(v.InitOrNil, ctx)
		a.walkExpr(v.TestOrNil, ctx)
		a.walkExpr(v.UpdateOrNil, ctx)
		a.walkStmt(v.Body, ctx)
	case *js_ast.SForIn:
		a.walkStmt(v.Init, ctx)
		a.walkExpr(v.Value, ctx)
		a.walkStmt(v.Body, ctx)
	case *js_ast.SForOf:
		a.walkStmt(v.Init, ctx)
		a.walkExpr(v.Value, ctx)
		a.walkStmt(v.Body, ctx)
	case *js_ast.SWhile:
		a.walkExpr(v.Test, ctx)
		a.walkStmt(v.Body, ctx)
	case *js_ast.SDoWhile:
		a.walkStmt(v.Body, ctx)
		a.walkExpr(v.Test, ctx)
	case *js_ast.SWith:
		a.walkExpr(v.Value, ctx)
		a.walkStmt(v.Body, ctx)
	case *js_ast.STry:
		a.walkStmtList(v.Block.Stmts, ctx)
		if v.Catch != nil {
			a.walkStmtList(v.Catch.Block.Stmts, ctx)
		}
		if v.Finally != nil {
			a.walkStmtList(v.Finally.Block.Stmts, ctx)
		}
	case *js_ast.SSwitch:
		a.walkExpr(v.Test, ctx)
		for _, c := range v.Cases {
			a.walkExpr(c.ValueOrNil, ctx)
			a.walkStmtList(c.Body, ctx)
		}
	case *js_ast.SLabel:
		a.walkStmt(v.Stmt, ctx)
	case *js_ast.SExportDefault:
		a.walkStmt(v.Value, ctx)
	case *js_ast.SReturn:
		a.walkExpr(v.ValueOrNil, ctx)
	case *js_ast.SThrow:
		a.walkExpr(v.Value, ctx)
	case *js_ast.SExportEquals:
		a.walkExpr(v.Value, ctx)
	case *js_ast.SLazyExport:
		a.walkExpr(v.Value, ctx)
	case *js_ast.SNamespace:
		a.walkStmtList(v.Stmts, ctx)
	}
}

func (a *analyzer) walkClass(c *js_ast.Class) {
	a.walkExpr(c.ExtendsOrNil, condCtx{})
	for _, dec := range c.Decorators {
		a.walkExpr(dec.Value, condCtx{})
	}
	for _, prop := range c.Properties {
		for _, dec := range prop.Decorators {
			a.walkExpr(dec.Value, condCtx{})
		}
		if prop.ClassStaticBlock != nil {
			a.walkStmtList(prop.ClassStaticBlock.Block.Stmts, condCtx{})
		}
		a.walkExpr(prop.Key, condCtx{})
		a.walkExpr(prop.ValueOrNil, condCtx{})
		a.walkExpr(prop.InitializerOrNil, condCtx{})
	}
}

func (a *analyzer) walkExpr(e js_ast.Expr, ctx condCtx) {
	if e.Data == nil {
		return
	}
	switch v := e.Data.(type) {
	case *js_ast.EAnnotation:
		a.walkExpr(v.Value, ctx)
		return
	case *js_ast.EIf:
		if a.isLanguageCondition(v.Test, ctx) {
			a.emitDirectLiterals(scan.KindJSLanguageTernary, v.Yes, formTernary, false, true)
			a.emitDirectLiterals(scan.KindJSLanguageTernary, v.No, formTernary, false, true)
			a.scanBranchMapsForExpr(v.Yes)
			a.scanBranchMapsForExpr(v.No)
		}
	case *js_ast.EBinary:
		if isLogicalOp(v.Op) && a.isLanguageCondition(e, ctx) {
			a.emitLogicalBranchLits(e, ctx)
		}
	case *js_ast.EObject:
		a.emitObjectMap(v, false, false)
	case *js_ast.ECall:
		a.checkCallGeneric(v)
		a.handleCallExpr(v, ctx)
	case *js_ast.EArrow, *js_ast.EFunction:
		a.walkFunctionExpr(e, ctx)
		return
	case *js_ast.EClass:
		a.walkClass(&v.Class)
		return
	case *js_ast.EJSXElement:
		a.walkExpr(v.TagOrNil, ctx)
		if a.genericJSX() {
			a.emitJSXGeneric(v)
		}
		for _, prop := range v.Properties {
			a.walkExpr(prop.Key, ctx)
			a.walkExpr(prop.ValueOrNil, ctx)
			a.walkExpr(prop.InitializerOrNil, ctx)
		}
		if isCodePreJSX(v) {
			return
		}
		if a.genericJSX() {
			a.emitJSXTextChildren(v)
		}
		for _, child := range v.NullableChildren {
			a.walkExpr(child, ctx)
		}
		return
	}
	forEachChildExpr(e, func(child js_ast.Expr) {
		a.walkExpr(child, ctx)
	})
}

func isCodePreJSX(v *js_ast.EJSXElement) bool {
	tag := ""
	switch t := unwrapExpr(v.TagOrNil).Data.(type) {
	case *js_ast.EString:
		tag = jsparse.StringValue(t.Value)
	case *js_ast.EIdentifier:
		// String tags are represented as EString; identifier tags are
		// components and never HTML <pre>/<code>.
		return false
	}
	tag = strings.ToLower(strings.TrimSpace(tag))
	return tag == "pre" || tag == "code"
}

func (a *analyzer) walkFunctionExpr(e js_ast.Expr, ctx condCtx) {
	a.inFunctionBody++
	defer func() { a.inFunctionBody-- }()
	switch v := e.Data.(type) {
	case *js_ast.EArrow:
		for _, arg := range v.Args {
			a.walkBindingExprs(arg.Binding, ctx)
			for _, dec := range arg.Decorators {
				a.walkExpr(dec.Value, ctx)
			}
			a.walkExpr(arg.DefaultOrNil, ctx)
		}
		a.walkStmtList(v.Body.Block.Stmts, condCtx{})
	case *js_ast.EFunction:
		for _, arg := range v.Fn.Args {
			a.walkBindingExprs(arg.Binding, ctx)
			for _, dec := range arg.Decorators {
				a.walkExpr(dec.Value, ctx)
			}
			a.walkExpr(arg.DefaultOrNil, ctx)
		}
		a.walkStmtList(v.Fn.Body.Block.Stmts, condCtx{})
	}
}

func isLogicalOp(op js_ast.OpCode) bool {
	return op == js_ast.BinOpLogicalOr || op == js_ast.BinOpLogicalAnd || op == js_ast.BinOpNullishCoalescing
}

func isLogicalExpr(e js_ast.Expr) bool {
	e = unwrapExpr(e)
	b, ok := e.Data.(*js_ast.EBinary)
	return ok && isLogicalOp(b.Op)
}

func (a *analyzer) emitLogicalBranchLits(e js_ast.Expr, ctx condCtx) {
	e = unwrapExpr(e)
	b, ok := e.Data.(*js_ast.EBinary)
	if !ok || !isLogicalOp(b.Op) {
		return
	}
	if !a.isLanguageCondition(e, ctx) {
		return
	}
	if isLogicalExpr(b.Left) {
		a.emitLogicalBranchLits(b.Left, ctx)
	}
	if isLogicalExpr(b.Right) {
		a.emitLogicalBranchLits(b.Right, ctx)
	}
	leftCond := a.isLanguageCondition(b.Left, ctx)
	rightCond := a.isLanguageCondition(b.Right, ctx)
	if leftCond && !rightCond {
		a.emitDirectLiterals(scan.KindJSLanguageBranch, b.Right, formBranch, true, true)
	}
	if !leftCond && rightCond {
		a.emitDirectLiterals(scan.KindJSLanguageBranch, b.Left, formBranch, true, true)
	}
}

func (a *analyzer) emitBranchStmtLiterals(st js_ast.Stmt, ctx condCtx) {
	for _, l := range a.collectBranchStmtLiterals(st) {
		a.emitLiteral(scan.KindJSLanguageBranch, l, formBranch)
	}
}

func (a *analyzer) branchValueLiterals(e js_ast.Expr, descendIf bool) []litInfo {
	e = unwrapExpr(e)
	if obj, ok := isObjectLiteralExpr(e); ok {
		if a.objectMapLocaleLayer(obj) {
			// Locale-keyed maps are reported by the js_language_map rule.
			return nil
		}
		return a.objectValueLiterals(obj)
	}
	if eif, ok := e.Data.(*js_ast.EIf); ok && a.isLanguageCondition(eif.Test, condCtx{}) {
		// A nested language ternary is reported by the ternary rule itself.
		return nil
	}
	return a.collectDirectLiterals(e, true, descendIf)
}

func (a *analyzer) objectValueLiterals(obj *js_ast.EObject) []litInfo {
	var out []litInfo
	for _, prop := range obj.Properties {
		if prop.Kind == js_ast.PropertySpread || prop.Kind == js_ast.PropertyClassStaticBlock {
			continue
		}
		if key, ok := propertyKey(prop); ok && text.MapKeyIsTechnical(key) {
			continue
		}
		value := unwrapExpr(prop.ValueOrNil)
		if value.Data == nil {
			continue
		}
		if nested, ok := isObjectLiteralExpr(value); ok {
			if a.objectMapLocaleLayer(nested) {
				continue
			}
			out = append(out, a.objectValueLiterals(nested)...)
			continue
		}
		if l, ok := a.literal(value); ok {
			out = append(out, l)
		}
	}
	return out
}

func (a *analyzer) collectBranchStmtLiterals(st js_ast.Stmt) []litInfo {
	if st.Data == nil {
		return nil
	}
	var out []litInfo
	switch v := st.Data.(type) {
	case *js_ast.SBlock:
		for _, inner := range v.Stmts {
			out = append(out, a.collectBranchStmtLiterals(inner)...)
		}
	case *js_ast.SReturn:
		out = append(out, a.branchValueLiterals(v.ValueOrNil, true)...)
	case *js_ast.SExpr:
		expr := unwrapExpr(v.Value)
		if b, ok := expr.Data.(*js_ast.EBinary); ok && b.Op == js_ast.BinOpAssign {
			out = append(out, a.branchValueLiterals(b.Right, false)...)
		}
	case *js_ast.SLocal:
		for _, d := range v.Decls {
			out = append(out, a.branchValueLiterals(d.ValueOrNil, false)...)
		}
	case *js_ast.SLabel:
		out = append(out, a.collectBranchStmtLiterals(v.Stmt)...)
	case *js_ast.SIf:
		out = append(out, a.collectBranchStmtLiterals(v.Yes)...)
		if v.NoOrNil.Data != nil {
			out = append(out, a.collectBranchStmtLiterals(v.NoOrNil)...)
		}
	case *js_ast.SFor:
		out = append(out, a.collectBranchStmtLiterals(v.Body)...)
	case *js_ast.SForIn:
		out = append(out, a.collectBranchStmtLiterals(v.Body)...)
	case *js_ast.SForOf:
		out = append(out, a.collectBranchStmtLiterals(v.Body)...)
	case *js_ast.SWhile:
		out = append(out, a.collectBranchStmtLiterals(v.Body)...)
	case *js_ast.SDoWhile:
		out = append(out, a.collectBranchStmtLiterals(v.Body)...)
	case *js_ast.SWith:
		out = append(out, a.collectBranchStmtLiterals(v.Body)...)
	case *js_ast.STry:
		for _, inner := range v.Block.Stmts {
			out = append(out, a.collectBranchStmtLiterals(inner)...)
		}
		if v.Catch != nil {
			for _, inner := range v.Catch.Block.Stmts {
				out = append(out, a.collectBranchStmtLiterals(inner)...)
			}
		}
		if v.Finally != nil {
			for _, inner := range v.Finally.Block.Stmts {
				out = append(out, a.collectBranchStmtLiterals(inner)...)
			}
		}
	case *js_ast.SSwitch:
		for _, c := range v.Cases {
			for _, inner := range c.Body {
				out = append(out, a.collectBranchStmtLiterals(inner)...)
			}
		}
	}
	return out
}

func (a *analyzer) handleIfStatement(ifStmt *js_ast.SIf, following []js_ast.Stmt, ctx condCtx) {
	if !a.isLanguageCondition(ifStmt.Test, ctx) {
		return
	}
	cur := ifStmt
	hasElse := false
	lastReturns := false
	for {
		a.emitBranchStmtLiterals(cur.Yes, ctx)
		lastReturns = branchEndsWithReturn(cur.Yes)
		if cur.NoOrNil.Data == nil {
			break
		}
		if nextIf, ok := cur.NoOrNil.Data.(*js_ast.SIf); ok {
			if !a.isLanguageCondition(nextIf.Test, ctx) {
				hasElse = true
				break
			}
			a.walkExpr(nextIf.Test, ctx)
			cur = nextIf
			continue
		}
		a.emitBranchStmtLiterals(cur.NoOrNil, ctx)
		hasElse = true
		break
	}
	if !hasElse && lastReturns {
		if next, ok := nextSignificantStmt(following); ok && branchEndsWithReturn(next) {
			a.emitBranchStmtLiterals(next, ctx)
		}
	}
}

func nextSignificantStmt(stmts []js_ast.Stmt) (js_ast.Stmt, bool) {
	for _, st := range stmts {
		switch st.Data.(type) {
		case *js_ast.SEmpty, *js_ast.SComment, *js_ast.SDirective:
			continue
		}
		return st, true
	}
	return js_ast.Stmt{}, false
}

func branchEndsWithReturn(st js_ast.Stmt) bool {
	if st.Data == nil {
		return false
	}
	switch v := st.Data.(type) {
	case *js_ast.SReturn:
		return true
	case *js_ast.SBlock:
		for i := len(v.Stmts) - 1; i >= 0; i-- {
			switch v.Stmts[i].Data.(type) {
			case *js_ast.SEmpty, *js_ast.SComment:
				continue
			}
			return branchEndsWithReturn(v.Stmts[i])
		}
	case *js_ast.SLabel:
		return branchEndsWithReturn(v.Stmt)
	}
	return false
}

func (a *analyzer) handleSwitch(sw *js_ast.SSwitch, ctx condCtx) {
	if !a.isLocaleSubject(sw.Test, ctx) {
		return
	}
	for _, c := range sw.Cases {
		for _, st := range c.Body {
			a.emitBranchStmtLiterals(st, ctx)
		}
	}
}

func (a *analyzer) handleCallExpr(call *js_ast.ECall, ctx condCtx) {
	if arg, ok := a.fromEntriesArg(call); ok {
		a.emitFromEntriesArg(arg)
	}
	dot, ok := unwrapExpr(call.Target).Data.(*js_ast.EDot)
	if !ok {
		return
	}
	if dot.Name == "get" && len(call.Args) >= 1 && a.isStrictLocaleSubject(call.Args[0], ctx) {
		a.emitMapLookupValues(dot.Target)
	}
}

func (a *analyzer) fromEntriesArg(call *js_ast.ECall) (js_ast.Expr, bool) {
	dot, ok := unwrapExpr(call.Target).Data.(*js_ast.EDot)
	if !ok || dot.Name != "fromEntries" || len(call.Args) < 1 {
		return js_ast.Expr{}, false
	}
	name, ok := a.identifierName(dot.Target)
	if !ok || name != "Object" {
		return js_ast.Expr{}, false
	}
	return call.Args[0], true
}

func (a *analyzer) emitFromEntriesArg(arg js_ast.Expr) {
	arg = unwrapExpr(arg)
	if n, ok := arg.Data.(*js_ast.ENew); ok && len(n.Args) >= 1 {
		name, ok := a.identifierName(n.Target)
		if !ok || name != "Map" {
			return
		}
		a.emitPairArray(n.Args[0], "")
		return
	}
	if _, ok := arg.Data.(*js_ast.EArray); ok {
		a.emitPairArray(arg, "")
		return
	}
	if call, ok := arg.Data.(*js_ast.ECall); ok {
		if dot, ok := unwrapExpr(call.Target).Data.(*js_ast.EDot); ok && dot.Name == "entries" && len(call.Args) == 1 {
			if name, ok := a.identifierName(dot.Target); ok && name == "Object" {
				if obj, ok := isObjectLiteralExpr(call.Args[0]); ok {
					a.emitObjectMap(obj, false, false)
				}
			}
		}
	}
}

func (a *analyzer) emitPairArray(arrExpr js_ast.Expr, _ string) {
	arr, ok := unwrapExpr(arrExpr).Data.(*js_ast.EArray)
	if !ok {
		return
	}
	type pair struct {
		value js_ast.Expr
	}
	var pairs []pair
	localeCount := 0
	for _, item := range arr.Items {
		item = unwrapExpr(item)
		if _, spread := item.Data.(*js_ast.ESpread); spread {
			continue
		}
		pairExpr, ok := item.Data.(*js_ast.EArray)
		if !ok || len(pairExpr.Items) < 2 {
			return
		}
		key, ok := a.exprStringValue(pairExpr.Items[0])
		if !ok {
			return
		}
		if text.IsLocaleCode(key) {
			localeCount++
		} else if !isFallbackKey(key) {
			return
		}
		pairs = append(pairs, pair{value: pairExpr.Items[1]})
	}
	if localeCount < 2 {
		return
	}
	for _, p := range pairs {
		a.emitMapValueExpr(p.value, true)
	}
}

func (a *analyzer) emitMapValueExpr(e js_ast.Expr, localeLabel bool) {
	e = unwrapExpr(e)
	if e.Data == nil {
		return
	}
	if obj, ok := isObjectLiteralExpr(e); ok {
		a.emitObjectMap(obj, false, localeLabel)
		return
	}
	if l, ok := a.literal(e); ok {
		form := formMapBranch
		if localeLabel {
			form = formMapLocale
		}
		a.emitLiteral(scan.KindJSLanguageMap, l, form)
	}
}

func isBindingAssignOp(op js_ast.OpCode) bool {
	switch op {
	case js_ast.BinOpAssign,
		js_ast.BinOpNullishCoalescingAssign,
		js_ast.BinOpLogicalOrAssign,
		js_ast.BinOpLogicalAndAssign:
		return true
	}
	return false
}

func (a *analyzer) collectMapNewExprs(e js_ast.Expr, visited map[ast.Ref]bool, depth, useLoc int, out *[]*js_ast.ENew) {
	if depth > 8 {
		return
	}
	e = unwrapExpr(e)
	if e.Data == nil {
		return
	}
	switch v := e.Data.(type) {
	case *js_ast.ENew:
		if len(v.Args) < 1 {
			return
		}
		if name, ok := a.identifierName(v.Target); ok && name == "Map" {
			*out = append(*out, v)
		}
	case *js_ast.EIdentifier:
		if visited[v.Ref] {
			return
		}
		visited[v.Ref] = true
		for _, bound := range a.bindings[v.Ref] {
			init := bound.expr
			if init.Data == nil || !a.bindingBeforeUse(bound, useLoc) {
				continue
			}
			a.collectMapNewExprs(init, visited, depth+1, bindingRecursionUseLoc(useLoc, init), out)
		}
	case *js_ast.EDot:
		if base, ok := a.identifierName(v.Target); ok {
			for _, bound := range a.memberInits[base+"."+v.Name] {
				init := bound.expr
				if init.Data == nil || !a.bindingBeforeUse(bound, useLoc) {
					continue
				}
				a.collectMapNewExprs(init, visited, depth+1, bindingRecursionUseLoc(useLoc, init), out)
			}
		}
	case *js_ast.EBinary:
		if isBindingAssignOp(v.Op) {
			a.collectMapNewExprs(v.Right, visited, depth+1, useLoc, out)
		}
	}
}

func (a *analyzer) emitMapLookupValues(recv js_ast.Expr) {
	var maps []*js_ast.ENew
	a.collectMapNewExprs(recv, map[ast.Ref]bool{}, 0, int(recv.Loc.Start), &maps)
	for _, newExpr := range maps {
		a.emitPairArray(newExpr.Args[0], "")
	}
}

// --- Object map emission ---

type mapEntry struct {
	kind         js_ast.PropertyKind
	spread       bool
	computed     bool
	computedLang bool
	hasKey       bool
	key          string
	value        js_ast.Expr
	nested       *js_ast.EObject
}

func (a *analyzer) objectMapEntries(obj *js_ast.EObject) []mapEntry {
	out := make([]mapEntry, 0, len(obj.Properties))
	for _, prop := range obj.Properties {
		entry := mapEntry{kind: prop.Kind, value: prop.ValueOrNil}
		if prop.Kind == js_ast.PropertySpread || prop.Kind == js_ast.PropertyClassStaticBlock {
			entry.spread = true
			out = append(out, entry)
			continue
		}
		if prop.Flags.Has(js_ast.PropertyIsComputed) {
			entry.computed = true
			if prop.Key.Data != nil && a.isLocaleSubject(prop.Key, condCtx{}) {
				entry.computedLang = true
			}
		} else if key, ok := propertyKey(prop); ok {
			entry.hasKey = true
			entry.key = key
		}
		if nested, ok := isObjectLiteralExpr(prop.ValueOrNil); ok {
			entry.nested = nested
		}
		out = append(out, entry)
	}
	return out
}

// objectMapLocaleLayer reports whether obj is a locale-keyed object map that
// the js_language_map rule should report.
func (a *analyzer) objectMapLocaleLayer(obj *js_ast.EObject) bool {
	entries := a.objectMapEntries(obj)
	localeCount := 0
	hasComputedLang := false
	hasInvalid := false
	for _, e := range entries {
		if e.computedLang {
			hasComputedLang = true
			continue
		}
		if e.computed || !e.hasKey {
			hasInvalid = true
			continue
		}
		if text.IsLocaleCode(e.key) {
			localeCount++
			continue
		}
		if isFallbackKey(e.key) {
			continue
		}
		hasInvalid = true
	}
	return hasComputedLang || (!hasInvalid && len(entries) >= 2 && localeCount >= 2)
}

func (a *analyzer) emitObjectMap(obj *js_ast.EObject, branchCtx, localeLabel bool) {
	entries := a.objectMapEntries(obj)
	hasComputedLang := false
	for _, e := range entries {
		if e.computedLang {
			hasComputedLang = true
			break
		}
	}
	isLocaleLayer := a.objectMapLocaleLayer(obj)
	localeMap := localeLabel || isLocaleLayer
	if !localeMap && !branchCtx {
		return
	}
	for _, e := range entries {
		if e.spread {
			continue
		}
		if hasComputedLang && !e.computedLang && (!e.hasKey || !text.IsLocaleCode(e.key)) {
			continue
		}
		if e.hasKey && !isLocaleLayer && text.MapKeyIsTechnical(e.key) {
			continue
		}
		if e.nested != nil {
			a.emitObjectMap(e.nested, branchCtx, localeMap)
			continue
		}
		if e.value.Data == nil {
			continue
		}
		a.emitMapValueTree(e.value, branchCtx, localeMap)
	}
}

// emitMapValueTree emits map copy findings for a property/field value,
// descending into arrays of nested objects/values.
func (a *analyzer) emitMapValueTree(e js_ast.Expr, branchCtx, localeLabel bool) {
	e = unwrapExpr(e)
	if e.Data == nil {
		return
	}
	if obj, ok := isObjectLiteralExpr(e); ok {
		a.emitObjectMap(obj, branchCtx, localeLabel)
		return
	}
	if arr, ok := e.Data.(*js_ast.EArray); ok {
		for _, item := range arr.Items {
			a.emitMapValueTree(item, branchCtx, localeLabel)
		}
		return
	}
	l, ok := a.literal(e)
	if !ok {
		return
	}
	form := formMapBranch
	if localeLabel {
		form = formMapLocale
	}
	a.emitLiteral(scan.KindJSLanguageMap, l, form)
}

func (a *analyzer) scanBranchMapsForExpr(e js_ast.Expr) {
	if e.Data == nil {
		return
	}
	e = unwrapExpr(e)
	if obj, ok := e.Data.(*js_ast.EObject); ok {
		a.emitObjectMap(obj, true, false)
		return
	}
	if _, isFn := e.Data.(*js_ast.EArrow); isFn {
		return
	}
	if _, isFn := e.Data.(*js_ast.EFunction); isFn {
		return
	}
	forEachChildExpr(e, a.scanBranchMapsForExpr)
}
