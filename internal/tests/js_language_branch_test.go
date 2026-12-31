package tests

import (
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageBranchAndLogicalScan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	ts := `const fi1 = ['zh', 'en'].findIndex((x) => x === lang) >= 0 ? 'FindIndex copy' : t('k')
const fi2 = ['zh', 'en'].findIndex((x) => x === lang) !== -1 ? 'FindIndex neq copy' : t('k')
const fi3 = ['zh', 'en'].findIndex(x => x === lang) === -1 ? 'FindIndex eq copy' : t('k')
const logical = (lang === 'zh' && 'Logical and copy') || 'English fallback'
const logicalTpl = lang === 'zh' && ` + "`逻辑 ${name} 文案`" + `
function sw(lang) { switch (lang) { case 'zh': return '中文 switch 文案'; case 'en': return 'English switch copy' } }
function iff(lang) { if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy' } }
function iff2(lang) { if (lang === 'zh') return '中文 if 单行'; return 'English fallback line' }
const computed = { [lang]: 'Computed key copy' }
const computedWrapped = { [(lang || 'en').toLowerCase()]: 'Computed wrapped copy' }
const computedNeg = { [role]: 'Not computed lang' }
const ternaryNeg = isReady ? 'Non lang ternary copy' : t('k')
function swNeg(role) { switch (role) { case 'zh': return 'Non lang switch copy' } }
function ifNeg(isReady) { if (isReady) { return 'Non lang if copy' } }
function cross1(lang) { if (lang === 'zh') return getLabel(); }
function cross2() { return 'Unrelated later label' }
function cross3(lang) { if (lang === 'zh') return; }
function cross4() { return 'Another unrelated label' }
function cross5(lang) { if (lang === 'zh') return getLabel()
}
function cross6() { return 'Fifth unrelated label' }
function startsAnd(lang, ready) { if (lang.startsWith('zh') && ready) { return 'Starts and ready copy' } }
function typeofStarts(lang) { if (typeof lang === 'string' && lang.startsWith('zh')) { return 'Typeof starts copy' } }
function readyIncludes(lang, ready) { if (ready && ['zh', 'en'].includes(lang)) { return 'Ready includes copy' } }
function readyRegex(lang, ready) { if (ready && /^zh/i.test(lang)) { return 'Ready regex copy' } }
function logicalReturn(lang) { return lang === 'zh' && 'Return and copy' }
const logicalArrow = lang => lang === 'zh' && 'Arrow copy'
const logicalParenArrow = (lang) => lang === 'zh' && 'Paren arrow copy'
const logicalSemi = lang === 'zh' && 'Copy with semi; inside' || 'Fallback after semi'
const logicalMulti = lang === 'zh' &&
  'Copy multiline' || 'Fallback multiline'
const logicalParenLit = lang === 'zh' && ('Paren literal copy')
const logicalConcat = lang === 'zh' && 'Concat copy ' + name
function braceNoReturn(lang) { if (lang === 'zh') { doSomething(); }return 'Unrelated return copy' }
function braceFallback(lang) { if (lang === 'zh') { return '中文 brace' } return 'English after brace newline' }
function elseComment(lang) { if (lang === 'zh') return '中文 single'; // comment
else return 'English else copy' }
function emptyReturnFallback(lang) { if (lang === 'zh') { return; } return 'After empty return copy' }
function retLineComment(lang) { if (lang === 'zh') { return '中文 line comment' // trailing comment
} }
function retLeadComment(lang) { if (lang === 'zh') { return /* lead */ '中文 lead comment' } }
function retTrailComment(lang) { if (lang === 'zh') { return '中文 trailing block' /* trail */ } }
function retParen(lang) { if (lang === 'zh') { return ('中文 paren return') } }
function retConcat(lang) { if (lang === 'zh') { return '中文 concat ' + name } }
function notParen(lang) { if (!(lang === 'zh')) { return 'Not paren copy' } }
function ternaryCond(lang) { if (lang === 'zh' ? true : false) { return 'Ternary cond copy' } }
const computedFallback = { [navigator.language || 'en']: 'Computed navlang fallback copy' }
function switchFallback(lang) { switch (lang || 'en') { case 'zh': return 'Switch fallback subject' } }
const computedTSAssert = { [lang as string]: 'Computed TS assertion copy' }
const computedTSNonNull = { [lang!]: 'TS nonnull computed copy' }
const computedTSUnion = { [lang.toLowerCase() as 'zh' | 'en']: 'Computed TS union copy' }
const computedMixed = { [lang]: 'Computed copy', [role]: 'Mixed computed nonlang' }
const computedMixed2 = { [lang]: 'Computed mixed copy', role: 'admin' }
const fiRev1 = 0 <= ['zh','en'].findIndex(x => x === lang) ? 'FindIndex reversed cmp le' : t('k')
const fiRev2 = -1 !== ['zh','en'].findIndex(x => x === lang) ? 'FindIndex reversed neq' : t('k')
const fiAsync = ['zh','en'].findIndex(async (x) => x === lang) >= 0 ? 'FindIndex async copy' : t('k')
function nestedArrow(lang) { if (lang === 'zh') { const fn = () => { return 'Nested arrow return copy' }; return '中文 outer' } }
const objValue = { label: lang === 'zh' && 'Object value copy' }
const arrValue = [lang === 'zh' && 'Array element copy']
const callValue = t(lang === 'zh' && 'Call arg copy')
const indexValue = map[lang === 'zh' && 'Index copy']
const ternaryValue = cond ? lang === 'zh' && 'Ternary branch copy' : 'x'
const arrowObjValue = (lang) => ({ label: lang === 'zh' && 'Arrow object return copy' })
const newlineOp = lang === 'zh'
  && 'Leading operator newline copy'
const newlineFallback = (lang === 'zh' && 'Paren newline copy')
  || 'Leading fallback copy'
const newlineChain = lang.startsWith('zh')
  && 'Leading chain copy'
  || 'Leading chain fallback'
const computedTemplateKey = { [` + "`${lang}`" + `]: 'Computed template subject copy' }
`
	libWriteFile(t, filepath.Join(root, "web", "src", "views", "Branch.ts"), ts)
	m.ScanDirs = []string{"web"}

	report, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	byKind := map[string]map[string]ai18n.ScanFinding{}
	var all []string
	for _, w := range report.Warnings {
		if byKind[w.Kind] == nil {
			byKind[w.Kind] = map[string]ai18n.ScanFinding{}
		}
		byKind[w.Kind][w.Text] = w
		all = append(all, w.Kind+"="+w.Text)
	}
	for _, want := range []string{"FindIndex copy", "FindIndex neq copy", "FindIndex eq copy", "FindIndex reversed cmp le", "FindIndex reversed neq", "FindIndex async copy"} {
		if _, ok := byKind["js_language_ternary"][want]; !ok {
			t.Fatalf("missing js_language_ternary for %q; warnings=%v", want, all)
		}
	}
	for _, want := range []string{
		"Logical and copy", "English fallback", "逻辑 ${name} 文案",
		"中文 switch 文案", "English switch copy", "中文 if 文案", "English if copy",
		"中文 if 单行", "English fallback line",
		"Starts and ready copy", "Typeof starts copy", "Ready includes copy", "Ready regex copy",
		"Return and copy", "Arrow copy", "Paren arrow copy", "Copy with semi; inside", "Fallback after semi",
		"Copy multiline", "Fallback multiline", "Paren literal copy", "Concat copy ",
		"中文 brace", "English after brace newline", "中文 single", "English else copy",
		"After empty return copy", "中文 line comment", "中文 lead comment", "中文 trailing block",
		"中文 paren return", "中文 concat ", "Not paren copy", "Ternary cond copy",
		"Switch fallback subject", "中文 outer",
		"Object value copy", "Array element copy", "Call arg copy", "Index copy", "Ternary branch copy",
		"Arrow object return copy", "Leading operator newline copy", "Paren newline copy", "Leading fallback copy",
		"Leading chain copy", "Leading chain fallback",
	} {
		w, ok := byKind["js_language_branch"][want]
		if !ok {
			t.Fatalf("missing js_language_branch for %q; warnings=%v", want, all)
		}
		if !strings.Contains(w.Message, "catalog") || !strings.Contains(w.Suggestion, "ain add ") || !strings.Contains(w.Suggestion, "t(") {
			t.Fatalf("js_language_branch guidance wrong for %q: %+v", want, w)
		}
	}
	if w := byKind["js_language_branch"]["逻辑 ${name} 文案"]; !strings.Contains(w.Message, "template interpolation") ||
		!strings.Contains(w.Suggestion, `t("<tag-or-key>", { name: name })`) {
		t.Fatalf("branch template guidance wrong: %+v", w)
	}
	for _, want := range []string{"Computed key copy", "Computed wrapped copy", "Computed navlang fallback copy", "Computed TS assertion copy", "TS nonnull computed copy", "Computed TS union copy", "Computed copy", "Computed mixed copy", "Computed template subject copy"} {
		if _, ok := byKind["js_language_map"][want]; !ok {
			t.Fatalf("missing js_language_map for %q; warnings=%v", want, all)
		}
	}
	for _, absent := range []string{
		"Not computed lang", "Non lang ternary copy", "Non lang switch copy", "Non lang if copy",
		"Unrelated later label", "Another unrelated label", "Fifth unrelated label", "Unrelated return copy",
		"Mixed computed nonlang", "admin", "Nested arrow return copy",
	} {
		for kind, texts := range byKind {
			if w, ok := texts[absent]; ok {
				t.Fatalf("unexpected %s finding for %q: %+v", kind, absent, w)
			}
		}
	}

	// Suppress js_language_branch.
	m.ScanIgnoreKinds = []string{"js_language_branch"}
	suppressed, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan suppressed: %v", err)
	}
	for _, w := range suppressed.Warnings {
		if w.Kind == "js_language_branch" {
			t.Fatalf("js_language_branch not suppressed: %+v", w)
		}
	}
	if suppressed.IgnoredKinds == 0 {
		t.Fatalf("expected ignored_kinds for suppressed js_language_branch: %+v", suppressed)
	}

	// Allowlist exact text.
	m.ScanIgnoreKinds = nil
	m.ScanAllowlist = []string{"English fallback"}
	allowed, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan allowlisted: %v", err)
	}
	for _, w := range allowed.Warnings {
		if w.Kind == "js_language_branch" && w.Text == "English fallback" {
			t.Fatalf("allowlisted branch value should be skipped: %+v", w)
		}
	}
	if allowed.IgnoredAllowlist == 0 {
		t.Fatalf("expected ignored_allowlist for branch value: %+v", allowed)
	}

	// Config validation and persistence for the new warning kind.
	cfgRoot := libNewRoot(t)
	cfgPath := filepath.Join(cfgRoot, "ai18n.yaml")
	if err := ai18n.SaveConfig(cfgPath, ai18n.Config{SchemaVersion: 1, ScanIgnoreKinds: []string{"js_language_branch"}}); err != nil {
		t.Fatalf("SaveConfig js_language_branch: %v", err)
	}
	loaded, err := ai18n.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig js_language_branch: %v", err)
	}
	if len(loaded.ScanIgnoreKinds) != 1 || loaded.ScanIgnoreKinds[0] != "js_language_branch" {
		t.Fatalf("LoadConfig js_language_branch got %+v", loaded.ScanIgnoreKinds)
	}
	if err := ai18n.New(cfgRoot).ApplyConfig(ai18n.Config{SchemaVersion: 1, ScanIgnoreKinds: []string{"js_language_branch"}}); err != nil {
		t.Fatalf("ApplyConfig js_language_branch: %v", err)
	}
}
