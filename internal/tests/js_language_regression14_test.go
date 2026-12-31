package tests

import (
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageRegression14Scan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	js := `const lang = navigator.language
const labels = { zh: true, en: true }
const a = Object.keys(labels).includes(lang) ? '中文 keys includes' : 'English keys includes'
const b = Object.keys(labels).some((k) => k === lang) ? '中文 keys some' : 'English keys some'
const c = labels[lang] ? '中文 bool map exists' : 'English bool map exists'
const other = { a: true, b: false }
const d = other[lang] ? 'Not locale bool map' : 'Other bool fallback'
const e = Object.keys(other).includes(lang) ? 'Not locale keys includes' : 'Other keys fallback'
function f() { if (Object.keys(labels).includes(lang)) return '中文 keys branch'; return 'English keys branch' }
function g() { if (labels[lang]) return '中文 map branch'; return 'English map branch' }
const optBracket = labels?.[lang] ? '中文 opt bracket' : 'English opt bracket'
const aliasObj = labels
const aliasKeys = Object.keys(aliasObj).includes(lang) ? '中文 alias keys' : 'English alias keys'
const frozenObj = Object.freeze({ zh: true, en: true })
const frozenBracket = frozenObj[lang] ? '中文 frozen bracket' : 'English frozen bracket'
const inlineObj = ({ zh: true, en: true })[lang] ? '中文 inline obj' : 'English inline obj'
const nullCmp = labels[lang] != null ? '中文 null cmp' : 'English null cmp'
const memberCheck = labels[lang]?.label ? '中文 member check' : 'English member check'
const lengthCheck = labels[lang.length] ? '中文 length check' : 'English length check'
const otherOpt = other?.[lang] ? 'Not locale opt bracket' : 'Other fallback opt'
`
	libWriteFile(t, filepath.Join(root, "web", "src", "Regression14.js"), js)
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
		"中文 keys includes", "English keys includes",
		"中文 keys some", "English keys some",
		"中文 bool map exists", "English bool map exists",
		"中文 opt bracket", "English opt bracket", "中文 alias keys", "English alias keys",
		"中文 frozen bracket", "English frozen bracket", "中文 inline obj", "English inline obj",
	} {
		if _, ok := byKind["js_language_ternary"][want]; !ok {
			t.Fatalf("missing js_language_ternary for %q; warnings=%v", want, all)
		}
	}
	for _, want := range []string{
		"中文 keys branch", "English keys branch", "中文 map branch", "English map branch",
	} {
		if _, ok := byKind["js_language_branch"][want]; !ok {
			t.Fatalf("missing js_language_branch for %q; warnings=%v", want, all)
		}
	}
	for _, absent := range []string{
		"Not locale bool map", "Other bool fallback", "Not locale keys includes", "Other keys fallback",
		"中文 null cmp", "English null cmp", "中文 member check", "English member check",
		"中文 length check", "English length check", "Not locale opt bracket", "Other fallback opt",
	} {
		for kind, texts := range byKind {
			if w, ok := texts[absent]; ok {
				t.Fatalf("unexpected %s finding for %q: %+v", kind, absent, w)
			}
		}
	}
}
