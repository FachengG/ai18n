package tests

import (
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageRegression12Scan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	js := `const lang = navigator.language
const otherMap = new Map([['a', 'A'], ['b', 'B']])
const n = otherMap.has(lang) ? 'Not locale other map' : 'Fallback other map'
const allowed = new Set(['read', 'write'])
const o = allowed.has(lang) ? 'Can write data' : 'Read only'
const labels = { zh: true, en: true }
const p = (lang in labels) ? '中文 in operator' : 'English in operator'
const q = Object.hasOwn(labels, lang) ? '中文 hasOwn' : 'English hasOwn'
const q2 = Object.prototype.hasOwnProperty.call(labels, lang) ? '中文 hasOwnProperty' : 'English hasOwnProperty'
const arr = ['zh', 'en']
const r = arr.includes(lang) ? '中文 includes' : 'English includes'
const map = new Map([['zh', 'zh'], ['en', 'en']])
const s = map.has(lang) ? '中文 map has' : 'English map has'
function f1() { if (lang in labels) return '中文 in branch'; return 'English in branch' }
function f2() { if (Object.hasOwn(labels, lang)) return '中文 hasOwn branch'; return 'English hasOwn branch' }
const negObj = { a: true, b: true }; const neg = (lang in negObj) ? '非语言 in' : 'Fallback in'
const negArr = ['a', 'b']; const neg2 = negArr.includes(lang) ? '非语言 includes' : 'Fallback includes'
const negSet = new Set(['a', 'b']); const neg3 = negSet.has(lang) ? '非语言 set' : 'Fallback set'
const hOwnTS = Object.hasOwn(labels as Record<string, boolean>, lang) ? '中文 hasOwnTS' : 'English hasOwnTS'
const hOwnComment = Object.hasOwn(/* c */ labels, lang) ? '中文 hasOwnComment' : 'English hasOwnComment'
const inBang = lang in labels! ? '中文 in bang' : 'English in bang'
const hasOwnAnd = Object.hasOwn(labels, lang) && 'HasOwn and branch'
const singleArr = ['EN-US']; const singlePick = singleArr.includes(lang) ? '中文 single' : 'English single'
const kIn = (k in labels) ? '非语言 k in' : 'Fallback k in'
`
	libWriteFile(t, filepath.Join(root, "web", "src", "Regression12.js"), js)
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
		"中文 in operator", "English in operator",
		"中文 hasOwn", "English hasOwn",
		"中文 hasOwnProperty", "English hasOwnProperty",
		"中文 includes", "English includes",
		"中文 map has", "English map has",
		"中文 hasOwnTS", "English hasOwnTS", "中文 hasOwnComment", "English hasOwnComment",
		"中文 in bang", "English in bang", "中文 single", "English single",
	} {
		if _, ok := byKind["js_language_ternary"][want]; !ok {
			t.Fatalf("missing js_language_ternary for %q; warnings=%v", want, all)
		}
	}
	for _, want := range []string{
		"中文 in branch", "English in branch", "中文 hasOwn branch", "English hasOwn branch",
		"HasOwn and branch",
	} {
		if _, ok := byKind["js_language_branch"][want]; !ok {
			t.Fatalf("missing js_language_branch for %q; warnings=%v", want, all)
		}
	}
	for _, absent := range []string{
		"Not locale other map", "Fallback other map", "Can write data", "Read only",
		"非语言 in", "Fallback in", "非语言 includes", "Fallback includes", "非语言 set", "Fallback set",
		"非语言 k in", "Fallback k in",
	} {
		for kind, texts := range byKind {
			if w, ok := texts[absent]; ok {
				t.Fatalf("unexpected %s finding for %q: %+v", kind, absent, w)
			}
		}
	}
}
