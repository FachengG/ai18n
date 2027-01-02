package tests

import (
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestJSLanguageFollowup9Scan(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	js := `let declared
if (lang === 'zh') declared = '中文 declared assignment'; else declared = 'English declared assignment'
const a = Object.fromEntries(new Map([['zh', '中文 fromEntries Map'], ['en', 'English fromEntries Map']]))
const b = new Map([['zh', '中文 new Map'], ['en', 'English new Map']])
const picked = b.get(lang)
const direct = new Map([['zh', '中文 direct Map'], ['en', 'English direct Map']]).get(navigator.language)
const c = Object.fromEntries([['zh', { title: '中文 nested value' }], ['en', { title: 'English nested value' }]])
const unused = new Map([['zh', 'Unused zh'], ['en', 'Unused en']])
const wrong = new Map([['zh', 'Role zh'], ['en', 'Role en']])
const wrongPick = wrong.get(role)
const tech = new Map([['zh', 'zh-CN'], ['en', 'en-US']])
const techPick = tech.get(lang)
const css = Object.fromEntries([['zh', 'btn-primary'], ['en', 'btn-secondary']])
const nonLocale = Object.fromEntries([['a', 'Hello there'], ['b', 'Goodbye there']])
const tsF1 = Object.fromEntries([['zh', '中文 f1'], ['en', 'English f1']] as const)
const tsF2 = Object.fromEntries(new Map([['zh', '中文 f2'], ['en', 'English f2']] as const))
const m3 = new Map<string, string>([['zh', '中文 m3'], ['en', 'English m3']]); m3.get(lang)
const m4 = new Map([['zh', '中文 m4'], ['en', 'English m4']] as const); m4.get(lang)
const m5 = new Map([['zh', '中文 m5'], ['en', 'English m5']] satisfies [string, string][]); m5.get(lang)
const m6: Map<string, string> = new Map([['zh', '中文 m6'], ['en', 'English m6']]); m6.get(lang)
new Map([['zh', '中文 m7'], ['en', 'English m7']])!.get(lang)
Object.fromEntries<string>([['zh', '中文 f12'], ['en', 'English f12']])
const dComment = new Map /* m */ ([['zh', '中文 d'], ['en', 'English d']]); dComment.get(lang)
const kComment = /* c */ new Map([['zh', '中文 k'], ['en', 'English k']]); kComment.get(lang)
const iComment = new Map([['zh', '中文 i'], ['en', 'English i']]); iComment /* c */ .get(lang)
new Map([['zh', '中文 j'], ['en', 'English j']]) /* c */ .get(lang)
const regexOnly = new Map([['zh', 'Regex zh'], ['en', 'Regex en']]); const rk = /regexOnly\.get\(lang\)/
const box = {}; box.m = new Map([['zh', '中文 boxm'], ['en', 'English boxm']]); box.m.get(lang)
Object.fromEntries([['zh', { items: [{ label: '中文数组标签' }] }], ['en', { items: [{ label: 'English array label' }] }]])
Object.fromEntries([['zh', { meta: { list: [1, { inner: '中文 inner' }] } }], ['en', { meta: { list: [1, { inner: 'English inner' }] } }]])
if (lang === 'zh') { handler = class { text() { return '中文 class method' } } } else { handler = class { text() { return 'English class method' } } }
const sp = new Map([...basePairs, ['zh', '中文 sp'], ['en', 'English sp']]); sp.get(lang)
Object.fromEntries([...basePairs, ['zh', '中文 hs'], ['en', 'English hs']])
const shadowE = new Map([['zh', 'Shadow zh'], ['en', 'Shadow en']])
function shadow(e) { return e.get(lang) }
const f10 = Object.fromEntries(new Map<string, string>([['zh', '中文 f10'], ['en', 'English f10']]))
const f9 = Object.fromEntries(new Map<string, string>([['zh', '中文 f9'], ['en', 'English f9']] as const))
const outerB = new Map([['zh', 'Outer b zh'], ['en', 'Outer b en']]); const cb = (b) => b.get(lang)
const outerC = new Map([['zh', 'Outer c zh'], ['en', 'Outer c en']]); function destr({ c }) { return c.get(lang) }
const outerD = new Map([['zh', 'Outer d zh'], ['en', 'Outer d en']]); function local() { const d = other; return d.get(lang) }
const outerX = new Map([['zh', 'Outer r zh'], ['en', 'Outer r en']]); outerX.get(r)
const fallbackY = new Map([['zh', '中文 y'], ['en', 'English y']]); const q1 = fallbackY.get(lang || 'en'); const q2 = fallbackY.get(lang!); const q3 = fallbackY.get(/* lang */ lang)
`
	libWriteFile(t, filepath.Join(root, "web", "src", "Followup9.ts"), js)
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
	for _, want := range []string{"中文 declared assignment", "English declared assignment"} {
		if _, ok := byKind["js_language_branch"][want]; !ok {
			t.Fatalf("missing js_language_branch for %q; warnings=%v", want, all)
		}
	}
	for _, want := range []string{
		"中文 fromEntries Map", "English fromEntries Map",
		"中文 new Map", "English new Map",
		"中文 direct Map", "English direct Map",
		"中文 nested value", "English nested value",
		"中文 f1", "English f1", "中文 f2", "English f2",
		"中文 m3", "English m3", "中文 m4", "English m4", "中文 m5", "English m5",
		"中文 m6", "English m6", "中文 m7", "English m7", "中文 f12", "English f12",
		"中文 d", "English d", "中文 k", "English k", "中文 i", "English i", "中文 j", "English j",
		"中文 boxm", "English boxm", "中文数组标签", "English array label", "中文 inner", "English inner",
		"中文 sp", "English sp", "中文 hs", "English hs",
		"中文 f10", "English f10", "中文 f9", "English f9", "中文 y", "English y",
	} {
		if _, ok := byKind["js_language_map"][want]; !ok {
			t.Fatalf("missing js_language_map for %q; warnings=%v", want, all)
		}
	}
	for _, absent := range []string{
		"Unused zh", "Unused en", "Role zh", "Role en", "zh-CN", "en-US",
		"btn-primary", "btn-secondary", "Hello there", "Goodbye there",
		"Regex zh", "Regex en", "中文 class method", "English class method", "Shadow zh", "Shadow en",
		"Outer b zh", "Outer b en", "Outer c zh", "Outer c en", "Outer d zh", "Outer d en", "Outer r zh", "Outer r en",
	} {
		for kind, texts := range byKind {
			if w, ok := texts[absent]; ok {
				t.Fatalf("unexpected %s finding for %q: %+v", kind, absent, w)
			}
		}
	}
}
