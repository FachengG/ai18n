package tests

import (
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageRegression10Scan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	js := `const lang = navigator.language
const map = new Map([['zh', '中文 map'], ['en', 'English map']])
const a = map?.get(lang)
const b = map.get?.(lang)
const c = new Map([['zh', '中文 union chained'], ['en', 'English union chained']])?.get(lang)
const d = Object.fromEntries(Object.entries({ zh: '中文 entries', en: 'English entries' }))[lang]
const e = map.get(String(lang))
const f = map.get((lang || 'en').toLowerCase())
const g = map?.get?.(String(lang))
const h = map.get?.((lang || 'en').toLowerCase())
const neg = new Map([['a', 'Hello there'], ['b', 'Goodbye there']]).get(key)
const css = new Map([['zh', 'btn-primary'], ['en', 'btn-secondary']]).get(lang)
`
	libWriteFile(t, filepath.Join(root, "web", "src", "Regression10.js"), js)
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
		"中文 map", "English map", "中文 union chained", "English union chained",
		"中文 entries", "English entries",
	} {
		if _, ok := byKind["js_language_map"][want]; !ok {
			t.Fatalf("missing js_language_map for %q; warnings=%v", want, all)
		}
	}
	for _, absent := range []string{"Hello there", "Goodbye there", "btn-primary", "btn-secondary"} {
		for kind, texts := range byKind {
			if w, ok := texts[absent]; ok {
				t.Fatalf("unexpected %s finding for %q: %+v", kind, absent, w)
			}
		}
	}
}

func TestJSLanguageRegression10DistinctMaps(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	js := `const lang = navigator.language
const mapA = new Map([['zh', '中文 A'], ['en', 'English A']])
const a = mapA?.get(lang)
const mapB = new Map([['zh', '中文 B'], ['en', 'English B']])
const b = mapB.get?.(lang)
const mapC = new Map([['zh', '中文 C'], ['en', 'English C']])
const c = mapC.get(String(lang))
const mapD = new Map([['zh', '中文 D'], ['en', 'English D']])
const d = mapD.get((lang || 'en').toLowerCase())
const mapE = new Map([['zh', '中文 E'], ['en', 'English E']])
const e = mapE?.get?.(String((lang || 'en').toLowerCase()))
const mapP = new Map([['zh', '中文 P'], ['en', 'English P']]); (mapP).get(lang)
const mapQ = new Map([['zh', '中文 Q'], ['en', 'English Q']]); (mapQ as Map<string, string>).get(lang)
const mapR = new Map([['zh', '中文 R'], ['en', 'English R']]); (mapR!).get(lang)
const mapS = (new Map([['zh', '中文 S'], ['en', 'English S']])); mapS.get(lang)
(new Map([['zh', '中文 T'], ['en', 'English T']])).get(lang)
const mapK = new Map([['zh', '中文 K'], ['en', 'English K']]); mapK?./* c */get(lang)
const mapO = new Map([['zh', '中文 O'], ['en', 'English O']]); const o = mapO.get(lang // trailing
)
const mapG = new Map([['zh', '中文 G'], ['en', 'English G']]); mapG.get((lang || 'en') /* c */ .toLowerCase()); mapG.get(String /* c */ (lang)); mapG.get(<string>lang)
`
	libWriteFile(t, filepath.Join(root, "web", "src", "Distinct.js"), js)
	m.ScanDirs = []string{"web"}
	report, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	got := map[string]bool{}
	for _, w := range report.Warnings {
		if w.Kind == "js_language_map" {
			got[w.Text] = true
		}
	}
	for _, ch := range []string{"A", "B", "C", "D", "E", "P", "Q", "R", "S", "T", "K", "O", "G"} {
		for _, text := range []string{"中文 " + ch, "English " + ch} {
			if !got[text] {
				t.Fatalf("missing js_language_map for %q; warnings=%+v", text, report.Warnings)
			}
		}
	}
}
