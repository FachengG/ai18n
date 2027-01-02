package js

import (
	"fmt"
	"strings"

	"github.com/FachengG/ai18n/internal/scan"
	"github.com/FachengG/ai18n/internal/scan/jsparse"
	"github.com/FachengG/ai18n/internal/scan/text"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/js_ast"
)

var (
	genericAttrNames = map[string]bool{
		"title": true, "placeholder": true, "alt": true, "aria-label": true,
		"label": true, "tooltip": true, "helperText": true, "description": true,
		"message": true, "errorMessage": true, "heading": true, "subheading": true,
		"subtitle": true,
	}
	genericAssignNames = map[string]bool{
		"title": true, "placeholder": true, "alt": true, "ariaLabel": true,
		"label": true, "tooltip": true, "helperText": true, "description": true,
		"message": true, "errorMessage": true, "heading": true, "subheading": true,
		"subtitle": true,
	}
	genericDialogNames = map[string]bool{
		"alert": true, "confirm": true, "prompt": true,
	}
	genericToastObjects = map[string]bool{
		"message": true, "toast": true, "notification": true, "notify": true,
	}
	genericToastActions = map[string]bool{
		"show": true, "success": true, "error": true, "warning": true,
		"info": true, "warn": true, "open": true,
	}
)

func hasASCIILetter(value string) bool {
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			return true
		}
	}
	return false
}

func lineFromStarts(starts []int, offset int) int {
	lo, hi := 0, len(starts)
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if starts[mid] <= offset {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo + 1
}

func genericFinding(rel string, lineStarts []int, kind string, start, end int, value string) scan.Finding {
	rule, ok := scan.RuleByKind(kind)
	severity := "warning"
	if ok && rule.Severity != "" {
		severity = rule.Severity
	}
	return scan.Finding{
		Severity:   severity,
		File:       rel,
		Line:       lineFromStarts(lineStarts, start),
		StartByte:  start,
		EndByte:    end,
		Kind:       kind,
		Text:       value,
		Message:    "potential hardcoded user-facing text",
		Suggestion: "ain add " + text.ShellQuote(value),
	}
}

func (a *analyzer) emitGenericFull(kind string, start, end int, value string) {
	if start < 0 || end <= start || end > len(a.fullText) {
		return
	}
	key := fmt.Sprintf("%s\x00%d\x00%d\x00%s", kind, start, end, value)
	if a.seen[key] {
		return
	}
	a.seen[key] = true
	a.findings = append(a.findings, genericFinding(a.rel, a.lineStarts, kind, start, end, value))
}

func (a *analyzer) emitGenericLocal(kind string, startLocal, endLocal int, value string) {
	a.emitGenericFull(kind, a.mapFull(startLocal), a.mapFull(endLocal), value)
}

func (a *analyzer) genericJSX() bool {
	return a.unit != nil && (a.unit.Lang == jsparse.LangJSX || a.unit.Lang == jsparse.LangTSX)
}

// checkStringAssignment inspects the first declarator of a local declaration:
// its binding must be a copy-like variable name and its initializer a
// non-template string literal with ASCII letters that classifies as user text.
func (a *analyzer) checkStringAssignment(v *js_ast.SLocal) {
	if len(v.Decls) == 0 {
		return
	}
	d := v.Decls[0]
	id, ok := d.Binding.Data.(*js_ast.BIdentifier)
	if !ok {
		return
	}
	name := a.symName(id.Ref)
	if !genericAssignNames[name] {
		return
	}
	l, ok := a.literal(d.ValueOrNil)
	if !ok || l.isTemplate {
		return
	}
	value := l.value
	if value == "" || strings.ContainsAny(value, `'"`) || !hasASCIILetter(value) {
		return
	}
	if !text.LooksLikeUserText(value) || text.LooksLikeCode(value) {
		return
	}
	a.emitGenericLocal(scan.KindJSStringAssignment, l.start, l.end, value)
}

func (a *analyzer) checkCallGeneric(call *js_ast.ECall) {
	target := unwrapExpr(call.Target)
	if dot, ok := target.Data.(*js_ast.EDot); ok {
		if genericDialogNames[dot.Name] {
			a.emitDialogArg(call)
			return
		}
		if genericToastActions[dot.Name] {
			if recvName, ok := a.receiverName(dot.Target); ok && genericToastObjects[recvName] {
				a.emitToastArg(call)
			}
		}
		return
	}
	if name, ok := a.identifierName(target); ok && genericDialogNames[name] {
		a.emitDialogArg(call)
	}
}

func (a *analyzer) receiverName(e js_ast.Expr) (string, bool) {
	e = unwrapExpr(e)
	switch v := e.Data.(type) {
	case *js_ast.EIdentifier:
		return a.symName(v.Ref), true
	case *js_ast.EDot:
		return v.Name, true
	}
	return "", false
}

func (a *analyzer) callDelimiter(l litInfo) (byte, bool) {
	idx := l.start - 1
	if idx < 0 || idx >= len(a.unitText) {
		return 0, false
	}
	return a.unitText[idx], true
}

func (a *analyzer) emitDialogArg(call *js_ast.ECall) {
	if len(call.Args) < 1 {
		return
	}
	l, ok := a.literal(call.Args[0])
	if !ok {
		return
	}
	delim, ok := a.callDelimiter(l)
	if !ok || (delim != '\'' && delim != '"' && delim != '`') {
		return
	}
	value := l.value
	if value == "" || strings.ContainsAny(value, "'\"`") {
		return
	}
	if !text.LooksLikeUserText(value) || text.LooksLikeCode(value) {
		return
	}
	a.emitGenericLocal(scan.KindJSDialog, l.start, l.end, value)
}

func (a *analyzer) emitToastArg(call *js_ast.ECall) {
	if len(call.Args) < 1 {
		return
	}
	l, ok := a.literal(call.Args[0])
	if !ok {
		return
	}
	delim, ok := a.callDelimiter(l)
	if !ok || (delim != '\'' && delim != '"') {
		return
	}
	value := l.value
	if value == "" {
		return
	}
	if !text.LooksLikeUserText(value) || text.LooksLikeCode(value) {
		return
	}
	a.emitGenericLocal(scan.KindJSToastMessage, l.start, l.end, value)
}

func (a *analyzer) emitJSXGeneric(v *js_ast.EJSXElement) {
	for _, prop := range v.Properties {
		if prop.Kind == js_ast.PropertySpread || prop.Kind == js_ast.PropertyClassStaticBlock {
			continue
		}
		name, ok := propertyKey(prop)
		if !ok || !a.settings.isStaticCopyAttrName(name) {
			continue
		}
		txt, ok := unwrapExpr(prop.ValueOrNil).Data.(*js_ast.EJSXText)
		if !ok {
			continue
		}
		raw := txt.Raw
		if len(raw) < 2 {
			continue
		}
		quote := raw[0]
		if (quote != '"' && quote != '\'') || raw[len(raw)-1] != quote {
			continue
		}
		value := raw[1 : len(raw)-1]
		if value == "" || strings.ContainsAny(value, `'"`) || !hasASCIILetter(value) {
			continue
		}
		if !text.LooksLikeUserText(value) || text.LooksLikeCode(value) {
			continue
		}
		loc := int(prop.ValueOrNil.Loc.Start)
		if loc < 0 || loc+len(raw) > len(a.unitText) || a.unitText[loc:loc+len(raw)] != raw {
			continue
		}
		a.emitGenericLocal(scan.KindJSXAttribute, loc+1, loc+len(raw)-1, value)
	}
}

func (a *analyzer) emitJSXTextChildren(v *js_ast.EJSXElement) {
	for _, child := range v.NullableChildren {
		if child.Data == nil {
			continue
		}
		txt, ok := child.Data.(*js_ast.EJSXText)
		if !ok {
			continue
		}
		raw := txt.Raw
		loc := int(child.Loc.Start)
		if loc < 0 || loc+len(raw) > len(a.unitText) || a.unitText[loc:loc+len(raw)] != raw {
			continue
		}
		fullStart := a.mapFull(loc)
		fullEnd := a.mapFull(loc + len(raw))
		if fullStart <= 0 || fullEnd >= len(a.fullText) {
			continue
		}
		prev, next := a.fullText[fullStart-1], a.fullText[fullEnd]
		if (prev != '>' && prev != '}') || (next != '<' && next != '{') {
			continue
		}
		value := strings.Join(strings.Fields(raw), " ")
		if value == "" || !text.LooksLikeUserText(value) || text.LooksLikeCode(value) || a.settings.looksLikeTechnicalMixedTextFragment(value) {
			continue
		}
		a.emitGenericFull(scan.KindJSXText, fullStart, fullEnd, value)
	}
}

// scanVueTemplateGeneric applies the generic JSX text/attribute rules to a
// Vue template (static text runs and non-expression attributes).
func scanVueTemplateGeneric(rel, src string, sfc jsparse.VueSFC, settings scanSettings) []scan.Finding {
	var out []scan.Finding
	lineStarts := []int{0}
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			lineStarts = append(lineStarts, i+1)
		}
	}
	for _, attr := range sfc.Attrs {
		if !settings.isStaticCopyAttrName(attr.Name) {
			continue
		}
		start, end := attr.Start, attr.End
		if start <= 0 || end >= len(src) || end <= start {
			continue
		}
		quote := src[start-1]
		if (quote != '"' && quote != '\'') || src[end] != quote {
			continue
		}
		value := src[start:end]
		if value == "" || strings.ContainsAny(value, `'"`) || !hasASCIILetter(value) {
			continue
		}
		if !text.LooksLikeUserText(value) || text.LooksLikeCode(value) {
			continue
		}
		out = append(out, genericFinding(rel, lineStarts, scan.KindJSXAttribute, start, end, value))
	}
	for _, tx := range sfc.Texts {
		start, end := tx.Start, tx.Start+len(tx.Raw)
		if start <= 0 || end >= len(src) {
			continue
		}
		prev, next := src[start-1], src[end]
		if (prev != '>' && prev != '}') || (next != '<' && next != '{') {
			continue
		}
		value := strings.Join(strings.Fields(tx.Raw), " ")
		if value == "" || !text.LooksLikeUserText(value) || text.LooksLikeCode(value) || settings.looksLikeTechnicalMixedTextFragment(value) {
			continue
		}
		out = append(out, genericFinding(rel, lineStarts, scan.KindJSXText, start, end, value))
	}
	return out
}
