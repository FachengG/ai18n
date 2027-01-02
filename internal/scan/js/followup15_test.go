package js

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/FachengG/ai18n/internal/scan"
)

func findingsByKind(fs []scan.Finding, kind string) []scan.Finding {
	var out []scan.Finding
	for _, f := range fs {
		if f.Kind == kind {
			out = append(out, f)
		}
	}
	return out
}

func countByLine(fs []scan.Finding, kind string) map[int]int {
	out := map[int]int{}
	for _, f := range fs {
		if f.Kind == kind {
			out[f.Line]++
		}
	}
	return out
}

func textsAtLine(fs []scan.Finding, line int) []string {
	var out []string
	for _, f := range fs {
		if f.Line == line {
			out = append(out, f.Text)
		}
	}
	return out
}

func TestFollowup15MapSetAssignedAfterDeclaration(t *testing.T) {
	src := `const lang = navigator.language
let late
late = new Map([['zh', '中文 late map'], ['en', 'English late map']])
const got = late.get(lang)
let lateSet
lateSet = new Set(['zh', 'en'])
const hasLang = lateSet.has(lang) ? '中文 late set' : 'English late set'
let reassigned = new Map([['zh', '中文 initial'], ['en', 'English initial']])
reassigned = new Map([['zh', '中文 second'], ['en', 'English second']])
const gotRe = reassigned.get(lang)
`
	fs, err := ScanFile("map_assign.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := countByLine(fs, scan.KindJSLanguageMap), map[int]int{3: 2, 8: 2, 9: 2}; !equalIntMaps(got, want) {
		t.Fatalf("map findings by line = %v, want %v (%+v)", got, want, fs)
	}
	if got, want := countByLine(fs, scan.KindJSLanguageTernary), map[int]int{7: 2}; !equalIntMaps(got, want) {
		t.Fatalf("ternary findings by line = %v, want %v (%+v)", got, want, fs)
	}
	if got := textsAtLine(fs, 3); len(got) != 2 || !containsAll(got, "中文 late map", "English late map") {
		t.Fatalf("line 3 map texts = %v", got)
	}
	if got := textsAtLine(fs, 7); len(got) != 2 || !containsAll(got, "中文 late set", "English late set") {
		t.Fatalf("line 7 ternary texts = %v", got)
	}
	if got := textsAtLine(fs, 8); len(got) != 2 || !containsAll(got, "中文 initial", "English initial") {
		t.Fatalf("line 8 map texts = %v", got)
	}
	if got := textsAtLine(fs, 9); len(got) != 2 || !containsAll(got, "中文 second", "English second") {
		t.Fatalf("line 9 map texts = %v", got)
	}
}

func TestFollowup15JSXInJSFallbackAndVueScript(t *testing.T) {
	src := "export function App() {\n  return <div title=\"Save changes\">Hello world</div>\n}\n"
	for _, name := range []string{"jsx_in_js.js", "jsx_in_js.mjs", "jsx_in_js.cjs", "jsx_in_js.jsx"} {
		fs, err := ScanFile(name, "."+strings.TrimPrefix(name, "jsx_in_js."), src)
		if err != nil {
			t.Fatal(err)
		}
		if len(findingsByKind(fs, scan.KindJSParseError)) != 0 {
			t.Fatalf("%s emitted parse error: %+v", name, fs)
		}
		if got := textsAtLine(fs, 2); !containsAll(got, "Save changes", "Hello world") {
			t.Fatalf("%s line 2 texts = %v, want jsx attribute/text (%+v)", name, got, fs)
		}
	}
	for _, lang := range []string{"jsx", "tsx"} {
		vue := "<template>\n  <p>{{ lang === 'zh' ? '中文模板' : 'English template' }}</p>\n</template>\n" +
			"<script setup lang=\"" + lang + "\">\nconst lang = navigator.language\nconst el = <div title=\"Vue JSX\">Hello JSX</div>\nconst msg = lang === 'zh' ? '中文脚本' : 'English script'\n</script>\n"
		fs, err := ScanFile("script-"+lang+".vue", ".vue", vue)
		if err != nil {
			t.Fatal(err)
		}
		if got := findingsByKind(fs, scan.KindJSParseError); len(got) != 0 {
			t.Fatalf("lang=%s parse errors: %+v", lang, got)
		}
		all := map[string]bool{}
		for _, f := range fs {
			all[f.Kind+":"+f.Text] = true
		}
		for _, want := range []string{
			scan.KindJSXAttribute + ":Vue JSX",
			scan.KindJSXText + ":Hello JSX",
			scan.KindJSLanguageTernary + ":中文脚本",
			scan.KindJSLanguageTernary + ":English script",
		} {
			if !all[want] {
				t.Fatalf("lang=%s missing %q; findings=%+v", lang, want, fs)
			}
		}
	}
}

func TestFollowup15NestedTernaryLiterals(t *testing.T) {
	src := `const lang = navigator.language
const ready = true
const a = lang === 'zh' ? (ready ? '中文就绪' : '中文等待') : 'English ready'
const b = lang === 'zh' ? ready ? '中文就绪2' : '中文等待2' : 'English ready2'
function branch() { if (lang === 'zh') return ready ? '中文分支就绪' : '中文分支等待'; return 'English branch ready' }
`
	fs, err := ScanFile("nested_ternary.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := countByLine(fs, scan.KindJSLanguageTernary), map[int]int{3: 3, 4: 3}; !equalIntMaps(got, want) {
		t.Fatalf("ternary counts = %v, want %v (%+v)", got, want, fs)
	}
	if got, want := countByLine(fs, scan.KindJSLanguageBranch), map[int]int{5: 3}; !equalIntMaps(got, want) {
		t.Fatalf("branch counts = %v, want %v (%+v)", got, want, fs)
	}
	if got := textsAtLine(fs, 3); !containsAll(got, "中文就绪", "中文等待", "English ready") {
		t.Fatalf("line 3 texts = %v", got)
	}
	if got := textsAtLine(fs, 5); !containsAll(got, "中文分支就绪", "中文分支等待", "English branch ready") {
		t.Fatalf("line 5 texts = %v", got)
	}

	vue := `<template>
  <p>{{ lang === 'zh' ? (ready ? '中文就绪' : '中文等待') : 'English ready' }}</p>
</template>
<script setup>
const lang = navigator.language
const ready = true
</script>
`
	vfs, err := ScanFile("nested_ternary.vue", ".vue", vue)
	if err != nil {
		t.Fatal(err)
	}
	if got := textsAtLine(vfs, 2); len(got) != 3 || !containsAll(got, "中文就绪", "中文等待", "English ready") {
		t.Fatalf("Vue template nested ternary texts = %v, want 3 (%+v)", got, vfs)
	}

	// Nested language-conditioned ternaries are reported once by their own
	// walk and not duplicated by the outer branch collection.
	nestedLang := "const lang = navigator.language\n" +
		"const x = lang === 'zh' ? (lang === 'ja' ? '日本語' : 'English inner') : '中文 outer'\n"
	nfs, err := ScanFile("nested-language.js", ".js", nestedLang)
	if err != nil {
		t.Fatal(err)
	}
	if got := countByLine(nfs, scan.KindJSLanguageTernary)[2]; got != 3 {
		t.Fatalf("nested language ternary findings on line 2 = %d, want 3 (%+v)", got, nfs)
	}
}

func TestFollowup15LogicalOrSubjects(t *testing.T) {
	src := `const lang = navigator.language
const a = (window.foo || navigator.language) === 'zh' ? '中文 or subject' : 'English or subject'
const saved = window.savedPref
const active = saved || navigator.language
const b = active === 'zh' ? '中文 active or' : 'English active or'
const arr = ['zh', 'en']
const c = arr.includes(window.foo || lang) ? '中文 includes or' : 'English includes or'
const map = new Map([['zh', '中文 map or'], ['en', 'English map or']])
const d = map.get(window.foo || lang)
`
	fs, err := ScanFile("or_subject.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := countByLine(fs, scan.KindJSLanguageTernary), map[int]int{2: 2, 5: 2, 7: 2}; !equalIntMaps(got, want) {
		t.Fatalf("ternary counts = %v, want %v (%+v)", got, want, fs)
	}
	if got, want := countByLine(fs, scan.KindJSLanguageMap), map[int]int{8: 2}; !equalIntMaps(got, want) {
		t.Fatalf("map counts = %v, want %v (%+v)", got, want, fs)
	}

	nullish := `const lang = navigator.language
const a = (window.foo ?? navigator.language) === 'zh' ? '中文 nullish' : 'English nullish'
const arr = ['zh', 'en']
const b = arr.includes(window.foo ?? lang) ? '中文 includes nullish' : 'English includes nullish'
const map = new Map([['zh', '中文 map nullish'], ['en', 'English map nullish']])
const c = map.get(window.foo ?? lang)
`
	nfs, err := ScanFile("nullish_subject.js", ".js", nullish)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := countByLine(nfs, scan.KindJSLanguageTernary), map[int]int{2: 2, 4: 2}; !equalIntMaps(got, want) {
		t.Fatalf("nullish ternary counts = %v, want %v (%+v)", got, want, nfs)
	}
	if got, want := countByLine(nfs, scan.KindJSLanguageMap), map[int]int{5: 2}; !equalIntMaps(got, want) {
		t.Fatalf("nullish map counts = %v, want %v (%+v)", got, want, nfs)
	}
}

func TestFollowup15ParseErrorLocations(t *testing.T) {
	js := `const a = 1
const b = 2
const lang = navigator.language
const ok = lang === 'zh' ? '中文正常' : 'English normal'
const broken = {
  x: 1,
  y: (
`
	fs, err := ScanFile("parse_error.js", ".js", js)
	if err != nil {
		t.Fatal(err)
	}
	errs := findingsByKind(fs, scan.KindJSParseError)
	if len(errs) != 1 {
		t.Fatalf("js parse errors = %+v, want 1", errs)
	}
	f := errs[0]
	if f.Line != 8 || f.StartByte != len(js) || f.EndByte != len(js) {
		t.Fatalf("js parse error location line=%d span=[%d:%d], want line 8 at EOF %d: %+v", f.Line, f.StartByte, f.EndByte, len(js), f)
	}
	if !strings.Contains(f.Message, "(8:1)") || strings.Contains(f.Message, "#template") || strings.Contains(f.Message, "#script") {
		t.Fatalf("js parse error message = %q", f.Message)
	}

	vue := `<template>
  <p>{{ lang === 'zh' ? '中文正常' : 'English normal' }}</p>
  <p>{{ foo(1 2) }}</p>
  <p>{{ foo( }}</p>
</template>
<script setup>
const lang = navigator.language
const a = 1
const b = 2
const broken = (
</script>
`
	vfs, err := ScanFile("parse_error.vue", ".vue", vue)
	if err != nil {
		t.Fatal(err)
	}
	verrs := findingsByKind(vfs, scan.KindJSParseError)
	if len(verrs) != 3 {
		t.Fatalf("vue parse errors = %+v, want 3", verrs)
	}
	wantLines := []int{3, 4, 11}
	wantOffsets := []int{
		strings.Index(vue, "1 2") + 2,
		strings.Index(vue, "foo( }}") + 5,
		strings.Index(vue, "</script>"),
	}
	for i, f := range verrs {
		if f.Line != wantLines[i] {
			t.Errorf("vue parse error %d line = %d, want %d: %+v", i, f.Line, wantLines[i], f)
		}
		if f.StartByte != wantOffsets[i] || f.EndByte != wantOffsets[i] {
			t.Errorf("vue parse error %d span = [%d:%d], want %d: %+v", i, f.StartByte, f.EndByte, wantOffsets[i], f)
		}
		lineStart := strings.LastIndex(vue[:wantOffsets[i]], "\n") + 1
		col := wantOffsets[i] - lineStart + 1
		marker := fmt.Sprintf("(%d:%d)", wantLines[i], col)
		if !strings.Contains(f.Message, marker) {
			t.Errorf("vue parse error message missing exact %s: %q", marker, f.Message)
		}
		if strings.Contains(f.Message, "#template") || strings.Contains(f.Message, "#script") {
			t.Errorf("vue parse error leaks pseudo path: %q", f.Message)
		}
	}
	if got := textsAtLine(vfs, 2); !containsAll(got, "中文正常", "English normal") {
		t.Fatalf("valid template expression findings lost: %v (%+v)", got, vfs)
	}
}

func TestFollowup15SelfClosingVueBlocks(t *testing.T) {
	for _, block := range []string{
		"<script src=\"./i18n.js\" />",
		"<style src=\"./a.css\" />",
	} {
		src := "<template>\n  <p>{{ lang === 'zh' ? '中文正常' : 'English normal' }}</p>\n</template>\n" +
			block + "\n<script setup>\nconst lang = navigator.language\nconst msg = lang === 'zh' ? '中文脚本' : 'English script'\n</script>\n"
		fs, err := ScanFile("selfclose.vue", ".vue", src)
		if err != nil {
			t.Fatal(err)
		}
		if got := findingsByKind(fs, scan.KindJSParseError); len(got) != 0 {
			t.Fatalf("%s emitted parse errors: %+v", block, got)
		}
		if got, want := countByLine(fs, scan.KindJSLanguageTernary), map[int]int{2: 2, 7: 2}; !equalIntMaps(got, want) {
			t.Fatalf("%s ternary counts = %v, want %v (%+v)", block, got, want, fs)
		}
	}
}

func TestFollowup15MixedJSXAndVueText(t *testing.T) {
	jsx := `export function App({ name }) {
  return (
    <div>
      <p>Hello {name}</p>
      <p>{name} saves</p>
      <p>Hello {name} and welcome</p>
      <p>Plain text only</p>
    </div>
  )
}
`
	fs, err := ScanFile("mixed_text.jsx", ".jsx", jsx)
	if err != nil {
		t.Fatal(err)
	}
	jsxText := findingsByKind(fs, scan.KindJSXText)
	if len(jsxText) != 5 {
		t.Fatalf("JSX mixed text findings = %+v, want 5", jsxText)
	}
	for line, want := range map[int][]string{
		4: {"Hello"},
		5: {"saves"},
		6: {"Hello", "and welcome"},
		7: {"Plain text only"},
	} {
		if got := textsAtLine(jsxText, line); !containsAll(got, want...) || len(got) != len(want) {
			t.Fatalf("JSX line %d texts = %v, want %v", line, got, want)
		}
	}

	vue := `<template>
  <div>
    <p>Hello {{ name }}</p>
    <p>{{ name }} saves</p>
    <p>Hello {{ name }} and welcome</p>
    <p>Plain text only</p>
  </div>
</template>
`
	vfs, err := ScanFile("mixed_text.vue", ".vue", vue)
	if err != nil {
		t.Fatal(err)
	}
	vueText := findingsByKind(vfs, scan.KindJSXText)
	if len(vueText) != 5 {
		t.Fatalf("Vue mixed text findings = %+v, want 5", vueText)
	}
	for line, want := range map[int][]string{
		3: {"Hello"},
		4: {"saves"},
		5: {"Hello", "and welcome"},
		6: {"Plain text only"},
	} {
		if got := textsAtLine(vueText, line); !containsAll(got, want...) || len(got) != len(want) {
			t.Fatalf("Vue line %d texts = %v, want %v", line, got, want)
		}
	}
}

func TestFollowup15DecodedEscapedLiterals(t *testing.T) {
	src := "const lang = navigator.language\n" +
		"const a = lang === 'zh' ? 'Caf\\u00e9 break' : 'English unicode escape'\n" +
		"const b = lang === 'zh' ? 'It\\'s here' : 'English quote'\n" +
		"const c = lang === 'zh' ? `Caf\\u00e9 template` : `English template`\n" +
		"const map = ({ zh: 'Caf\\u00e9 map', en: 'English map' })[lang]\n" +
		"function f() { if (lang === 'en') return 'It\\'s branch'; return 'English branch' }\n"
	fs, err := ScanFile("escapes.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]scan.Finding{}
	for _, f := range fs {
		all[f.Kind+"\x00"+f.Text] = f
	}
	for _, tc := range []struct {
		kind string
		text string
		sug  string
	}{
		{scan.KindJSLanguageTernary, "Café break", `ain add "Café break"`},
		{scan.KindJSLanguageTernary, "It's here", `ain add "It's here"`},
		{scan.KindJSLanguageTernary, "Café template", `ain add "Café template"`},
		{scan.KindJSLanguageMap, "Café map", `ain add "Café map"`},
		{scan.KindJSLanguageBranch, "It's branch", `ain add "It's branch"`},
	} {
		f, ok := all[tc.kind+"\x00"+tc.text]
		if !ok {
			t.Errorf("missing decoded finding %s %q; findings=%+v", tc.kind, tc.text, fs)
			continue
		}
		if !strings.Contains(f.Suggestion, tc.sug) {
			t.Errorf("%s %q suggestion = %q, want %q", tc.kind, tc.text, f.Suggestion, tc.sug)
		}
		if strings.Contains(f.Suggestion, `\\u`) || strings.Contains(f.Suggestion, `\\'`) {
			t.Errorf("%s %q suggestion keeps raw escape: %q", tc.kind, tc.text, f.Suggestion)
		}
	}
}

func equalIntMaps(a, b map[int]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func containsAll(items []string, wants ...string) bool {
	set := map[string]bool{}
	for _, item := range items {
		set[item] = true
	}
	for _, want := range wants {
		if !set[want] {
			return false
		}
	}
	return true
}

func TestFollowup15SuggestionShellRoundTrip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell quoting test")
	}
	values := []string{
		"Café break",
		"It's here",
		"Costs $5 today",
		"Tick `cmd` text",
		"K11 total ${amount} items",
		`quote "double" and 'single'`,
		`back\slash`,
		"line1\nline2",
		"tab\there",
		"bell\x07 vt\x0b bs\x08 ff\x0c cr\r end",
	}
	for _, value := range values {
		quoted := quoteForSuggestion(value)
		out, err := exec.Command("/bin/sh", "-c", "printf '%s' "+quoted).Output()
		if err != nil {
			t.Fatalf("shell quote %q (%s): %v", value, quoted, err)
		}
		if string(out) != value {
			t.Errorf("shell quote round-trip for %q via %s = %q", value, quoted, string(out))
		}
	}
	nulQuoted := quoteForSuggestion("x\x00y")
	if strings.ContainsRune(nulQuoted, 0) || !strings.Contains(nulQuoted, `\0`) {
		t.Errorf("NUL must not be emitted raw; got %q", nulQuoted)
	}
}

func TestFollowup15EscapedClassificationAndDecoderEdges(t *testing.T) {
	src := "const lang = navigator.language\n" +
		"const a = lang === 'zh' ? '\\x7ah-CN' : 'English branch copy'\n" +
		"const map = ({ zh: 'U\\x53D', en: 'G\\x45T' })[lang]\n" +
		"const t = lang === 'zh' ? 'H\\x48:mm' : 'English time copy'\n" +
		"const cls = lang === 'zh' ? 'b\\x74n-primary' : 'btn-secondary'\n" +
		"const keep = lang === 'en' ? `K11 total \\${amount} items` : t('k')\n" +
		"const nulT = lang === 'zh' ? `Null \\0 ${name} end` : 'English null copy'\n" +
		"const smile = lang === 'zh' ? `Smile \\uD83D\\u{DE00} now` : 'English smile copy'\n"
	fs, err := ScanFile("escaped_edges.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	seenText := map[string]bool{}
	for _, f := range fs {
		seenText[f.Text] = true
		for _, filtered := range []string{"zh-CN", "USD", "GET", "HH:mm", "btn-primary", "btn-secondary"} {
			if f.Text == filtered || strings.Contains(f.Text, filtered) {
				t.Errorf("escaped technical value %q was reported: %+v", filtered, f)
			}
		}
	}
	for _, want := range []string{
		"English branch copy",
		"English time copy",
		"K11 total ${amount} items",
		"Null \x00 ${name} end",
		"Smile 😀 now",
	} {
		if !seenText[want] {
			t.Errorf("missing expected decoded finding text %q; findings=%+v", want, fs)
		}
	}
	// Escaped-only interpolation suggestion must shell-escape $ for the shell.
	for _, f := range fs {
		if f.Text == "K11 total ${amount} items" {
			if !strings.Contains(f.Suggestion, `ain add "K11 total \${amount} items"`) {
				t.Errorf("escaped-only suggestion = %q", f.Suggestion)
			}
		}
		if f.Text == "Null \x00 ${name} end" && !strings.Contains(f.Suggestion, `ain add "Null \0 {name} end"`) {
			t.Errorf("NUL suggestion = %q", f.Suggestion)
		}
	}
}

func TestFollowup15BindingOrderAndAssignmentReceivers(t *testing.T) {
	negative := `const lang = navigator.language
let s = new Set(['read', 'write'])
const x = s.has(lang) ? 'Read only' : 'Read write'
function init() { s = new Set(['zh', 'en']) }
`
	nfs, err := ScanFile("late_locale_set.js", ".js", negative)
	if err != nil {
		t.Fatal(err)
	}
	if len(nfs) != 0 {
		t.Fatalf("non-locale Set use before later locale assignment must stay silent: %+v", nfs)
	}

	assignmentExpr := `const lang = navigator.language
let m8
;(m8 = new Map([['zh', '中文 assign recv'], ['en', 'English assign recv']])).get(lang)
let m9
m9 ??= new Map([['zh', '中文 nullish assign'], ['en', 'English nullish assign']])
m9.get(lang)
`
	afs, err := ScanFile("assignment_receivers.js", ".js", assignmentExpr)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := countByLine(afs, scan.KindJSLanguageMap), map[int]int{3: 2, 5: 2}; !equalIntMaps(got, want) {
		t.Fatalf("assignment receiver map counts = %v, want %v (%+v)", got, want, afs)
	}

	dateFormat := `const lang = navigator.language
let DATE_FORMAT = 'YYYY-MM-DD'
const allowed = ['YYYY-MM-DD', 'YYYY年M月D日']
function setDateFormat(v) {
  DATE_FORMAT = allowed.includes(v) ? v : 'YYYY-MM-DD'
}
function fmt(d) {
  switch (DATE_FORMAT) {
    case 'YYYY年M月D日': return '中文日期格式'
    default: return 'Format fallback'
  }
}
`
	dfs, err := ScanFile("date_format.js", ".js", dateFormat)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(dfs, scan.KindJSLanguageBranch); len(got) != 0 {
		t.Fatalf("DATE_FORMAT reassignment must not become a locale subject: %+v", got)
	}
	if got := findingsByKind(dfs, scan.KindJSLanguageTernary); len(got) != 0 {
		t.Fatalf("DATE_FORMAT conditional must not become locale ternary: %+v", got)
	}
}

func TestFollowup15VueMustacheRegexAndMalformed(t *testing.T) {
	valid := `<template>
  <p>{{ fn(/}}/) }}</p>
  <p>{{ lang === 'zh' ? '中文正则' : 'English regex' }}</p>
  <p>{{ {a: 1}}}</p>
</template>
`
	vfs, err := ScanFile("mustache-regex.vue", ".vue", valid)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(vfs, scan.KindJSParseError); len(got) != 0 {
		t.Fatalf("valid regex/object mustache emitted parse errors: %+v", got)
	}
	if got := countByLine(vfs, scan.KindJSLanguageTernary)[3]; got != 2 {
		t.Fatalf("valid mustache ternary findings = %d, want 2 (%+v)", got, vfs)
	}

	for _, expr := range []string{
		"{{ foo({ }}",
		"{{ {a: 1 }}",
		"{{ foo({) }}",
		"{{ foo({a: 1) }}",
		"{{ foo( ",
		"{{ `中文 }}",
		"{{ foo[ }}",
	} {
		vue := "<template>\n  <p>" + expr + "</p>\n  <p>{{ lang === 'zh' ? '中文保留' : 'English keep' }}</p>\n</template>\n"
		fs, err := ScanFile("malformed-mustache.vue", ".vue", vue)
		if err != nil {
			t.Fatal(err)
		}
		verrs := findingsByKind(fs, scan.KindJSParseError)
		if len(verrs) != 1 {
			t.Errorf("%q parse errors = %d, want 1 (%+v)", expr, len(verrs), fs)
			continue
		}
		if verrs[0].Line != 2 {
			t.Errorf("%q parse error line = %d, want 2: %+v", expr, verrs[0].Line, verrs[0])
		}
		if got := countByLine(fs, scan.KindJSLanguageTernary)[3]; got != 2 {
			t.Errorf("%q lost valid sibling expression findings: %+v", expr, fs)
		}
	}

	statementMustache := `<template>
  <p>{{ return 1 }}</p>
  <p>{{ a; b }}</p>
  <p>{{ if (lang === 'zh') return '中文语句'; else return 'English stmt' }}</p>
  <button @click="if (cond) doThing()">Action</button>
</template>
`
	sfs, err := ScanFile("statement-mustache.vue", ".vue", statementMustache)
	if err != nil {
		t.Fatal(err)
	}
	serrs := findingsByKind(sfs, scan.KindJSParseError)
	if len(serrs) != 3 {
		t.Fatalf("statement mustache parse errors = %d, want 3 (%+v)", len(serrs), serrs)
	}
	for i, wantLine := range []int{2, 3, 4} {
		if serrs[i].Line != wantLine {
			t.Errorf("statement mustache parse error %d line = %d, want %d", i, serrs[i].Line, wantLine)
		}
	}
	if got := findingsByKind(sfs, scan.KindJSLanguageBranch); len(got) != 0 {
		t.Fatalf("invalid statement mustache must not emit branch findings: %+v", got)
	}

	boundStatement := `<template>
  <p :title="if (lang === 'zh') '中文属性'; else 'English attr'">Title</p>
</template>
`
	bfs, err := ScanFile("bound-statement.vue", ".vue", boundStatement)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(bfs, scan.KindJSParseError); len(got) != 1 || got[0].Line != 2 {
		t.Fatalf("bound attribute statement must produce line 2 parse error: %+v", bfs)
	}
}

func TestFollowup15ParseErrorGrammarSelection(t *testing.T) {
	ts := `const lang: string = navigator.language
function f() {
  const x = (
}
`
	for _, name := range []string{"malformed.ts", "malformed.tsx"} {
		ext := "." + strings.TrimPrefix(name, "malformed.")
		fs, err := ScanFile(name, ext, ts)
		if err != nil {
			t.Fatal(err)
		}
		errs := findingsByKind(fs, scan.KindJSParseError)
		if len(errs) != 1 {
			t.Fatalf("%s parse errors = %+v, want 1", name, errs)
		}
		if errs[0].Line != 4 || !strings.Contains(errs[0].Message, "(4:1)") {
			t.Errorf("%s parse error = %+v, want error at line 4", name, errs[0])
		}
		if strings.Contains(errs[0].Message, `Expected ";" but found ":"`) {
			t.Errorf("%s reported plain-JS error at valid type annotation: %q", name, errs[0].Message)
		}
	}

	jsx := `const lang = navigator.language
export function F() {
  return <div>{lang === 'zh' ? '中文' : 'English'</div>
}
`
	fs, err := ScanFile("malformed.jsx", ".jsx", jsx)
	if err != nil {
		t.Fatal(err)
	}
	errs := findingsByKind(fs, scan.KindJSParseError)
	if len(errs) != 1 {
		t.Fatalf("malformed.jsx parse errors = %+v, want 1", errs)
	}
	if errs[0].Line != 3 {
		t.Errorf("malformed.jsx error line = %d, want 3: %+v", errs[0].Line, errs[0])
	}
	if strings.Contains(errs[0].Message, "JSX syntax extension is not currently enabled") {
		t.Errorf("malformed.jsx reported plain-JS JSX-disabled error: %q", errs[0].Message)
	}

	vueTS := `<template>
  <p>{{ msg }}</p>
</template>
<script setup lang="ts">
const lang: string = navigator.language
const msg: string = lang === 'zh' ? '中文' : 'English'
function f() {
  const x = (
}
</script>
`
	vfs, err := ScanFile("broken-ts-script.vue", ".vue", vueTS)
	if err != nil {
		t.Fatal(err)
	}
	verrs := findingsByKind(vfs, scan.KindJSParseError)
	if len(verrs) != 1 {
		t.Fatalf("Vue TS script parse errors = %+v, want 1", verrs)
	}
	if verrs[0].Line != 9 || !strings.Contains(verrs[0].Message, "(9:1)") {
		t.Errorf("Vue TS script parse error = %+v, want line 9 (9:1)", verrs[0])
	}
	if strings.Contains(verrs[0].Message, `Expected ";" but found ":"`) {
		t.Errorf("Vue TS script reported plain-JS error at valid annotation: %q", verrs[0].Message)
	}
}

func TestFollowup15NonLocaleOrSubjectsSilent(t *testing.T) {
	src := `const lang = navigator.language
const a = (foo || bar) === 'zh' ? '中文 nope' : 'English nope'
const b = (foo ?? bar) === 'zh' ? '中文 nope2' : 'English nope2'
const arr = ['zh', 'en']
const c = arr.includes(foo || bar) ? '中文 nope3' : 'English nope3'
`
	fs, err := ScanFile("nonlocale_or.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Fatalf("non-locale ||/?? subjects must stay silent: %+v", fs)
	}
}

func TestFollowup15BindingResiduals(t *testing.T) {
	hoisted := `function check() { return arr.includes(lang) ? '中文 hoist' : 'English hoist' }
const lang = navigator.language
const arr = ['zh', 'en']
`
	hfs, err := ScanFile("hoisted.js", ".js", hoisted)
	if err != nil {
		t.Fatal(err)
	}
	if got := textsAtLine(hfs, 1); len(got) != 2 || !containsAll(got, "中文 hoist", "English hoist") {
		t.Fatalf("hoisted function using later-declared locale array = %v, want both branches (%+v)", got, hfs)
	}

	alias := `const lang = navigator.language
let m
const alias = m
m = new Map([['zh', '中文 alias late'], ['en', 'English alias late']])
const got = alias.get(lang)
`
	afs, err := ScanFile("alias_late.js", ".js", alias)
	if err != nil {
		t.Fatal(err)
	}
	if len(afs) != 0 {
		t.Fatalf("alias captured before assignment must stay silent: %+v", afs)
	}

	member := `const lang = navigator.language
const m = {}
const early = m.cfg.get(lang)
m.cfg = new Map([['zh', '中文 member one'], ['en', 'English member one']])
m.cfg = new Map([['zh', '中文 member two'], ['en', 'English member two']])
const later = m.cfg.get(lang)
`
	mfs, err := ScanFile("member_history.js", ".js", member)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := countByLine(mfs, scan.KindJSLanguageMap), map[int]int{4: 2, 5: 2}; !equalIntMaps(got, want) {
		t.Fatalf("member assignment history map counts = %v, want %v (%+v)", got, want, mfs)
	}

	memberLogical := `const lang = navigator.language
const m = {}
m.cfg ??= new Map([['zh', '中文 member nullish'], ['en', 'English member nullish']])
const got = m.cfg.get(lang)
`
	mlfs, err := ScanFile("member_nullish.js", ".js", memberLogical)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := countByLine(mlfs, scan.KindJSLanguageMap), map[int]int{3: 2}; !equalIntMaps(got, want) {
		t.Fatalf("member ??= map counts = %v, want %v (%+v)", got, want, mlfs)
	}

	assignContainers := `const lang = navigator.language
let s2, arr2, obj2
const a = (s2 = new Set(['zh', 'en'])).has(lang) ? '中文 set assign' : 'English set assign'
const b = (arr2 = ['zh', 'en']).includes(lang) ? '中文 array assign' : 'English array assign'
const c = (obj2 = { zh: true, en: true })[lang] ? '中文 object assign' : 'English object assign'
`
	cfs, err := ScanFile("assign_containers.js", ".js", assignContainers)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := countByLine(cfs, scan.KindJSLanguageTernary), map[int]int{3: 2, 4: 2, 5: 2}; !equalIntMaps(got, want) {
		t.Fatalf("assignment-expression container ternary counts = %v, want %v (%+v)", got, want, cfs)
	}
}

func TestFollowup15LeadingEscapedInterpolation(t *testing.T) {
	src := "const lang = navigator.language\n" +
		"const a = lang === 'zh' ? `\\${name} is required` : 'English required'\n" +
		"const b = lang === 'zh' ? `\\${name} \\${count}` : 'English count'\n"
	fs, err := ScanFile("leading_escaped.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]scan.Finding{}
	for _, f := range fs {
		seen[f.Text] = f
	}
	for _, want := range []string{"${name} is required", "${name} ${count}", "English required", "English count"} {
		f, ok := seen[want]
		if !ok {
			t.Errorf("missing finding for %q; findings=%+v", want, fs)
			continue
		}
		if strings.HasPrefix(want, "${") && !strings.Contains(f.Suggestion, `ain add "\${`) {
			t.Errorf("escaped-only leading suggestion not shell-escaped: %q", f.Suggestion)
		}
	}
}

func TestFollowup15VueDirectivePatternsAndRegexContexts(t *testing.T) {
	vue := `<template>
  <div #default="{ item = 'x' }">{{ item }}</div>
  <div v-slot="{ item = 'x' }">{{ item }}</div>
  <div v-slot="{ item = {} }">{{ item }}</div>
  <template #default="{ item: { name = 'x' } }"><p>Nested slot</p></template>
  <ul><li v-for="item of items" :key="item">{{ item }}</li><li v-for="(item, i) of items">{{ item }}</li><li v-for="({ id = 1 }) in items">{{ id }}</li><li v-for="({ prefix = ')' }) in items">{{ prefix }}</li></ul>
</template>
`
	fs, err := ScanFile("directive-patterns.vue", ".vue", vue)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(fs, scan.KindJSParseError); len(got) != 0 {
		t.Fatalf("valid slot/v-for patterns produced parse errors: %+v", got)
	}

	regexVue := `<template>
  <p>{{ (() => { if (true) /}}/.test('x') })() }}</p>
  <p>{{ (() => { if (true) {} /}}/.test('x') })() }}</p>
  <p>{{ i++ / 2 }} (a/b)</p>
  <p>{{ {a: 1} / 2 }}</p>
  <p>{{ obj.if(x) / 2 }}</p>
  <p>{{ obj.catch(e) / 2 }}</p>
  <p>{{ lang === 'zh' ? '中文正则2' : 'English regex2' }}</p>
</template>
`
	rfs, err := ScanFile("regex-contexts.vue", ".vue", regexVue)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(rfs, scan.KindJSParseError); len(got) != 0 {
		t.Fatalf("valid regex/division mustache contexts produced parse errors: %+v", got)
	}
	if got := countByLine(rfs, scan.KindJSLanguageTernary)[8]; got != 2 {
		t.Fatalf("regex context vue sibling ternary findings = %d, want 2 (%+v)", got, rfs)
	}

	jsRegex := "const lang = navigator.language\n" +
		"const t = lang === 'zh' ? `value ${ (() => { if (true) /}/.test('a'); return 1 })() } end` : 'English tpl'\n" +
		"const u = lang === 'zh' ? `x ${ (() => { if (\")\") /}/.test('a'); return 1 })() } / done` : 'English tpl2'\n" +
		"const v = lang === 'zh' ? `x ${ {a: 1} / 2 } / done` : 'English tpl3'\n"
	gfs, err := ScanFile("regex-template.js", ".js", jsRegex)
	if err != nil {
		t.Fatal(err)
	}
	foundZh := false
	for _, f := range gfs {
		if f.Kind == scan.KindJSLanguageTernary && strings.Contains(f.Text, "value") && strings.Contains(f.Text, "end") {
			foundZh = true
		}
	}
	if !foundZh {
		t.Fatalf("Chinese interpolated template with regex brace context was dropped: %+v", gfs)
	}
	grouped := 0
	for _, f := range gfs {
		if f.Kind == scan.KindJSLanguageTernary && strings.Contains(f.Text, "/ done") {
			grouped++
		}
	}
	if grouped != 2 {
		t.Fatalf("template interpolation after regex/object division dropped (%d/2): %+v", grouped, gfs)
	}

	selfClosing := "<template />\n<script setup>\nconst lang = navigator.language\nconst x = lang === 'zh' ? '中文 top' : 'English top'\n</script>\n"
	sfs, err := ScanFile("top-template-selfclose.vue", ".vue", selfClosing)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(sfs, scan.KindJSParseError); len(got) != 0 {
		t.Fatalf("self-closing root template produced parse errors: %+v", got)
	}
	if got := countByLine(sfs, scan.KindJSLanguageTernary)[4]; got != 2 {
		t.Fatalf("self-closing root template script findings = %d, want 2 (%+v)", got, sfs)
	}
}

func TestFollowup15DecodedEdgeEncodingsAndKeywords(t *testing.T) {
	src := "const lang = navigator.language\n" +
		"const lone = lang === 'zh' ? 'lone \\uD800 high' : 'English lone'\n" +
		"const two = lang === 'zh' ? 'two \\uD800\\uD800 high' : 'English two'\n" +
		"const labelA = lang === 'zh' ? 'None' : 'Return'\n" +
		"const bits = lang === 'zh' ? `\\u{0000041}bc ${name}` : 'English bits'\n"
	fs, err := ScanFile("decoded_edges.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]scan.Finding{}
	for _, f := range fs {
		seen[f.Text] = f
	}
	for _, want := range []string{"None", "Return", "Abc ${name}", "English bits", "two \uFFFD\uFFFD high"} {
		if _, ok := seen[want]; !ok {
			t.Errorf("missing finding %q; findings=%+v", want, fs)
		}
	}
	lone, ok := seen["lone \uFFFD high"]
	if !ok {
		t.Errorf("lone surrogate finding missing or not normalized: %+v", fs)
	} else if strings.ContainsRune(lone.Text, utf8.RuneError) == false || !utf8.ValidString(lone.Text) {
		t.Errorf("lone surrogate text must be valid UTF-8 with replacement: %q", lone.Text)
	}
}
