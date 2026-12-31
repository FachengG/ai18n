package tests

import (
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageRegression8Scan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	js := `const lang = navigator.language
if (lang === 'zh') { label = '中文 assignment' } else { label = 'English assignment' }
function byParam(l) { if (l === 'zh') return '中文 param copy'; return 'English param fallback' }
function byLocale(locale) { if (locale === 'zh') return '中文 locale copy'; return 'English locale fallback' }
function byAction(action) { if (action === 'zh') return 'Action not lang' }
const map = Object.fromEntries([['zh', '中文 fromEntries'], ['en', 'English fromEntries']])
const mapLocaleCodes = Object.fromEntries([['zh', 'zh-CN'], ['en', 'en-US']])
const mapNonLocale = Object.fromEntries([['a', 'Hello there'], ['b', 'Goodbye']])
function tmpl(name) { if (lang === 'zh') { return ` + "`你好 ${name}`" + ` } else { return ` + "`Hello ${name}`" + ` } }
function sw() { switch (lang) { case 'zh': { return '中文 block case' } case 'en': { return 'English block case' } } }
const tmpl2 = { [lang]: ` + "`你好 ${name}`" + ` }
if (lang === 'zh') { const label = '中文 const assign' } else { const label = 'English const assign' }
if (lang === 'zh') { ui.label = '中文 prop assign' } else { ui.label = 'English prop assign' }
const byArrow = (l) => { if (l === 'zh') return '中文 arrow'; return 'English arrow' }
const obj = { byMethod(l) { if (l === 'zh') return '中文 method'; return 'English method' } }
function byGeneric<T>(l) { if (l === 'zh') return '中文 generic'; return 'English generic' }
function startsOne(l) { if (l.startsWith('zh')) return '中文 starts'; return 'Other starts' }
function ternOne(l) { return l === 'zh' ? '中文 tern' : 'English tern' }
const optEntries = Object?.fromEntries([['zh', '中文 opt'], ['en', 'English opt']])
const trailEntries = Object.fromEntries([['zh', '中文 trail',], ['en', 'English trail']])
const assertEntries = Object.fromEntries([['zh', '中文 as' as const], ['en', 'English as' as const]])
function branchMap(lang) { if (lang === 'zh') { const x = { title: '中文 branch map' } } }
if (a < b) { label = '中文 after lt' }
`
	libWriteFile(t, filepath.Join(root, "web", "src", "Regression8.js"), js)
	libWriteFile(t, filepath.Join(root, "web", "src", "Regression8.jsx"), "const el = <Button onClick={() => go()} title=\"Hello JSX\" />\n")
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
		"中文 assignment", "English assignment",
		"中文 param copy", "English param fallback",
		"中文 locale copy", "English locale fallback",
		"你好 ${name}", "Hello ${name}", "中文 block case", "English block case",
		"中文 const assign", "English const assign", "中文 prop assign", "English prop assign",
		"中文 arrow", "English arrow", "中文 method", "English method", "中文 generic", "English generic",
		"中文 starts", "Other starts", "中文 branch map",
	} {
		if _, ok := byKind["js_language_branch"][want]; !ok {
			t.Fatalf("missing js_language_branch for %q; warnings=%v", want, all)
		}
	}
	for _, want := range []string{"中文 fromEntries", "English fromEntries", "你好 {name}", "中文 opt", "English opt", "中文 trail", "English trail", "中文 as", "English as"} {
		if _, ok := byKind["js_language_map"][want]; !ok {
			t.Fatalf("missing js_language_map for %q; warnings=%v", want, all)
		}
	}
	if _, ok := byKind["js_language_ternary"]["中文 tern"]; !ok {
		t.Fatalf("missing js_language_ternary for ternary single-letter param; warnings=%v", all)
	}
	if _, ok := byKind["js_language_ternary"]["English tern"]; !ok {
		t.Fatalf("missing js_language_ternary for ternary single-letter param; warnings=%v", all)
	}
	if _, ok := byKind["jsx_attribute"]["Hello JSX"]; !ok {
		t.Fatalf("missing jsx_attribute for JSX attribute after arrow expression; warnings=%v", all)
	}
	for _, absent := range []string{"Action not lang", "zh-CN", "en-US", "Hello there", "Goodbye", "中文 after lt"} {
		for kind, texts := range byKind {
			if w, ok := texts[absent]; ok {
				t.Fatalf("unexpected %s finding for %q: %+v", kind, absent, w)
			}
		}
	}
	for _, text := range []string{"中文 assignment", "English assignment"} {
		if _, ok := byKind["jsx_attribute"][text]; ok {
			t.Fatalf("assignment branch copy should not be jsx_attribute: %+v", byKind["jsx_attribute"][text])
		}
	}
}
