package tests

import (
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageTernaryScan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	ts := `const title = lang === 'en' ? 'Sports & Health Workbench' : t('nav.workbench')
const tip = effectiveLanguage.value === 'en'
  ? 'Long tooltip hardcoded'
  : t('nav.tooltip')
const complement = locale !== 'zh-CN' ? t('nav.a') : '中文分支硬编码'
const reversed = 'en' === lang ? 'Reversed hardcoded' : t('nav.b')
const noSpace = lang=="en"?"No space hardcoded":t('nav.c')
const tpl = lang === 'en' ? ` + "`Template hardcoded`" + ` : t('nav.tpl')
// lang === 'en' ? 'Commented out copy' : t('nav.comment')
const stringOnly = "lang === 'en' ? 'Inside string copy' : t('nav.str')"
const nonLang = isReady ? 'Visible non-lang copy' : t('nav.ready')
const technical = lang === 'en' ? 'zh-CN' : 'en-US'
const nestedCall = cond ? format(lang === 'en' ? 'Nested call copy' : t('nav.nested')) : t('nav.outer')
const paren = (lang === 'en') ? 'Paren hardcoded' : t('nav.paren')
const member = this.i18n.locale.value === 'en' ? 'Member hardcoded' : t('nav.member')
const loose = props.lang == "zh" ? 'Loose hardcoded' : t('nav.loose')
const pident = (lang) === 'en' ? 'Paren ident' : t('nav.pident')
const pident2 = ((lang) === 'en') ? 'Double paren ident' : t('nav.pident2')
const multi = lang === 'en' ? ` + "`Multi\nline copy`" + ` : t('nav.multi')
const login = lang === 'en' ? 'Log-in' : t('nav.login')
const wifi = lang === 'en' ? 'Wi-Fi' : t('nav.wifi')
const preorder = lang === 'en' ? 'Pre-order' : t('nav.preorder')
const coop = lang === 'en' ? 'Co-op' : t('nav.coop')
const slang = slang === 'en' ? 'slang contains lang' : t('nav.slang')
const upper = lang === 'EN' ? 'Uppercase locale copy' : t('nav.upper')
const upperRegion = locale === 'EN-US' ? 'Uppercase region copy' : t('nav.upperregion')
const upperZh = lang === 'ZH-CN' ? 'Uppercase zh copy' : t('nav.upperzh')
const lowerChain = lang?.toLowerCase() === 'en' ? 'Lowerchain copy' : t('nav.lowerchain')
const upperChain = lang.toUpperCase() === 'EN' ? 'Upperchain copy' : t('nav.upperchain')
const starts = navigator.language.startsWith('en') ? 'StartsWith copy' : t('nav.starts')
const ends = lang.endsWith('zh') ? 'EndsWith copy' : t('nav.ends')
const includes = lang.includes('en') ? 'Includes copy' : t('nav.includes')
const arrIncludes = ['en', 'zh'].includes(lang) ? 'ArrayIncludes copy' : t('nav.arrincludes')
const arrUpper = ['EN-US'].includes(lang?.toLowerCase()) ? 'ArrayUpper copy' : t('nav.arrupper')
const callArg = foo(lang) === 'en' ? 'Call arg not language' : t('nav.callarg')
const interpCond = ` + "`prefix ${lang === 'en' ? 'In interpolation copy' : t('k')}`" + `
const interpBranch = lang === 'en' ? ` + "`Interpolated ${name} copy`" + ` : t('nav.interpbranch')
const interpOnly = lang === 'en' ? ` + "`${name}`" + ` : t('nav.interponly')
const cls = lang === 'en' ? 'btn-primary' : 'btn-secondary'
const css = lang === 'en' ? 'font-weight: 600' : 'font-weight: 700'
const cls2 = lang === 'en' ? 'bg-red' : 'text-red-500'
const clsTpl = lang === 'en' ? ` + "`btn-${size}`" + ` : t('nav.clstpl')
const clsTpl2 = lang === 'en' ? ` + "`btn-${variant}-${size}`" + ` : t('nav.clstpl2')
const clsTpl3 = lang === 'en' ? ` + "`btn-${size}-primary`" + ` : t('nav.clstpl3')
const clsTpl4 = lang === 'en' ? ` + "`btn-${size}-${color} active`" + ` : t('nav.clstpl4')
const getterLower = getLang()?.toLowerCase() === 'en' ? 'Getter lower copy' : t('nav.getterlower')
const getterLower2 = getLang().toLowerCase() === 'en' ? 'Getter lower2 copy' : t('nav.getterlower2')
const trimLower = lang.trim().toLowerCase() === 'en' ? 'Trim lower copy' : t('nav.trimlower')
const lowerTrim = lang.toLowerCase().trim() === 'en' ? 'Lower trim copy' : t('nav.lowertrim')
const parenLower = ((lang).toLowerCase() === 'en') ? 'Paren lower copy' : t('nav.parenlower')
const statusCopy = lang === 'en' ? 'status: Active' : t('nav.status')
const warningCopy = lang === 'en' ? 'warning: file not found' : t('nav.warning')
const noteCopy = lang === 'en' ? 'note: press enter' : t('nav.note')
const colorCss = lang === 'en' ? 'color: red' : t('nav.color')
const wrappedString = String(navigator.language || '').toLowerCase().startsWith('zh') ? 'Wrapped String copy' : t('nav.wrapped')
const defaultLower = (lang || 'en').toLowerCase() === 'zh' ? 'Default lowercase compare copy' : t('nav.defaultlower')
const incParen = ['zh-CN', 'zh-Hans', 'zh'].includes((lang || '').toLowerCase()) ? 'Lowercased includes copy' : t('nav.incparen')
const incLower = ['zh', 'en'].includes(lang.toLowerCase()) ? 'Includes lowercase lang copy' : t('nav.inclower')
const sliceLang = lang.slice(0, 2) === 'zh' ? 'Slice prefix copy' : t('nav.slice')
const substrLang = lang.substring(0, 2) === 'zh' ? 'Substring prefix copy' : t('nav.substring')
const splitLang = lang.split('-')[0] === 'zh' ? 'Split prefix copy' : t('nav.split')
const sliceInc = ['zh', 'en'].includes(lang.slice(0, 2)) ? 'Slice includes copy' : t('nav.sliceinc')
const navLangs = navigator.languages?.[0]?.startsWith('zh') ? 'Navigator languages copy' : t('nav.navlangs')
const intlLocale = Intl.DateTimeFormat().resolvedOptions().locale.startsWith('zh') ? 'Intl locale copy' : t('nav.intl')
const someCheck = ['zh', 'en'].some((x) => lang.startsWith(x)) ? 'Some array copy' : t('nav.some')
const findCheck = ['zh', 'en'].find(x => lang === x) ? 'Find array copy' : t('nav.find')
const multiInterp = lang === 'zh' ? ` + "`${count} 次记录，共 ${total} 分钟`" + ` : t('nav.multiinterp')
const stepCopy = lang === 'en' ? 'step-by-step' : t('nav.step')
function fReturn() { return (lang || 'en').toLowerCase() === 'zh' ? 'Return paren copy' : t('k') }
async function fAwait() { await (lang || 'en').toLowerCase().startsWith('zh') ? 'Await paren copy' : t('k') }
const someReversed = ['zh', 'en'].some(x => x === lang) ? 'Some reversed copy' : t('k')
const findReversed = ['zh', 'en'].find(x => x === lang) ? 'Find reversed copy' : t('k')
const someMulti = ['zh', 'en'].some((x, i) => lang.startsWith(x)) ? 'Some multi param copy' : t('k')
const someFn = ['zh', 'en'].some(function (x) { return lang.startsWith(x) }) ? 'Some function callback copy' : t('k')
const someArg = ['zh', 'en'].some(x => lang.startsWith(x.toLowerCase())) ? 'Some lower arg copy' : t('k')
const someExtra = ['zh', 'en'].some(x => lang.startsWith(x, 0)) ? 'Some extra arg copy' : t('k')
const someParen = (['zh', 'en']).some(x => lang === x) ? 'Some paren array copy' : t('k')
const someOpt = ['zh', 'en'].some?.(x => lang === x) ? 'Some optional call copy' : t('k')
const optCall1 = lang.startsWith?.('zh') ? 'Optional startsWith copy' : t('k')
const optCall2 = lang?.toLowerCase?.() === 'zh' ? 'Optional lower call copy' : t('k')
const optCall3 = navigator.languages?.[0]?.startsWith?.('zh') ? 'Optional bracket call copy' : t('k')
const optCall4 = Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh') ? 'Optional intl call copy' : t('k')
const optCall5 = navigator.language?.toLowerCase?.().startsWith('zh') ? 'Optional chain call copy' : t('k')
const revOptCall = 'zh' === lang?.toLowerCase?.() ? 'Reversed optional call copy' : t('k')
const incOptCall = ['zh', 'en'].includes(lang?.toLowerCase?.()) ? 'Includes optional call copy' : t('k')
const braceInterp = lang === 'en' ? ` + "`${s.replace('}', '')} items`" + ` : t('k')
const braceInterp2 = lang === 'en' ? ` + "`${fmt('}')} items`" + ` : t('k')
const templateBrace = lang === 'en' ? ` + "`K ${ {a: 1} } items`" + ` : t('k')
const escapedMix = lang === 'en' ? ` + "`K12 \\${literal} and ${name} items`" + ` : t('k')
const escapedOnly = lang === 'en' ? ` + "`K11 total \\${amount} items`" + ` : t('k')
const collision = lang === 'en' ? ` + "`K06 ${value3} y ${a.b} z ${value} w ${a.b} end`" + ` : t('k')
const complexOnly = lang === 'en' ? ` + "`${a.b} and ${a.b} end`" + ` : t('k')
const bemToken = lang === 'en' ? 'btn__icon' : 'btn--primary'
const mixedToken = lang === 'en' ? 'foo_bar-baz' : t('k')
export default (lang || 'en').toLowerCase() === 'zh' ? 'Export default copy' : t('k')
const tsAsConst = (['zh', 'en'] as const).includes(lang) ? 'TS as const copy' : t('k')
const tsAsConstSome = (['zh', 'en'] as const).some(x => lang.startsWith(x)) ? 'TS as const some copy' : t('k')
const someStringArg = ['zh', 'en'].some(x => lang === String(x)) ? 'Some String arg copy' : t('k')
const someNormReversed = ['zh', 'en'].some(x => x.toLowerCase() === lang) ? 'Some normalized reversed copy' : t('k')
const callArrayIncludes = foo(['zh', 'en']).includes(lang) ? 'FP array call includes' : t('k')
const callArraySome = foo(['zh', 'en']).some(x => lang.startsWith(x)) ? 'FP array call some' : t('k')
function f() { return /lang === 'en' ? 'After return regex' : t('k')/ }
const arrowR = () => /lang === 'en' ? 'Arrow regex copy' : t('k')/
switch (x) { case /lang === 'en' ? 'Case regex' : t('k')/: break }
`
	tsx := "export const x = lang === 'en' ? 'TSX hardcoded' : t('nav.tsx')\n" +
		"export const el = <div title={lang === 'en' ? 'JSX prop hardcoded' : t('nav.jsx')} />\n" +
		"export const jA = <div><p>Don't</p>{lang === 'en' ? 'After apostrophe hardcoded' : t('nav.ja')}</div>\n" +
		"export const jB = <div><p>Visit https://example.com</p>{lang === 'en' ? 'After url hardcoded' : t('nav.jb')}</div>\n" +
		"export const pre = <pre>{lang === 'en' ? 'Pre code sample' : t('nav.pre')}</pre>\n" +
		"export const code = <code>{lang === 'en' ? 'Code sample' : t('nav.code')}</code>\n"
	vue := `<template>
  <div>
    <h1>{{ effectiveLanguage.value === 'en' ? 'Vue template hardcoded' : t('nav.vue_title') }}</h1>
    <button :title="lang === 'en' ? 'Vue bound hardcoded' : t('nav.vue_tip')">x</button>
    <p>Don't worry</p>
    <!-- {{ lang === 'en' ? 'Vue html comment' : t('nav.comment') }} -->
    <pre>{{ lang === 'en' ? 'Vue pre copy' : t('nav.vue_pre') }}</pre>
    <code>{{ lang === 'en' ? 'Vue code copy' : t('nav.vue_code') }}</code>
  </div>
</template>
<script setup lang="ts">
const label = lang === 'en' ? 'Vue script hardcoded' : t('nav.vue_script')
const fakeClose = "</script>"
const afterFake = lang === 'en' ? 'After fake script close' : t('nav.vue_fake')
</script>
<style>.x { content: "lang === 'en' ? 'CSS copy' : t('x')"; }</style>
`
	ignored := `// ai18n-ignore
const ignored = lang === 'en' ? 'Ignored line copy' : t('nav.ignored')
const allow = lang === 'en' ? 'Allowlisted copy' : t('nav.allow')
`
	libWriteFile(t, filepath.Join(root, "web", "src", "views", "View.ts"), ts)
	libWriteFile(t, filepath.Join(root, "web", "src", "views", "View.tsx"), tsx)
	libWriteFile(t, filepath.Join(root, "web", "src", "views", "Nav.vue"), vue)
	libWriteFile(t, filepath.Join(root, "web", "src", "views", "Ignored.ts"), ignored)
	m.ScanDirs = []string{"web"}
	m.ScanAllowlist = []string{"Allowlisted copy"}

	report, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	got := map[string]ai18n.ScanFinding{}
	var langWarnings []string
	for _, w := range report.Warnings {
		if w.Kind == "js_language_ternary" {
			got[w.Text] = w
			langWarnings = append(langWarnings, w.Text)
		}
	}
	for _, want := range []string{
		"Sports & Health Workbench",
		"Long tooltip hardcoded",
		"中文分支硬编码",
		"Reversed hardcoded",
		"No space hardcoded",
		"Template hardcoded",
		"TSX hardcoded",
		"Vue template hardcoded",
		"Vue bound hardcoded",
		"Vue script hardcoded",
		"Nested call copy",
		"Paren hardcoded",
		"Member hardcoded",
		"Loose hardcoded",
		"JSX prop hardcoded",
		"After apostrophe hardcoded",
		"After url hardcoded",
		"After fake script close",
		"Paren ident",
		"Double paren ident",
		"Multi\nline copy",
		"Log-in",
		"Wi-Fi",
		"Pre-order",
		"Co-op",
		"Uppercase locale copy",
		"Uppercase region copy",
		"Uppercase zh copy",
		"Lowerchain copy",
		"Upperchain copy",
		"StartsWith copy",
		"EndsWith copy",
		"Includes copy",
		"ArrayIncludes copy",
		"ArrayUpper copy",
		"In interpolation copy",
		"Interpolated ${name} copy",
		"Getter lower copy",
		"Getter lower2 copy",
		"Trim lower copy",
		"Lower trim copy",
		"Paren lower copy",
		"status: Active",
		"warning: file not found",
		"note: press enter",
		"Wrapped String copy",
		"Default lowercase compare copy",
		"Lowercased includes copy",
		"Includes lowercase lang copy",
		"Slice prefix copy",
		"Substring prefix copy",
		"Split prefix copy",
		"Slice includes copy",
		"Navigator languages copy",
		"Intl locale copy",
		"Some array copy",
		"Find array copy",
		"${count} 次记录，共 ${total} 分钟",
		"step-by-step",
		"Return paren copy",
		"Await paren copy",
		"Some reversed copy",
		"Find reversed copy",
		"Some multi param copy",
		"Some function callback copy",
		"Some lower arg copy",
		"Some extra arg copy",
		"Some paren array copy",
		"Some optional call copy",
		"Optional startsWith copy",
		"Optional lower call copy",
		"Optional bracket call copy",
		"Optional intl call copy",
		"Optional chain call copy",
		"Reversed optional call copy",
		"Includes optional call copy",
		"${s.replace('}', '')} items",
		"${fmt('}')} items",
		"K ${ {a: 1} } items",
		"K12 \\${literal} and ${name} items",
		"K11 total \\${amount} items",
		"K06 ${value3} y ${a.b} z ${value} w ${a.b} end",
		"${a.b} and ${a.b} end",
		"Export default copy",
		"TS as const copy",
		"TS as const some copy",
		"Some String arg copy",
		"Some normalized reversed copy",
	} {
		if _, ok := got[want]; !ok {
			t.Fatalf("missing js_language_ternary for %q; warnings=%v", want, langWarnings)
		}
	}
	for _, absent := range []string{
		"Commented out copy",
		"Inside string copy",
		"Visible non-lang copy",
		"zh-CN",
		"en-US",
		"nav.workbench",
		"nav.vue_tip",
		"Ignored line copy",
		"Allowlisted copy",
		"CSS copy",
		"Vue html comment",
		"Pre code sample",
		"Code sample",
		"Vue pre copy",
		"Vue code copy",
		"slang contains lang",
		"After return regex",
		"Arrow regex copy",
		"Case regex",
		"Call arg not language",
		"${name}",
		"btn-primary",
		"btn-secondary",
		"font-weight: 600",
		"font-weight: 700",
		"bg-red",
		"text-red-500",
		"btn-${size}",
		"btn-${variant}-${size}",
		"btn-${size}-primary",
		"btn-${size}-${color} active",
		"color: red",
		"btn__icon",
		"btn--primary",
		"foo_bar-baz",
		"FP array call includes",
		"FP array call some",
	} {
		if w, ok := got[absent]; ok {
			t.Fatalf("unexpected js_language_ternary for %q: %+v", absent, w)
		}
	}
	if w, ok := got["Interpolated ${name} copy"]; !ok || !strings.Contains(w.Message, "template interpolation") ||
		!strings.Contains(w.Suggestion, `t("<tag-or-key>", { name: name })`) || strings.Contains(w.Suggestion, "Messages.") || strings.Contains(w.Suggestion, `["name"`) {
		t.Fatalf("interpolated template branch should use JS placeholder guidance: %+v", w)
	}
	if w, ok := got["${count} 次记录，共 ${total} 分钟"]; !ok ||
		!strings.Contains(w.Message, "{count}, {total}") ||
		!strings.Contains(w.Suggestion, `t("<tag-or-key>", { count: count, total: total })`) ||
		!strings.Contains(w.Suggestion, `ain add "{count} 次记录，共 {total} 分钟"`) {
		t.Fatalf("multi-placeholder suggestion wrong: %+v", w)
	}
	if w, ok := got["K12 \\${literal} and ${name} items"]; !ok ||
		!strings.Contains(w.Suggestion, `ain add "K12 ${literal} and {name} items"`) ||
		strings.Contains(w.Suggestion, `\\${literal}`) ||
		!strings.Contains(w.Suggestion, `t("<tag-or-key>", { name: name })`) {
		t.Fatalf("escaped interpolation suggestion wrong: %+v", w)
	}
	if w, ok := got["K11 total \\${amount} items"]; !ok ||
		!strings.Contains(w.Suggestion, `ain add "K11 total ${amount} items"`) {
		t.Fatalf("escaped-only template suggestion wrong: %+v", w)
	}
	if w, ok := got["${s.replace('}', '')} items"]; !ok ||
		!strings.Contains(w.Message, "{value}") ||
		!strings.Contains(w.Suggestion, `ain add "{value} items"`) ||
		!strings.Contains(w.Suggestion, `t("<tag-or-key>", { value: s.replace('}', '') })`) {
		t.Fatalf("brace-in-string interpolation wrong: %+v", w)
	}
	if w, ok := got["K06 ${value3} y ${a.b} z ${value} w ${a.b} end"]; !ok ||
		!strings.Contains(w.Suggestion, `ain add "K06 {value3} y {value2} z {value} w {value2} end"`) ||
		!strings.Contains(w.Suggestion, `{ value3: value3, value2: a.b, value: value }`) {
		t.Fatalf("placeholder collision handling wrong: %+v", w)
	}
	if w, ok := got["${a.b} and ${a.b} end"]; !ok ||
		!strings.Contains(w.Suggestion, `ain add "{value} and {value} end"`) ||
		!strings.Contains(w.Suggestion, `{ value: a.b }`) ||
		strings.Contains(w.Suggestion, "value2") {
		t.Fatalf("duplicate complex expression handling wrong: %+v", w)
	}
	if report.IgnoredAllowlist == 0 {
		t.Fatalf("allowlisted literal should increment ignored_allowlist: %+v", report)
	}
	if report.IgnoredLines == 0 {
		t.Fatalf("ai18n-ignore line should increment ignored_lines: %+v", report)
	}

	// scan_ignore_kinds suppresses the new kind.
	m.ScanIgnoreKinds = []string{"js_language_ternary"}
	m.ScanAllowlist = nil
	suppressed, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan suppressed: %v", err)
	}
	for _, w := range suppressed.Warnings {
		if w.Kind == "js_language_ternary" {
			t.Fatalf("js_language_ternary not suppressed: %+v", w)
		}
	}
	if suppressed.IgnoredKinds == 0 {
		t.Fatalf("expected ignored_kinds for suppressed js_language_ternary warnings: %+v", suppressed)
	}
	if strings.Contains(strings.Join(langWarnings, "|"), "Allowlisted copy") {
		t.Fatalf("unexpected allowlisted warning")
	}

	// Nested language ternaries with the same literal must not double-count
	// suppressed counters.
	chainRoot := libNewRoot(t)
	cm := ai18n.New(chainRoot)
	cm.GoOutput = "none"
	libWriteFile(t, filepath.Join(chainRoot, "web", "src", "chain.ts"),
		"const chain = lang === 'zh' ? 'Allow A' : lang === 'en' ? 'B chain' : t('k')\n")
	cm.ScanDirs = []string{"web"}
	cm.ScanAllowlist = []string{"B chain"}
	chainReport, err := cm.Scan()
	if err != nil {
		t.Fatalf("chain Scan: %v", err)
	}
	if chainReport.IgnoredAllowlist != 1 {
		t.Fatalf("nested literal allowlist counted %d times, want 1", chainReport.IgnoredAllowlist)
	}
	cm.ScanAllowlist = nil
	cm.ScanIgnoreKinds = []string{"js_language_ternary"}
	chainReport, err = cm.Scan()
	if err != nil {
		t.Fatalf("chain Scan suppressed: %v", err)
	}
	if chainReport.IgnoredKinds != 2 {
		t.Fatalf("unique suppressed findings = %d, want 2", chainReport.IgnoredKinds)
	}

	// Config validation accepts the new kind in scan_ignore_kinds.
	cfgPath := filepath.Join(t.TempDir(), "ai18n.yaml")
	if err := ai18n.SaveConfig(cfgPath, ai18n.Config{SchemaVersion: 1, ScanIgnoreKinds: []string{"js_language_ternary"}}); err != nil {
		t.Fatalf("SaveConfig js_language_ternary: %v", err)
	}
	if _, err := ai18n.LoadConfig(cfgPath); err != nil {
		t.Fatalf("LoadConfig js_language_ternary: %v", err)
	}
	if err := ai18n.New(root).ApplyConfig(ai18n.Config{SchemaVersion: 1, ScanIgnoreKinds: []string{"js_language_ternary"}}); err != nil {
		t.Fatalf("ApplyConfig js_language_ternary: %v", err)
	}
	if err := ai18n.New(root).ApplyConfig(ai18n.Config{SchemaVersion: 1, ScanIgnoreKinds: []string{"not_a_kind"}}); err == nil {
		t.Fatalf("expected invalid scan_ignore_kinds rejection")
	}
}
