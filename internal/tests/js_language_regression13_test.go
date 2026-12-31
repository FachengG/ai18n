package tests

import (
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageRegression13Scan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	js := `const lang = navigator.language
const lower = lang.toLowerCase()
const d1 = lower === 'zh' ? '中文 lower eq' : 'English lower eq'
const d2 = lower.startsWith('zh') ? '中文 lower starts' : 'English lower starts'
const stored = localStorage.getItem('language')
const d3 = stored === 'zh' ? '中文 stored var' : 'English stored var'
const arr = ['zh', 'en']
const a1 = arr.indexOf(lang) !== -1 ? '中文 indexOf var' : 'English indexOf var'
const a2 = arr.find((x) => x === lang) ? '中文 find var' : 'English find var'
const a3 = arr.findIndex((x) => x === lang) >= 0 ? '中文 findIndex var' : 'English findIndex var'
const a4 = arr.every((x) => x !== lang) ? '中文 every var' : 'English every var'
const a5 = arr.some((x) => x === lang) ? '中文 some var' : 'English some var'
const labels = { zh: true, en: true }
const h = labels.hasOwnProperty(lang) ? '中文 direct hasOwnProperty' : 'English direct hasOwnProperty'
const negLabels = { a: true, b: true }
const hn = negLabels.hasOwnProperty(lang) ? '非语言 hasOwnProperty' : 'Fallback hp'
const negArr = ['a', 'b']
const an = negArr.find(x => x === lang) ? '非语言 find' : 'Fallback find'
const negStored = other.getItem('theme')
const dn = negStored === 'zh' ? '非语言 stored' : 'Fallback stored'
`
	libWriteFile(t, filepath.Join(root, "web", "src", "Regression13.ts"), js)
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
		"中文 lower eq", "English lower eq", "中文 lower starts", "English lower starts",
		"中文 stored var", "English stored var",
		"中文 indexOf var", "English indexOf var", "中文 find var", "English find var",
		"中文 findIndex var", "English findIndex var", "中文 every var", "English every var",
		"中文 some var", "English some var",
		"中文 direct hasOwnProperty", "English direct hasOwnProperty",
	} {
		if _, ok := byKind["js_language_ternary"][want]; !ok {
			t.Fatalf("missing js_language_ternary for %q; warnings=%v", want, all)
		}
	}
	for _, absent := range []string{
		"非语言 hasOwnProperty", "Fallback hp", "非语言 find", "Fallback find",
		"非语言 stored", "Fallback stored",
	} {
		for kind, texts := range byKind {
			if w, ok := texts[absent]; ok {
				t.Fatalf("unexpected %s finding for %q: %+v", kind, absent, w)
			}
		}
	}
}
