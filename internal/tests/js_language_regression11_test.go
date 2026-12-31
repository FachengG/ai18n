package tests

import (
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageRegression11Scan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	js := `const lang = navigator.language
const map = new Map([['zh', 'zh'], ['en', 'en']])
const hasLabel = map.has(lang) ? '中文 map has' : 'English map has'
function hasLabelFn() {
  if (map.has(lang)) return '中文 map has return'
  return 'English map has return'
}
const set = new Set(['zh', 'en'])
const a = set.has(lang) ? '中文 set has' : 'English set has'
function b() {
  if (set.has(lang.toLowerCase())) return '中文 set has fn'
  return 'English set has fn'
}
const c = new Map([['zh', 'zh'], ['en', 'en']]).has(String(lang)) ? '中文 inline map has' : 'English inline map has'
const c2 = new Set(['zh', 'en']).has(String(lang)) ? '中文 inline set has' : 'English inline set has'
const d = map?.has(lang) ? '中文 opt has' : 'English opt has'
const e = map.has?.(lang) ? '中文 optcall has' : 'English optcall has'
const f = map.has(role) ? 'Role branch eng' : 'Role branch 中文'
const g = set.has(role) ? 'Role set eng' : 'Role set 中文'
const h1 = (map).has(lang) ? '中文 wrap1' : 'English wrap1'
const h2 = (map as Map<string, string>).has(lang) ? '中文 wrap2' : 'English wrap2'
const h3 = map!.has(lang) ? '中文 wrap3' : 'English wrap3'
const h4 = (new Map([['zh', 'zh'], ['en', 'en']])).has(lang) ? '中文 wrap4' : 'English wrap4'
function h5() { if ((map).has(lang)) return '中文 wrap5'; return 'English wrap5' }
const h6 = map.has(<string>lang) ? '中文 angle' : 'English angle'
const h7 = map.has(lang) && obj?.x ? '中文 opttail' : 'English opttail'
const h8 = map.has(lang) && role ?? 'x' ? '中文 nulltail' : 'English nulltail'
const h9 = map.has(lang)?.toString() ? '中文 methodtail' : 'English methodtail'
const h10 = map /* recv */ .has(lang) ? '中文 comment recv' : 'English comment recv'
const h11 = map.has(lang) === false ? '中文 false cmp' : 'English false cmp'
function h12() { if (map.has(lang) === true) return '中文 true cmp'; return 'English true cmp' }
`
	libWriteFile(t, filepath.Join(root, "web", "src", "Regression11.js"), js)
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
		"中文 map has", "English map has", "中文 set has", "English set has",
		"中文 inline map has", "English inline map has", "中文 inline set has", "English inline set has",
		"中文 opt has", "English opt has", "中文 optcall has", "English optcall has",
		"中文 wrap1", "English wrap1", "中文 wrap2", "English wrap2", "中文 wrap3", "English wrap3",
		"中文 wrap4", "English wrap4", "中文 angle", "English angle", "中文 opttail", "English opttail",
		"中文 nulltail", "English nulltail", "中文 methodtail", "English methodtail",
		"中文 comment recv", "English comment recv", "中文 false cmp", "English false cmp",
	} {
		if _, ok := byKind["js_language_ternary"][want]; !ok {
			t.Fatalf("missing js_language_ternary for %q; warnings=%v", want, all)
		}
	}
	for _, want := range []string{
		"中文 map has return", "English map has return", "中文 set has fn", "English set has fn",
		"中文 wrap5", "English wrap5", "中文 true cmp", "English true cmp",
	} {
		if _, ok := byKind["js_language_branch"][want]; !ok {
			t.Fatalf("missing js_language_branch for %q; warnings=%v", want, all)
		}
	}
	for _, absent := range []string{"Role branch eng", "Role branch 中文", "Role set eng", "Role set 中文"} {
		for kind, texts := range byKind {
			if w, ok := texts[absent]; ok {
				t.Fatalf("unexpected %s finding for %q: %+v", kind, absent, w)
			}
		}
	}
}
