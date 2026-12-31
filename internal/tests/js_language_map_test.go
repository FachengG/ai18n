package tests

import (
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageMapAndConditionsScan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	ts := `const idxGe = ['zh', 'en'].indexOf(lang) >= 0 ? 'IndexOf ge copy' : t('k')
const idxNe = ['zh', 'en'].indexOf(lang) !== -1 ? 'IndexOf array copy' : t('k')
const idxGt = ['zh', 'en'].indexOf(lang) > -1 ? 'IndexOf gt copy' : t('k')
const idxEq = ['zh', 'en'].indexOf(lang) === -1 ? 'IndexOf eq copy' : t('k')
const every = ['zh', 'en'].every((x) => x !== lang) ? 'Every inequality copy' : t('k')
const everyRev = ['zh', 'en'].every(x => x === lang) ? 'Every equality copy' : t('k')
const regexTest = /^zh/i.test(navigator.language) ? 'Regex test copy' : t('k')
const regexMatch = navigator.language.match(/^zh/i) ? 'Regex match copy' : t('k')
const regexAlt = /^(zh|en)/i.test(String(navigator.language || '')) ? 'Regex alternation copy' : t('k')
const regexParen = (navigator.language || '').match(/^zh/i) ? 'Regex paren match copy' : t('k')
const localeLower = (lang || 'en').toLocaleLowerCase() === 'zh' ? 'Locale lower copy' : t('k')
const localeUpper = (lang || 'en').toLocaleUpperCase() === 'ZH' ? 'Locale upper copy' : t('k')
const idxRevGe = 0 <= ['zh', 'en'].indexOf(lang) ? 'I5 reversed copy' : t('k')
const idxRevNe = -1 !== ['zh', 'en'].indexOf(lang) ? 'I6 reversed copy' : t('k')
const idxParen = (['zh', 'en'].indexOf(lang)) >= 0 ? 'I7 paren index copy' : t('k')
const strIdx = lang.indexOf('zh') >= 0 ? 'I9 string index copy' : t('k')
const cbIdx = ['zh', 'en'].every(x => lang.toLowerCase().indexOf(x) >= 0) ? 'E7 copy' : t('k')
const regexNeqNull = navigator.language.match(/^zh/i) !== null ? 'R5 match neq copy' : t('k')
const regexEqTrue = /^zh/i.test(lang) === true ? 'R6 test eq copy' : t('k')
const regexExec = /^zh/i.exec(lang) ? 'R11 exec copy' : t('k')
const regexSearch = lang.search(/^zh/i) >= 0 ? 'R12 search copy' : t('k')
const regexAnd = /^zh/i.test(navigator.language) && ready ? 'R15 and cond copy' : t('k')
const wrappedRegex = (/^zh/i).test(lang) ? 'Wrapped regex test copy' : t('k')
const typedOne = ['zh', 'en'].every((x: string) => x !== lang) ? 'Typed callback copy' : t('k')
const typedTwo = ['zh', 'en'].every((x, i: number) => x !== lang) ? 'Typed second copy' : t('k')
const typedSome = ['zh', 'en'].some((x: string) => x === lang) ? 'Typed some copy' : t('k')
const mapOne = ({ zh: '中文文案', en: 'English copy' })[lang]
const mapQuoted = ({ 'zh-CN': '中文文案2', 'en-US': 'English copy2' })[lang]
const mapBranch = lang === 'zh' ? ({ name: '姓名', email: '邮箱' }[field] || '') : t('k')
const technicalMap = ({ zh: 'zh-CN', en: 'en-US' })[lang]
const classMap = ({ zh: 'btn-primary', en: 'bg-red' })[lang]
const nonLangRegex = /^zh/i.test(role) ? 'Non lang regex' : t('k')
const nonLangIndex = ['zh', 'en'].indexOf(role) >= 0 ? 'Non lang index' : t('k')
const nonLangMap = x ? ({ name: '姓名' }[field]) : t('k')
const nonLangBranchMap = isReady ? ({ name: '姓名' }[field]) : t('k')
const mixedBranch1 = lang === 'zh' ? ({ title: '标题', count: 1 }[field]) : t('k')
const mixedBranch2 = lang === 'zh' ? ({ title: '标题2', ok: true }[field]) : t('k')
const mixedBranch3 = lang === 'zh' ? ({ title: '标题3', extra: null }[field]) : t('k')
const spreadBranch = lang === 'zh' ? ({ title: '标题4', ...base }[field]) : t('k')
const computedBranch = lang === 'zh' ? ({ [field]: '键标题5' }) : t('k')
const directBranch = lang === 'zh' ? { title: '分支对象标题', count: 2 } : t('k')
const numericBranch = lang === 'zh' ? { 0: '零个', 1: '一个' } : t('k')
const technicalCall = lang === 'zh' ? foo({ method: 'POST', path: '/api/users', mode: 'cors' }) : t('k')
const styleBranch = lang === 'zh' ? { color: 'red', fontWeight: 'bold' } : t('k')
const fallbackMap = ({ zh: '中文A', en: 'EnglishA', default: 'FallbackA' })[lang]
const nestedMap = ({ zh: { title: '嵌套中文', body: '嵌套正文' }, en: { title: 'Nested', body: 'Body' } })[lang]
const interpMap = ({ zh: ` + "`你好 ${name}`" + `, en: ` + "`Hello ${name}`" + ` })[lang]
const timezoneMap = ({ zh: 'Asia/Shanghai', en: 'America/New_York' })[lang]
const currencyMap = ({ zh: 'CNY', en: 'USD' })[lang]
const directionMap = ({ zh: 'ltr', en: 'ltr' })[lang]
const nestedTechnical = ({ zh: { color: 'red', fontWeight: 'bold' }, en: { color: 'blue', fontWeight: 'normal' } })[lang]
const cssMap = ({ zh: ` + "`btn-${size}`" + `, en: ` + "`bg-red-${size}`" + ` })[lang]
const upperCopy = ({ zh: '确定', en: 'OK' })[lang]
const upperBranch = lang === 'zh' ? { label: 'CANCEL', title: 'HELLO' } : t('k')
const slashCopy = ({ zh: '是/否', en: 'Yes/No' })[lang]
const naCopy = ({ zh: '不适用', en: 'N/A' })[lang]
const asConstMap = lang === 'zh' ? { title: '标题六' as const, count: 1 }[field] : t('k')
const rhsRegex = /^zh/i.test(lang) && /^en?/i.test(other) ? 'RHS regex question copy' : t('k')
const indexAnd = lang.indexOf('zh') !== -1 && ready ? 'Index and copy' : t('k')
const arrayIndexAnd = ['zh', 'en'].indexOf(lang) >= 0 && ready ? 'Array index and copy' : t('k')
const indexFrom = lang.indexOf('zh', 0) >= 0 ? 'Index from copy' : t('k')
const restCb = ['zh', 'en'].every((...args: string[]) => args[0] !== lang) ? 'Rest callback copy' : t('k')
const idMap = ({ id: '印尼语文案', en: 'Indonesian English copy' })[lang]
const arrayFromIndex = ['zh', 'en'].indexOf(lang, 0) >= 0 ? 'Array index fromIndex copy' : t('k')
const arrayLastFromIndex = ['zh', 'en'].lastIndexOf(lang, 1) !== -1 ? 'Array lastIndex fromIndex copy' : t('k')
const arrayIncludesFromIndex = ['zh', 'en'].includes(lang, 0) ? 'Array includes fromIndex copy' : t('k')
const destructuredCb = ['zh', 'en'].every(([x]) => x !== lang) ? 'Destructured callback copy' : t('k')
// ai18n-ignore
const ignoredMap = ({ zh: '忽略文案', en: 'Ignored map copy' })[lang]
// ai18n-ignore
const ignoredRegex = /^zh/i.test(navigator.language) ? 'Ignored regex copy' : t('k')
`
	libWriteFile(t, filepath.Join(root, "web", "src", "views", "Lang.ts"), ts)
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
	for _, want := range []string{
		"IndexOf ge copy",
		"IndexOf array copy",
		"IndexOf gt copy",
		"IndexOf eq copy",
		"Every inequality copy",
		"Every equality copy",
		"Regex test copy",
		"Regex match copy",
		"Regex alternation copy",
		"Regex paren match copy",
		"Locale lower copy",
		"Locale upper copy",
		"I5 reversed copy",
		"I6 reversed copy",
		"I7 paren index copy",
		"I9 string index copy",
		"E7 copy",
		"R5 match neq copy",
		"R6 test eq copy",
		"R11 exec copy",
		"R12 search copy",
		"R15 and cond copy",
		"Wrapped regex test copy",
		"Typed callback copy",
		"Typed second copy",
		"Typed some copy",
		"RHS regex question copy",
		"Index and copy",
		"Array index and copy",
		"Index from copy",
		"Rest callback copy",
		"Array index fromIndex copy",
		"Array lastIndex fromIndex copy",
		"Array includes fromIndex copy",
		"Destructured callback copy",
	} {
		if _, ok := byKind["js_language_ternary"][want]; !ok {
			t.Fatalf("missing js_language_ternary for %q; warnings=%v", want, all)
		}
	}
	for _, want := range []string{
		"中文文案", "English copy", "中文文案2", "English copy2", "姓名", "邮箱",
		"标题", "标题2", "标题3", "标题4", "键标题5", "分支对象标题", "零个", "一个",
		"中文A", "EnglishA", "FallbackA", "嵌套中文", "嵌套正文", "Nested", "Body",
		"你好 {name}", "Hello {name}",
		"OK", "CANCEL", "HELLO", "是/否", "Yes/No", "不适用", "N/A", "标题六",
		"印尼语文案", "Indonesian English copy",
	} {
		w, ok := byKind["js_language_map"][want]
		if !ok {
			t.Fatalf("missing js_language_map for %q; warnings=%v", want, all)
		}
		if !strings.Contains(w.Message, "catalog") || !strings.Contains(w.Suggestion, "ain add ") || !strings.Contains(w.Suggestion, "t(") {
			t.Fatalf("js_language_map guidance wrong for %q: %+v", want, w)
		}
	}
	if w := byKind["js_language_map"]["你好 {name}"]; !strings.Contains(w.Message, "template interpolation") ||
		!strings.Contains(w.Suggestion, `t("<tag-or-key>", { name: name })`) {
		t.Fatalf("interpolated map guidance wrong: %+v", w)
	}
	for _, absent := range []string{
		"Non lang regex",
		"Non lang index",
		"Ignored regex copy",
		"zh-CN",
		"en-US",
		"btn-primary",
		"bg-red",
		"忽略文案",
		"Ignored map copy",
		"POST",
		"cors",
		"red",
		"bold",
		"Asia/Shanghai",
		"America/New_York",
		"CNY",
		"USD",
		"ltr",
		"red", "bold", "blue", "normal",
		"btn-{size}", "bg-red-{size}",
	} {
		for kind, texts := range byKind {
			if w, ok := texts[absent]; ok {
				t.Fatalf("unexpected %s finding for %q: %+v", kind, absent, w)
			}
		}
	}
	if report.IgnoredLines != 3 {
		t.Fatalf("expected ignored_lines=3 (2 map values + 1 regex branch), got %d: %+v", report.IgnoredLines, report)
	}

	// Suppress the new warning kind.
	m.ScanIgnoreKinds = []string{"js_language_map"}
	suppressed, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan suppressed: %v", err)
	}
	for _, w := range suppressed.Warnings {
		if w.Kind == "js_language_map" {
			t.Fatalf("js_language_map not suppressed: %+v", w)
		}
	}
	if suppressed.IgnoredKinds == 0 {
		t.Fatalf("expected ignored_kinds for suppressed js_language_map: %+v", suppressed)
	}

	// Allowlist suppresses exact map values while other map values still warn.
	m.ScanIgnoreKinds = nil
	m.ScanAllowlist = []string{"English copy"}
	allowlisted, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan allowlisted: %v", err)
	}
	for _, w := range allowlisted.Warnings {
		if w.Kind == "js_language_map" && w.Text == "English copy" {
			t.Fatalf("allowlisted map value should be skipped: %+v", w)
		}
	}
	if allowlisted.IgnoredAllowlist == 0 {
		t.Fatalf("expected ignored_allowlist for map value: %+v", allowlisted)
	}

	// Config validation and persistence support the new warning kind.
	cfgRoot := libNewRoot(t)
	cfgPath := filepath.Join(cfgRoot, "ai18n.yaml")
	if err := ai18n.SaveConfig(cfgPath, ai18n.Config{SchemaVersion: 1, ScanIgnoreKinds: []string{"js_language_map"}}); err != nil {
		t.Fatalf("SaveConfig js_language_map: %v", err)
	}
	loaded, err := ai18n.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig js_language_map: %v", err)
	}
	if len(loaded.ScanIgnoreKinds) != 1 || loaded.ScanIgnoreKinds[0] != "js_language_map" {
		t.Fatalf("LoadConfig js_language_map got %+v", loaded.ScanIgnoreKinds)
	}
	if err := ai18n.New(cfgRoot).ApplyConfig(ai18n.Config{SchemaVersion: 1, ScanIgnoreKinds: []string{"js_language_map"}}); err != nil {
		t.Fatalf("ApplyConfig js_language_map: %v", err)
	}
}
