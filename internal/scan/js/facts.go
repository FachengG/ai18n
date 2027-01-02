package js

import (
	"strings"

	"github.com/FachengG/ai18n/internal/scan/jsparse"
	"github.com/FachengG/ai18n/internal/scan/text"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/ast"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/js_ast"
)

type condCtx struct {
	localeParams map[ast.Ref]bool
}

// bindingBeforeUse reports whether a binding value is visible at the use site.
// Declaration bindings are always visible (hoisted functions may reference
// containers declared later). Assignments are visible from their source
// position onward; inside function bodies (which execute after declarations at
// an unknown later call time) same-file assignments are treated as visible
// conservatively.
func (a *analyzer) bindingBeforeUse(bound boundValue, useLoc int) bool {
	if !bound.assigned || bound.expr.Loc.Start < 0 || a.inFunctionBody > 0 {
		return true
	}
	return int(bound.expr.Loc.Start) <= useLoc
}

// bindingRecursionUseLoc caps recursive lookups at the binding value's own
// position, so an alias declared before a later reassignment keeps the value
// captured at declaration time.
func bindingRecursionUseLoc(useLoc int, expr js_ast.Expr) int {
	if expr.Loc.Start > 0 && int(expr.Loc.Start) < useLoc {
		return int(expr.Loc.Start)
	}
	return useLoc
}

func cloneVisited(visited map[ast.Ref]bool) map[ast.Ref]bool {
	out := make(map[ast.Ref]bool, len(visited))
	for ref, seen := range visited {
		out[ref] = seen
	}
	return out
}

func unwrapExpr(e js_ast.Expr) js_ast.Expr {
	for {
		if ann, ok := e.Data.(*js_ast.EAnnotation); ok && ann.Value.Data != nil {
			e = ann.Value
			continue
		}
		return e
	}
}

func isNormalizationMethod(name string) bool {
	switch name {
	case "toLowerCase", "toUpperCase", "toLocaleLowerCase", "toLocaleUpperCase",
		"trim", "trimStart", "trimEnd", "slice", "substring", "substr", "split",
		"replace", "replaceAll", "padStart", "padEnd", "normalize", "concat",
		"toString", "valueOf":
		return true
	}
	return false
}

func isLocaleGetterMethod(name string) bool {
	switch name {
	case "getItem", "get", "readStorage", "getSetting", "getPreference", "getStoredValue", "getLocalizedValue":
		return true
	}
	return false
}

func isConditionOnlyMethod(name string) bool {
	switch name {
	case "startsWith", "endsWith", "includes", "some", "find", "findIndex", "every",
		"indexOf", "lastIndexOf", "test", "exec", "match", "search", "has",
		"hasOwnProperty", "call":
		return true
	}
	return false
}

func (a *analyzer) exprStringValue(e js_ast.Expr) (string, bool) {
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EString:
		return jsparse.StringValue(v.Value), true
	case *js_ast.ETemplate:
		if v.TagOrNil.Data == nil && len(v.Parts) == 0 {
			return jsparse.StringValue(v.HeadCooked), true
		}
	}
	return "", false
}

func (a *analyzer) symName(ref ast.Ref) string {
	return a.unit.SymbolName(ref)
}

func (a *analyzer) identifierName(e js_ast.Expr) (string, bool) {
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EIdentifier:
		return a.symName(v.Ref), true
	case *js_ast.EImportIdentifier:
		return a.symName(v.Ref), true
	}
	return "", false
}

func stringTokensHaveLanguage(value string) bool {
	lower := strings.ToLower(value)
	for _, tok := range strings.FieldsFunc(lower, func(r rune) bool {
		return r < 'a' || r > 'z'
	}) {
		switch tok {
		case "lang", "language", "languages", "locale", "locales":
			return true
		}
	}
	return false
}

func (a *analyzer) isLocaleParamExpr(e js_ast.Expr, ctx condCtx) bool {
	if len(ctx.localeParams) == 0 {
		return false
	}
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EIdentifier:
		return ctx.localeParams[v.Ref]
	case *js_ast.EIndex:
		return a.isLocaleParamExpr(v.Target, ctx)
	case *js_ast.ECall:
		if target, ok := v.Target.Data.(*js_ast.EDot); ok && isNormalizationMethod(target.Name) {
			return a.isLocaleParamExpr(target.Target, ctx)
		}
		if name, ok := a.identifierName(v.Target); ok && (name == "String" || name == "Number" || name == "Boolean") && len(v.Args) > 0 {
			return a.isLocaleParamExpr(v.Args[0], ctx)
		}
	}
	return false
}

func (a *analyzer) isLocaleLiteralValue(e js_ast.Expr, ctx condCtx) bool {
	if s, ok := a.exprStringValue(e); ok {
		return text.IsLocaleCode(s)
	}
	return a.isLocaleParamExpr(e, ctx)
}

func (a *analyzer) chainHasLanguageToken(e js_ast.Expr) bool {
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EIdentifier:
		name := a.symName(v.Ref)
		return text.IdentifierHasLanguageToken(name) && !isSingleLowerASCIIIdentifier(name)
	case *js_ast.EImportIdentifier:
		name := a.symName(v.Ref)
		return text.IdentifierHasLanguageToken(name) && !isSingleLowerASCIIIdentifier(name)
	case *js_ast.EDot:
		if a.memberChainHasSingleLetterRoot(e) && !a.memberChainHasExactLanguageMember(e) {
			return false
		}
		if text.IdentifierHasLanguageToken(v.Name) {
			return true
		}
		return a.chainHasLanguageToken(v.Target)
	case *js_ast.EIndex:
		if a.memberChainHasSingleLetterRoot(e) && !a.memberChainHasExactLanguageMember(e) {
			return false
		}
		if a.chainHasLanguageToken(v.Target) {
			return true
		}
		if s, ok := a.exprStringValue(v.Index); ok {
			return text.IdentifierHasLanguageToken(s)
		}
		return false
	case *js_ast.ECall:
		return a.chainHasLanguageToken(v.Target)
	}
	return false
}

func isSingleLowerASCIIIdentifier(name string) bool {
	return len(name) == 1 && name[0] >= 'a' && name[0] <= 'z'
}

// memberChainHasSingleLetterRoot reports whether the receiver chain is rooted
// at a single lowercase-letter identifier (for example p.keyPrefix or
// p.localeKey). The single-letter compatibility heuristic applies only to the
// direct identifier subject, not to arbitrary member chains rooted at it.
func (a *analyzer) memberChainHasSingleLetterRoot(e js_ast.Expr) bool {
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EDot:
		return a.memberChainHasSingleLetterRoot(v.Target)
	case *js_ast.EIndex:
		return a.memberChainHasSingleLetterRoot(v.Target)
	case *js_ast.EIdentifier:
		return isSingleLowerASCIIIdentifier(a.symName(v.Ref))
	case *js_ast.EImportIdentifier:
		return isSingleLowerASCIIIdentifier(a.symName(v.Ref))
	}
	return false
}

func isExactLanguageMemberName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "lang", "language", "languages", "locale", "locales":
		return true
	}
	return false
}

// memberChainHasExactLanguageMember preserves explicit language-like member
// names (p.locale, e.lang, p.settings.locale) on chains rooted at a
// single-letter identifier, while still rejecting accidental token matches
// such as p.localeKey or p.keyPrefix.
func (a *analyzer) memberChainHasExactLanguageMember(e js_ast.Expr) bool {
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EDot:
		if isExactLanguageMemberName(v.Name) {
			return true
		}
		return a.memberChainHasExactLanguageMember(v.Target)
	case *js_ast.EIndex:
		if s, ok := a.exprStringValue(v.Index); ok && isExactLanguageMemberName(s) {
			return true
		}
		return a.memberChainHasExactLanguageMember(v.Target)
	}
	return false
}

func (a *analyzer) isLocaleSubject(e js_ast.Expr, ctx condCtx) bool {
	return a.isLocaleSubjectDepth(e, ctx, 0)
}

func (a *analyzer) isLocaleSubjectDepth(e js_ast.Expr, ctx condCtx, depth int) bool {
	if depth > 32 {
		return false
	}
	e = unwrapExpr(e)
	if e.Data == nil {
		return false
	}
	switch v := e.Data.(type) {
	case *js_ast.EIdentifier:
		return a.identifierIsLocaleSubject(v.Ref, depth+1)
	case *js_ast.EImportIdentifier:
		return a.identifierIsLocaleSubject(v.Ref, depth+1)
	case *js_ast.EDot:
		if a.memberChainHasSingleLetterRoot(e) && !a.memberChainHasExactLanguageMember(e) {
			return false
		}
		if text.IdentifierHasLanguageToken(v.Name) {
			return true
		}
		if a.isLocaleSubjectDepth(v.Target, ctx, depth+1) {
			return true
		}
		// Chains such as Intl.DateTimeFormat().resolvedOptions().locale are
		// caught by the member name above; keep the receiver check as well.
		return false
	case *js_ast.EIndex:
		if a.memberChainHasSingleLetterRoot(e) && !a.memberChainHasExactLanguageMember(e) {
			return false
		}
		if a.isLocaleSubjectDepth(v.Target, ctx, depth+1) {
			return true
		}
		if s, ok := a.exprStringValue(v.Index); ok {
			return text.IdentifierHasLanguageToken(s)
		}
		return false
	case *js_ast.ECall:
		return a.callIsLocaleSubject(v, ctx, depth+1)
	case *js_ast.EBinary:
		if v.Op == js_ast.BinOpLogicalOr || v.Op == js_ast.BinOpNullishCoalescing {
			return a.isLocaleSubjectDepth(v.Left, ctx, depth+1) || a.isLocaleSubjectDepth(v.Right, ctx, depth+1)
		}
	case *js_ast.ETemplate:
		if len(v.Parts) == 1 && len(v.HeadCooked) == 0 && len(v.Parts[0].TailCooked) == 0 {
			return a.isLocaleSubjectDepth(v.Parts[0].Value, ctx, depth+1)
		}
	case *js_ast.EIf:
		return a.isLocaleSubjectDepth(v.Yes, ctx, depth+1) || a.isLocaleSubjectDepth(v.No, ctx, depth+1)
	}
	return false
}

func (a *analyzer) identifierIsLocaleSubject(ref ast.Ref, depth int) bool {
	name := a.symName(ref)
	if text.IdentifierHasLanguageToken(name) {
		return true
	}
	if a.subjectState == nil {
		a.subjectState = map[ast.Ref]uint8{}
	}
	switch a.subjectState[ref] {
	case 2:
		return false
	case 3:
		return true
	case 1:
		return false
	}
	init, ok := a.declBindings[ref]
	if !ok || init.Data == nil {
		return false
	}
	a.subjectState[ref] = 1
	res := a.isLocaleSubjectDepth(init, condCtx{}, depth+1)
	if res {
		a.subjectState[ref] = 3
	} else {
		a.subjectState[ref] = 2
	}
	return res
}

func (a *analyzer) callIsLocaleSubject(v *js_ast.ECall, ctx condCtx, depth int) bool {
	target := unwrapExpr(v.Target)
	if dot, ok := target.Data.(*js_ast.EDot); ok {
		if isNormalizationMethod(dot.Name) {
			return a.isLocaleSubjectDepth(dot.Target, ctx, depth+1)
		}
		if isLocaleGetterMethod(dot.Name) {
			for _, arg := range v.Args {
				if s, ok := a.exprStringValue(arg); ok && stringTokensHaveLanguage(s) {
					return true
				}
				if a.isLocaleSubjectDepth(arg, ctx, depth+1) {
					return true
				}
			}
			return false
		}
		if isConditionOnlyMethod(dot.Name) {
			return false
		}
		if dot.Name == "at" || dot.Name == "charAt" {
			// Index-like access on an explicit language-named member
			// (p.languages.at(0), p.locale.charAt(0)) is still a locale subject.
			return a.isLocaleSubjectDepth(dot.Target, ctx, depth+1)
		}
		if text.IdentifierHasLanguageToken(dot.Name) && len(v.Args) == 0 {
			return true
		}
		if a.chainHasLanguageToken(target) && len(v.Args) == 0 {
			return true
		}
		return false
	}
	if name, ok := a.identifierName(target); ok {
		switch name {
		case "String", "Number", "Boolean":
			if len(v.Args) > 0 {
				return a.isLocaleSubjectDepth(v.Args[0], ctx, depth+1)
			}
			return false
		}
		if text.IdentifierHasLanguageToken(name) && len(v.Args) == 0 {
			return true
		}
		if a.isLocaleSubjectDepth(target, ctx, depth+1) && len(v.Args) == 0 {
			return true
		}
	}
	return false
}

// isStrictLocaleSubject is the narrower subject check used for locale-map
// bracket indexing (labels[lang]); member chains only qualify when their final
// segment or a method chain is language-related, so lang.length does not.
func (a *analyzer) isStrictLocaleSubject(e js_ast.Expr, ctx condCtx) bool {
	return a.isStrictLocaleSubjectDepth(e, ctx, 0)
}

func (a *analyzer) isStrictLocaleSubjectDepth(e js_ast.Expr, ctx condCtx, depth int) bool {
	if depth > 32 {
		return false
	}
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EIdentifier:
		name := a.symName(v.Ref)
		for _, tok := range text.SplitIdentifierTokens(name) {
			switch strings.ToLower(tok) {
			case "lang", "language", "languages", "locale", "locales":
				return true
			}
		}
		if init, ok := a.declBindings[v.Ref]; ok && init.Data != nil {
			// Derived variables keep the general language-subject rules
			// (member chains with intermediate language tokens, conditional
			// bindings, etc.).
			return a.isLocaleSubjectDepth(init, ctx, depth+1)
		}
		return false
	case *js_ast.EImportIdentifier:
		return a.isStrictLocaleSubjectDepth(js_ast.Expr{Loc: e.Loc, Data: &js_ast.EIdentifier{Ref: v.Ref}}, ctx, depth+1)
	case *js_ast.EDot:
		if a.memberChainHasSingleLetterRoot(e) && !a.memberChainHasExactLanguageMember(e) {
			return false
		}
		if text.IdentifierHasLanguageToken(v.Name) {
			return true
		}
		// Keep lang.length from qualifying while allowing
		// navigator.languages[0] / foo.toLowerCase() chains below.
		return false
	case *js_ast.EIndex:
		if a.memberChainHasSingleLetterRoot(e) && !a.memberChainHasExactLanguageMember(e) {
			return false
		}
		if s, ok := a.exprStringValue(v.Index); ok && text.IdentifierHasLanguageToken(s) {
			return true
		}
		return a.isStrictLocaleSubjectDepth(v.Target, ctx, depth+1)
	case *js_ast.ECall:
		return a.strictCallIsSubject(v, ctx, depth+1)
	case *js_ast.ETemplate:
		if len(v.Parts) == 1 && len(v.HeadCooked) == 0 && len(v.Parts[0].TailCooked) == 0 {
			return a.isStrictLocaleSubjectDepth(v.Parts[0].Value, ctx, depth+1)
		}
	case *js_ast.EBinary:
		if v.Op == js_ast.BinOpLogicalOr || v.Op == js_ast.BinOpNullishCoalescing {
			return a.isStrictLocaleSubjectDepth(v.Left, ctx, depth+1) || a.isStrictLocaleSubjectDepth(v.Right, ctx, depth+1)
		}
	}
	return false
}

func (a *analyzer) strictCallIsSubject(v *js_ast.ECall, ctx condCtx, depth int) bool {
	target := unwrapExpr(v.Target)
	if dot, ok := target.Data.(*js_ast.EDot); ok {
		if isNormalizationMethod(dot.Name) {
			return a.isStrictLocaleSubjectDepth(dot.Target, ctx, depth+1)
		}
		if isLocaleGetterMethod(dot.Name) {
			for _, arg := range v.Args {
				if s, ok := a.exprStringValue(arg); ok && stringTokensHaveLanguage(s) {
					return true
				}
			}
			return false
		}
		if isConditionOnlyMethod(dot.Name) {
			return false
		}
		if dot.Name == "at" || dot.Name == "charAt" {
			return a.isStrictLocaleSubjectDepth(dot.Target, ctx, depth+1)
		}
		return len(v.Args) == 0 && text.IdentifierHasLanguageToken(dot.Name)
	}
	if name, ok := a.identifierName(target); ok {
		switch name {
		case "String", "Number", "Boolean":
			if len(v.Args) > 0 {
				return a.isStrictLocaleSubjectDepth(v.Args[0], ctx, depth+1)
			}
		}
		return len(v.Args) == 0 && text.IdentifierHasLanguageToken(name)
	}
	return false
}

// --- Locale containers ---

func (a *analyzer) arrayIsLocaleLiterals(e js_ast.Expr) bool {
	e = unwrapExpr(e)
	arr, ok := e.Data.(*js_ast.EArray)
	if !ok {
		return false
	}
	localeCount := 0
	for _, item := range arr.Items {
		if item.Data == nil {
			return false
		}
		if _, spread := item.Data.(*js_ast.ESpread); spread {
			return false
		}
		s, ok := a.exprStringValue(item)
		if !ok || !text.IsLocaleCode(s) {
			return false
		}
		localeCount++
	}
	return localeCount >= 1
}

func (a *analyzer) pairArrayIsLocaleKeys(e js_ast.Expr) bool {
	e = unwrapExpr(e)
	arr, ok := e.Data.(*js_ast.EArray)
	if !ok {
		return false
	}
	localeCount := 0
	for _, item := range arr.Items {
		pair, ok := unwrapExpr(item).Data.(*js_ast.EArray)
		if !ok || len(pair.Items) < 1 {
			return false
		}
		key, ok := a.exprStringValue(pair.Items[0])
		if !ok {
			return false
		}
		if text.IsLocaleCode(key) {
			localeCount++
			continue
		}
		if !isFallbackKey(key) {
			return false
		}
	}
	return localeCount >= 1
}

func (a *analyzer) newCollectionHasLocaleLiterals(e js_ast.Expr, ctor string) bool {
	e = unwrapExpr(e)
	n, ok := e.Data.(*js_ast.ENew)
	if !ok || len(n.Args) < 1 {
		return false
	}
	name, ok := a.identifierName(n.Target)
	if !ok || name != ctor {
		return false
	}
	if ctor == "Map" {
		return a.pairArrayIsLocaleKeys(n.Args[0])
	}
	return a.arrayIsLocaleLiterals(n.Args[0])
}

func (a *analyzer) objectIsLocaleKeys(e js_ast.Expr, visited map[ast.Ref]bool) bool {
	return a.objectIsLocaleKeysAt(e, visited, int(e.Loc.Start))
}

func (a *analyzer) objectIsLocaleKeysAt(e js_ast.Expr, visited map[ast.Ref]bool, useLoc int) bool {
	if visited == nil {
		visited = map[ast.Ref]bool{}
	}
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EIdentifier:
		if visited[v.Ref] {
			return false
		}
		visited[v.Ref] = true
		for _, bound := range a.bindings[v.Ref] {
			init := bound.expr
			if init.Data == nil || !a.bindingBeforeUse(bound, useLoc) {
				continue
			}
			candidate := cloneVisited(visited)
			if a.objectIsLocaleKeysAt(init, candidate, bindingRecursionUseLoc(useLoc, init)) {
				return true
			}
		}
		return false
	case *js_ast.EObject:
		localeCount := 0
		for _, prop := range v.Properties {
			if prop.Kind == js_ast.PropertySpread || prop.Kind == js_ast.PropertyClassStaticBlock {
				return false
			}
			if prop.Flags.Has(js_ast.PropertyIsComputed) {
				return false
			}
			key, ok := propertyKey(prop)
			if !ok {
				return false
			}
			if text.IsLocaleCode(key) {
				localeCount++
				continue
			}
			if isFallbackKey(key) {
				continue
			}
			return false
		}
		return localeCount >= 1
	case *js_ast.ECall:
		// Object.freeze({...}) / Object?.freeze({...})
		if dot, ok := unwrapExpr(v.Target).Data.(*js_ast.EDot); ok && dot.Name == "freeze" && len(v.Args) == 1 {
			if name, ok := a.identifierName(dot.Target); ok && name == "Object" {
				return a.objectIsLocaleKeysAt(v.Args[0], visited, useLoc)
			}
		}
	case *js_ast.EBinary:
		if isBindingAssignOp(v.Op) {
			return a.objectIsLocaleKeysAt(v.Right, visited, useLoc)
		}
	}
	return false
}

func (a *analyzer) arrayContainerIsLocale(e js_ast.Expr, visited map[ast.Ref]bool) bool {
	return a.arrayContainerIsLocaleAt(e, visited, int(e.Loc.Start))
}

func (a *analyzer) arrayContainerIsLocaleAt(e js_ast.Expr, visited map[ast.Ref]bool, useLoc int) bool {
	if visited == nil {
		visited = map[ast.Ref]bool{}
	}
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EArray:
		return a.arrayIsLocaleLiterals(e)
	case *js_ast.EIdentifier:
		if visited[v.Ref] {
			return false
		}
		visited[v.Ref] = true
		for _, bound := range a.bindings[v.Ref] {
			init := bound.expr
			if init.Data == nil || !a.bindingBeforeUse(bound, useLoc) {
				continue
			}
			candidate := cloneVisited(visited)
			if a.arrayContainerIsLocaleAt(init, candidate, bindingRecursionUseLoc(useLoc, init)) {
				return true
			}
		}
		return false
	case *js_ast.ECall:
		// Object.keys(localeObject)
		if dot, ok := unwrapExpr(v.Target).Data.(*js_ast.EDot); ok && dot.Name == "keys" && len(v.Args) == 1 {
			if name, ok := a.identifierName(dot.Target); ok && name == "Object" {
				return a.objectIsLocaleKeysAt(v.Args[0], nil, useLoc)
			}
		}
	case *js_ast.EAnnotation:
		return a.arrayContainerIsLocaleAt(v.Value, visited, useLoc)
	case *js_ast.EBinary:
		if isBindingAssignOp(v.Op) {
			return a.arrayContainerIsLocaleAt(v.Right, visited, useLoc)
		}
	}
	return false
}

func (a *analyzer) collectionIsLocale(e js_ast.Expr, ctor string, visited map[ast.Ref]bool) bool {
	return a.collectionIsLocaleAt(e, ctor, visited, int(e.Loc.Start))
}

func (a *analyzer) collectionIsLocaleAt(e js_ast.Expr, ctor string, visited map[ast.Ref]bool, useLoc int) bool {
	if visited == nil {
		visited = map[ast.Ref]bool{}
	}
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.ENew:
		return a.newCollectionHasLocaleLiterals(e, ctor)
	case *js_ast.EIdentifier:
		if visited[v.Ref] {
			return false
		}
		visited[v.Ref] = true
		for _, bound := range a.bindings[v.Ref] {
			init := bound.expr
			if init.Data == nil || !a.bindingBeforeUse(bound, useLoc) {
				continue
			}
			candidate := cloneVisited(visited)
			if a.collectionIsLocaleAt(init, ctor, candidate, bindingRecursionUseLoc(useLoc, init)) {
				return true
			}
		}
		return false
	case *js_ast.ECall:
		// Object.freeze(new Map/Set) is not typical; skip.
	case *js_ast.EBinary:
		if isBindingAssignOp(v.Op) {
			return a.collectionIsLocaleAt(v.Right, ctor, visited, useLoc)
		}
	}
	return false
}

func (a *analyzer) isLocaleListReceiver(e js_ast.Expr, ctx condCtx) bool {
	if a.arrayContainerIsLocale(e, nil) {
		return true
	}
	// Member chains such as navigator.languages or Intl locale lists count as
	// locale arrays; plain identifiers must resolve to a locale array binding.
	if _, ok := unwrapExpr(e).Data.(*js_ast.EDot); ok {
		return a.isLocaleSubject(e, ctx) && a.chainHasLanguageToken(e)
	}
	return false
}

func (a *analyzer) isLocaleMapContainer(e js_ast.Expr) bool {
	return a.collectionIsLocale(e, "Map", nil)
}

func (a *analyzer) isLocaleSetContainer(e js_ast.Expr) bool {
	return a.collectionIsLocale(e, "Set", nil)
}

// --- Conditions ---

func (a *analyzer) isLanguageCondition(e js_ast.Expr, ctx condCtx) bool {
	return a.isLanguageConditionOpts(e, ctx, true, 0)
}

func (a *analyzer) isLanguageConditionOpts(e js_ast.Expr, ctx condCtx, allowTruthyIndex bool, depth int) bool {
	if depth > 64 {
		return false
	}
	e = unwrapExpr(e)
	if e.Data == nil {
		return false
	}
	switch v := e.Data.(type) {
	case *js_ast.EUnary:
		if v.Op == js_ast.UnOpNot {
			return a.isLanguageConditionOpts(v.Value, ctx, allowTruthyIndex, depth+1)
		}
	case *js_ast.EAwait:
		return a.isLanguageConditionOpts(v.Value, ctx, allowTruthyIndex, depth+1)
	case *js_ast.EIf:
		if a.isLanguageConditionOpts(v.Test, ctx, allowTruthyIndex, depth+1) {
			return true
		}
		if isBoolLiteral(v.Yes) && a.isLanguageConditionOpts(v.No, ctx, allowTruthyIndex, depth+1) {
			return true
		}
		if isBoolLiteral(v.No) && a.isLanguageConditionOpts(v.Yes, ctx, allowTruthyIndex, depth+1) {
			return true
		}
		return false
	case *js_ast.EBinary:
		switch v.Op {
		case js_ast.BinOpLogicalOr, js_ast.BinOpLogicalAnd, js_ast.BinOpNullishCoalescing:
			return a.isLanguageConditionOpts(v.Left, ctx, allowTruthyIndex, depth+1) ||
				a.isLanguageConditionOpts(v.Right, ctx, allowTruthyIndex, depth+1)
		case js_ast.BinOpLooseEq, js_ast.BinOpLooseNe, js_ast.BinOpStrictEq, js_ast.BinOpStrictNe:
			if a.localeComparison(v.Left, v.Right, ctx) || a.localeComparison(v.Right, v.Left, ctx) {
				return true
			}
			if a.callComparedToLiteral(v.Left, v.Right, ctx, depth+1) || a.callComparedToLiteral(v.Right, v.Left, ctx, depth+1) {
				return true
			}
		case js_ast.BinOpLt, js_ast.BinOpLe, js_ast.BinOpGt, js_ast.BinOpGe:
			if a.indexCallComparedToNumber(v.Left, v.Right, ctx, depth+1) || a.indexCallComparedToNumber(v.Right, v.Left, ctx, depth+1) {
				return true
			}
		case js_ast.BinOpIn:
			if a.isStrictLocaleSubject(v.Left, ctx) && a.objectIsLocaleKeys(v.Right, nil) {
				return true
			}
		}
	case *js_ast.ECall:
		return a.callIsLanguageCondition(v, ctx, depth+1)
	case *js_ast.EIndex:
		if allowTruthyIndex && a.objectIsLocaleKeys(v.Target, nil) && a.isStrictLocaleSubject(v.Index, ctx) {
			return true
		}
	}
	return false
}

func isBoolLiteral(e js_ast.Expr) bool {
	_, ok := unwrapExpr(e).Data.(*js_ast.EBoolean)
	return ok
}

func (a *analyzer) localeComparison(subjectSide, literalSide js_ast.Expr, ctx condCtx) bool {
	if !a.isLocaleSubject(subjectSide, ctx) {
		return false
	}
	return a.isLocaleLiteralValue(literalSide, ctx)
}

func (a *analyzer) isBoolNullNumberLiteral(e js_ast.Expr) bool {
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EBoolean, *js_ast.ENull, *js_ast.EUndefined, *js_ast.ENumber:
		return true
	case *js_ast.EUnary:
		if v.Op == js_ast.UnOpNeg || v.Op == js_ast.UnOpPos {
			_, ok := unwrapExpr(v.Value).Data.(*js_ast.ENumber)
			return ok
		}
	}
	return false
}

// callComparedToLiteral handles `regex.test(x) === true`, `match(...) !== null`,
// `search(...) >= 0`, `indexOf(...) === -1` and similar comparisons.
func (a *analyzer) callComparedToLiteral(callSide, literalSide js_ast.Expr, ctx condCtx, depth int) bool {
	callSide = unwrapExpr(callSide)
	call, ok := callSide.Data.(*js_ast.ECall)
	if !ok {
		return false
	}
	if !a.isBoolNullNumberLiteral(literalSide) {
		return false
	}
	if a.callIsLanguageCondition(call, ctx, depth+1) {
		return true
	}
	if a.callIsLocaleIndexCheck(call, ctx) {
		return true
	}
	return false
}

func (a *analyzer) indexCallComparedToNumber(callSide, numberSide js_ast.Expr, ctx condCtx, depth int) bool {
	if !a.isNumberLiteral(numberSide) {
		return false
	}
	callSide = unwrapExpr(callSide)
	call, ok := callSide.Data.(*js_ast.ECall)
	if !ok {
		return false
	}
	if a.callIsLocaleIndexCheck(call, ctx) {
		return true
	}
	// A regex-test call such as search(...) >= 0 is accepted as a condition tail.
	if !a.isBoolNullNumberLiteral(numberSide) {
		return false
	}
	return a.callIsLanguageCondition(call, ctx, depth+1)
}

func (a *analyzer) isNumberLiteral(e js_ast.Expr) bool {
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.ENumber:
		return true
	case *js_ast.EUnary:
		if v.Op == js_ast.UnOpNeg || v.Op == js_ast.UnOpPos {
			_, ok := unwrapExpr(v.Value).Data.(*js_ast.ENumber)
			return ok
		}
	}
	return false
}

func (a *analyzer) regexContainsLocale(e js_ast.Expr) bool {
	e = unwrapExpr(e)
	r, ok := e.Data.(*js_ast.ERegExp)
	if !ok {
		return false
	}
	raw := r.Value
	// ERegExp.Value is the raw literal including slashes and flags.
	pattern := raw
	if strings.HasPrefix(raw, "/") {
		last := strings.LastIndex(raw, "/")
		if last > 0 {
			pattern = raw[1:last]
		}
	}
	for i := 0; i < len(pattern); {
		c := pattern[i]
		if c == '\\' {
			// Escaped token such as \d, \w or \z; never a locale literal.
			i += 2
			continue
		}
		if c == '[' {
			// Character classes (for example [\da-f]) are not locale tests.
			i++
			if i < len(pattern) && pattern[i] == '^' {
				i++
			}
			if i < len(pattern) && pattern[i] == ']' {
				i++
			}
			for i < len(pattern) && pattern[i] != ']' {
				if pattern[i] == '\\' {
					i += 2
					continue
				}
				i++
			}
			if i < len(pattern) {
				i++
			}
			continue
		}
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			start := i
			i++
			for i < len(pattern) && ((pattern[i] >= 'a' && pattern[i] <= 'z') || (pattern[i] >= 'A' && pattern[i] <= 'Z')) {
				i++
			}
			if text.IsLocaleCode(pattern[start:i]) {
				return true
			}
			continue
		}
		i++
	}
	return false
}

func (a *analyzer) callIsLanguageCondition(call *js_ast.ECall, ctx condCtx, depth int) bool {
	target := unwrapExpr(call.Target)
	dot, ok := target.Data.(*js_ast.EDot)
	if !ok {
		if name, ok := a.identifierName(target); ok && name == "Boolean" && len(call.Args) == 1 {
			return a.isLanguageConditionOpts(call.Args[0], ctx, true, depth+1)
		}
		return false
	}
	receiver := dot.Target
	switch dot.Name {
	case "startsWith", "endsWith", "includes":
		if len(call.Args) < 1 {
			return false
		}
		if a.isLocaleSubject(receiver, ctx) && a.isLocaleLiteralValue(call.Args[0], ctx) {
			return true
		}
		if a.arrayContainerIsLocale(receiver, nil) && a.isLocaleSubject(call.Args[0], ctx) {
			return true
		}
		return false
	case "test", "exec":
		if len(call.Args) >= 1 && a.regexContainsLocale(receiver) && a.isLocaleSubject(call.Args[0], ctx) {
			return true
		}
		return false
	case "match", "search":
		if len(call.Args) >= 1 && a.isLocaleSubject(receiver, ctx) && a.regexContainsLocale(call.Args[0]) {
			return true
		}
		return false
	case "has":
		if len(call.Args) >= 1 && a.isLocaleSubject(call.Args[0], ctx) {
			if a.isLocaleMapContainer(receiver) || a.isLocaleSetContainer(receiver) {
				return true
			}
		}
		return false
	case "hasOwnProperty":
		if len(call.Args) >= 1 && a.objectIsLocaleKeys(receiver, nil) && a.isLocaleSubject(call.Args[0], ctx) {
			return true
		}
		return false
	case "hasOwn":
		if name, ok := a.identifierName(receiver); ok && name == "Object" && len(call.Args) >= 2 {
			if a.objectIsLocaleKeys(call.Args[0], nil) && a.isLocaleSubject(call.Args[1], ctx) {
				return true
			}
		}
		return false
	case "call":
		if len(call.Args) >= 2 && a.chainIsObjectProtoHasOwnProperty(receiver) {
			if a.objectIsLocaleKeys(call.Args[0], nil) && a.isLocaleSubject(call.Args[1], ctx) {
				return true
			}
		}
		return false
	case "some", "find", "findIndex", "every":
		if len(call.Args) >= 1 && a.isLocaleListReceiver(receiver, ctx) {
			if a.callbackMatchesLanguage(call.Args[0], ctx) {
				return true
			}
		}
		return false
	case "toString", "valueOf":
		return a.isLanguageConditionOpts(receiver, ctx, false, depth+1)
	case "keys":
		// Object.keys(...) is a container, not a condition.
		return false
	}
	return false
}

func (a *analyzer) chainNames(e js_ast.Expr) ([]string, bool) {
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EDot:
		parts, ok := a.chainNames(v.Target)
		if !ok {
			return nil, false
		}
		return append(parts, v.Name), true
	case *js_ast.EIdentifier:
		return []string{a.symName(v.Ref)}, true
	case *js_ast.EImportIdentifier:
		return []string{a.symName(v.Ref)}, true
	}
	return nil, false
}

func (a *analyzer) chainIsObjectProtoHasOwnProperty(e js_ast.Expr) bool {
	parts, ok := a.chainNames(e)
	if !ok || len(parts) != 3 {
		return false
	}
	return parts[0] == "Object" && parts[1] == "prototype" && parts[2] == "hasOwnProperty"
}

func (a *analyzer) callIsLocaleIndexCheck(call *js_ast.ECall, ctx condCtx) bool {
	dot, ok := unwrapExpr(call.Target).Data.(*js_ast.EDot)
	if !ok {
		return false
	}
	switch dot.Name {
	case "indexOf", "lastIndexOf":
		if len(call.Args) < 1 {
			return false
		}
		receiver := dot.Target
		if a.arrayContainerIsLocale(receiver, nil) && a.isLocaleSubject(call.Args[0], ctx) {
			return true
		}
		if a.isLocaleSubject(receiver, ctx) && a.isLocaleLiteralValue(call.Args[0], ctx) {
			return true
		}
		return false
	case "findIndex":
		if len(call.Args) >= 1 && a.isLocaleListReceiver(dot.Target, ctx) {
			return a.callbackMatchesLanguage(call.Args[0], ctx)
		}
		return false
	case "search":
		if len(call.Args) >= 1 && a.isLocaleSubject(dot.Target, ctx) && a.regexContainsLocale(call.Args[0]) {
			return true
		}
		return false
	}
	return false
}

// callbackMatchesLanguage reports whether a callback predicate compares its
// locale-element parameter against a locale subject or locale literal.
func (a *analyzer) callbackMatchesLanguage(cb js_ast.Expr, outer condCtx) bool {
	cb = unwrapExpr(cb)
	var args []js_ast.Arg
	var body js_ast.FnBody
	switch v := cb.Data.(type) {
	case *js_ast.EArrow:
		args = v.Args
		body = v.Body
	case *js_ast.EFunction:
		args = v.Fn.Args
		body = v.Fn.Body
	default:
		return false
	}
	if len(args) == 0 {
		return false
	}
	paramRef, ok := firstBindingRef(args[0].Binding)
	if !ok {
		return false
	}
	params := map[ast.Ref]bool{paramRef: true}
	if outer.localeParams != nil {
		for ref := range outer.localeParams {
			params[ref] = true
		}
	}
	inner := condCtx{localeParams: params}
	var returns []js_ast.Expr
	collectReturnExprs(body.Block.Stmts, &returns)
	for _, expr := range returns {
		if a.isLanguageConditionOpts(expr, inner, true, 0) {
			return true
		}
	}
	// Expression-bodied arrows may carry the predicate directly in an SReturn;
	// also handle a callback whose body is a single logical expression.
	return false
}

func firstBindingRef(b js_ast.Binding) (ast.Ref, bool) {
	if b.Data == nil {
		return ast.Ref{}, false
	}
	switch v := b.Data.(type) {
	case *js_ast.BIdentifier:
		return v.Ref, true
	case *js_ast.BArray:
		if len(v.Items) > 0 {
			return firstBindingRef(v.Items[0].Binding)
		}
	case *js_ast.BObject:
		if len(v.Properties) > 0 {
			return firstBindingRef(v.Properties[0].Value)
		}
	}
	return ast.Ref{}, false
}

func collectReturnExprs(stmts []js_ast.Stmt, out *[]js_ast.Expr) {
	for _, st := range stmts {
		switch v := st.Data.(type) {
		case *js_ast.SReturn:
			if v.ValueOrNil.Data != nil {
				*out = append(*out, v.ValueOrNil)
			}
		case *js_ast.SBlock:
			collectReturnExprs(v.Stmts, out)
		case *js_ast.SIf:
			collectReturnExprs([]js_ast.Stmt{v.Yes}, out)
			if v.NoOrNil.Data != nil {
				collectReturnExprs([]js_ast.Stmt{v.NoOrNil}, out)
			}
		}
	}
}
