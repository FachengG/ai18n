package js

import (
	"strings"
	"testing"

	"github.com/FachengG/ai18n/internal/scan"
)

func TestFollowup16FarmRegexAndSingleLetterSubjects(t *testing.T) {
	src := `export function isHex(locale: string) {
  if (/^[\da-f]{32}$/i.test(locale)) return 'Not a valid value';
  if (/^[0-9a-f]{64}$/i.test(locale)) return 'Not a valid digest';
  if (/^[\w.-]{1,64}$/.test(locale)) return 'Not a valid name';
}
export function isZh(locale: string) {
  if (/^zh/i.test(locale)) return '中文分支';
}
export function guard(p: any) {
  if (/^zh/i.test(p.keyPrefix)) return 'Chinese copy';
  if (p.algorithm !== 'ARGON2ID' || /^en/i.test(p.localeKey)) return 'Invalid';
}
export function mixed(p: any) {
  if (!p || p.algorithm !== 'ARGON2ID' || !/^[\da-f]{32}$/i.test(p.keyPrefix)) {
    return Promise.reject(new Error('Invalid login proof parameters.'));
  }
}
export function pick(l: string) {
  if (l === 'zh') return '中文';
}
export function pickLang(lang: string) {
  if (lang === 'zh') return '中文 lang';
}
export function exactMember(p: any, e: any) {
  if (p.locale === 'zh') return '中文本地化';
  if (e.lang === 'zh') return '英文成员';
  if (p.localeKey === 'zh') return 'localeKey copy';
  if (p["localeKey"] === 'zh') return 'bracket copy';
  if (e["lang"] === 'zh') return '括号成员';
}
`
	fs, err := ScanFile("farm-regex.ts", ".ts", src)
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]int{}
	for _, f := range fs {
		texts[f.Text]++
	}
	for _, unwanted := range []string{
		"Not a valid value", "Not a valid digest", "Not a valid name",
		"Chinese copy", "Invalid", "Invalid login proof parameters.", "ARGON2ID", "localeKey copy", "bracket copy",
	} {
		if texts[unwanted] != 0 {
			t.Errorf("unexpected finding %q: %+v", unwanted, fs)
		}
	}
	for _, wanted := range []string{"中文分支", "中文", "中文 lang", "中文本地化", "英文成员", "括号成员"} {
		if texts[wanted] == 0 {
			t.Errorf("missing expected finding %q: %+v", wanted, fs)
		}
	}
}

func TestFollowup16MixedTextTechnicalFragments(t *testing.T) {
	vue := `<template>
  <p>{{ rate }}bp/{{ employerRate }}bp · {{ cap }}</p>
  <p>{{ size }} B · v{{ version }}</p>
  <p>{{ label }} (v{{ version }})</p>
  <p>{{ item.name }} · v{{ version }}</p>
  <p>ldr_••••{{ hint }}</p>
  <p>Hello {{ name }}</p>
  <p>已保存 {{ count }} 条记录</p>
  <p>Welcome {{ name }}!</p>
</template>
`
	fs, err := ScanFile("frag.vue", ".vue", vue)
	if err != nil {
		t.Fatal(err)
	}
	byLine := map[int][]string{}
	for _, f := range fs {
		if f.Kind == scan.KindJSXText {
			byLine[f.Line] = append(byLine[f.Line], f.Text)
		}
	}
	for line := 2; line <= 6; line++ {
		if len(byLine[line]) != 0 {
			t.Errorf("line %d technical fragments must be filtered, got %v", line, byLine[line])
		}
	}
	if got := byLine[7]; len(got) != 1 || got[0] != "Hello" {
		t.Errorf("line 7 texts = %v, want [Hello]", got)
	}
	if got := byLine[8]; len(got) != 2 || !containsAll(got, "已保存", "条记录") {
		t.Errorf("line 8 texts = %v, want 已保存/条记录", got)
	}
	if got := byLine[9]; len(got) != 2 || !containsAll(got, "Welcome", "!") {
		// "!" is not copy-like; expect only Welcome.
		if !(len(got) == 1 && got[0] == "Welcome") {
			t.Errorf("line 9 texts = %v, want [Welcome]", got)
		}
	}
}

func TestFollowup16MixedTextCopyEdges(t *testing.T) {
	vue := `<template>
  <p>共 {{ count }} 个</p>
  <p>金额 {{ amount }} 元</p>
  <p>{{ a }} OK/No {{ b }}</p>
  <p>{{ a }} Hi/By {{ b }}</p>
  <p>{{ a }} bp · v {{ b }}</p>
  <p>{{ a }} ms · v {{ b }}</p>
  <p>{{ a }} 100px/s {{ b }}</p>
  <p>{{ a }} · &nbsp; · {{ b }}</p>
  <p>{{ width }}px</p>
  <p>{{ width }}mm</p>
</template>
`
	fs, err := ScanFile("copy-edges.vue", ".vue", vue)
	if err != nil {
		t.Fatal(err)
	}
	byLine := map[int][]string{}
	for _, f := range fs {
		if f.Kind == scan.KindJSXText {
			byLine[f.Line] = append(byLine[f.Line], f.Text)
		}
	}
	for line, want := range map[int][]string{
		2: {"共", "个"},
		3: {"金额", "元"},
		4: {"OK/No"},
		5: {"Hi/By"},
	} {
		if got := byLine[line]; len(got) != len(want) || !containsAll(got, want...) {
			t.Errorf("line %d texts = %v, want %v (%+v)", line, got, want, fs)
		}
	}
	for line := 6; line <= 11; line++ {
		if len(byLine[line]) != 0 {
			t.Errorf("line %d technical fragment must be filtered, got %v", line, byLine[line])
		}
	}
}

func TestFollowup16SlotVForAndParamDefaults(t *testing.T) {
	vue := `<template>
  <Comp>
    <template #default="{ item = 'Default item', label = lang === 'zh' ? '中文默认' : 'English default' }">
      <span>{{ item }} {{ label }}</span>
    </template>
    <template v-slot:header="{ title = lang === 'zh' ? '中文标题' : 'English title' }">
      <span>{{ title }}</span>
    </template>
    <p v-for="{ label = lang === 'zh' ? '中文循环标题' : 'English loop title' } in items">{{ label }}</p>
  </Comp>
</template>
<script setup>
const lang = navigator.language
const items = []
</script>
`
	fs, err := ScanFile("slot_defaults.vue", ".vue", vue)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(fs, scan.KindJSParseError); len(got) != 0 {
		t.Fatalf("slot/v-for defaults parse errors: %+v", got)
	}
	byLine := map[int][]string{}
	for _, f := range fs {
		if f.Kind == scan.KindJSLanguageTernary {
			byLine[f.Line] = append(byLine[f.Line], f.Text)
		}
	}
	for line, want := range map[int][]string{
		3: {"中文默认", "English default"},
		6: {"中文标题", "English title"},
		9: {"中文循环标题", "English loop title"},
	} {
		if got := byLine[line]; len(got) != 2 || !containsAll(got, want...) {
			t.Errorf("line %d ternary texts = %v, want %v (%+v)", line, got, want, fs)
		}
	}

	params := `const lang = navigator.language
function fmt({ label = lang === 'zh' ? '中文参数默认' : 'English param default' } = {}) { return label }
const arrow = ({ label = lang === 'zh' ? '中文箭头参数' : 'English arrow param' } = {}) => label
function plain(label = lang === 'zh' ? '中文普通参数' : 'English plain default') { return label }
`
	pfs, err := ScanFile("params.js", ".js", params)
	if err != nil {
		t.Fatal(err)
	}
	byParamLine := map[int][]string{}
	for _, f := range pfs {
		if f.Kind == scan.KindJSLanguageTernary {
			byParamLine[f.Line] = append(byParamLine[f.Line], f.Text)
		}
	}
	for line, want := range map[int][]string{
		2: {"中文参数默认", "English param default"},
		3: {"中文箭头参数", "English arrow param"},
		4: {"中文普通参数", "English plain default"},
	} {
		if got := byParamLine[line]; len(got) != 2 || !containsAll(got, want...) {
			t.Errorf("params line %d texts = %v, want %v (%+v)", line, got, want, pfs)
		}
	}
}

func TestFollowup16ParseErrorRuneColumns(t *testing.T) {
	js := "const s = '中文' + foo(1 2)\n"
	fs, err := ScanFile("columns.js", ".js", js)
	if err != nil {
		t.Fatal(err)
	}
	errs := findingsByKind(fs, scan.KindJSParseError)
	if len(errs) != 1 {
		t.Fatalf("columns.js parse errors = %+v", errs)
	}
	if !strings.Contains(errs[0].Message, "(1:24)") {
		t.Errorf("columns.js message = %q, want character column (1:24)", errs[0].Message)
	}

	vue := `<template>
  <p>{{ '中文' + foo(1 2) }}</p>
</template>
<script setup>
const foo = (v) => v
</script>
`
	vfs, err := ScanFile("columns.vue", ".vue", vue)
	if err != nil {
		t.Fatal(err)
	}
	verrs := findingsByKind(vfs, scan.KindJSParseError)
	if len(verrs) != 1 {
		t.Fatalf("columns.vue parse errors = %+v", verrs)
	}
	if !strings.Contains(verrs[0].Message, "(2:22)") {
		t.Errorf("columns.vue message = %q, want character column (2:22)", verrs[0].Message)
	}

	emoji := "const s = '😀' + foo(1 2)\n"
	efs, err := ScanFile("columns-emoji.js", ".js", emoji)
	if err != nil {
		t.Fatal(err)
	}
	eerrs := findingsByKind(efs, scan.KindJSParseError)
	if len(eerrs) != 1 || !strings.Contains(eerrs[0].Message, "(1:23)") {
		t.Errorf("emoji column parse error = %+v, want rune column (1:23)", eerrs)
	}
}

func TestFollowup16VueVPreSkipped(t *testing.T) {
	vue := `<template>
  <p v-pre>{{ notAnExpression( }}</p>
  <p v-pre>{{ lang === 'zh' ? '中文静态示例' : 'English static example' }}</p>
  <div v-pre><span>{{ broken( }}</span><span>Static sample</span></div>
  <p>{{ lang === 'zh' ? '中文动态' : 'English dynamic' }}</p>
</template>
<script setup>
const lang = navigator.language
</script>
`
	fs, err := ScanFile("vpre.vue", ".vue", vue)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(fs, scan.KindJSParseError); len(got) != 0 {
		t.Fatalf("v-pre produced parse errors: %+v", got)
	}
	byLine := map[int][]string{}
	for _, f := range fs {
		if f.Kind == scan.KindJSLanguageTernary {
			byLine[f.Line] = append(byLine[f.Line], f.Text)
		}
	}
	if len(byLine[3]) != 0 {
		t.Errorf("v-pre line 3 must not report language ternary: %v", byLine[3])
	}
	if len(byLine[5]) != 2 || !containsAll(byLine[5], "中文动态", "English dynamic") {
		t.Errorf("line 5 texts = %v, want dynamic ternary pair (%+v)", byLine[5], fs)
	}
	for _, f := range fs {
		if f.Line == 2 || f.Line == 3 || f.Line == 4 {
			t.Errorf("v-pre subtree emitted finding: %+v", f)
		}
	}

	root := `<template v-pre>
  <p>{{ broken( }}</p>
  <p>{{ lang === 'zh' ? '中文根静态' : 'English root static' }}</p>
</template>
<script setup>
const lang = navigator.language
const rootLabel = lang === 'zh' ? '中文根脚本' : 'English root script'
</script>
`
	rfs, err := ScanFile("root-vpre.vue", ".vue", root)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(rfs, scan.KindJSParseError); len(got) != 0 {
		t.Fatalf("root v-pre produced parse errors: %+v", got)
	}
	for _, f := range rfs {
		if f.Line == 2 || f.Line == 3 {
			t.Errorf("root v-pre template emitted finding: %+v", f)
		}
	}
	scriptTexts := map[string]bool{}
	for _, f := range rfs {
		if f.Kind == scan.KindJSLanguageTernary && f.Line >= 6 {
			scriptTexts[f.Text] = true
		}
	}
	if !scriptTexts["中文根脚本"] || !scriptTexts["English root script"] {
		t.Errorf("root v-pre script ternary findings = %+v, want both script texts", rfs)
	}
}

func TestFollowup16HoistedFunctionSeesLaterAssignment(t *testing.T) {
	src := `const lang = navigator.language
function label() {
  return map.get(lang)
}
let map
map = new Map([['zh', '中文延迟'], ['en', 'English delayed']])
function labelObj() {
  return labels[lang] ? '中文对象延迟' : 'English obj delayed'
}
let labels
labels = { zh: true, en: true }
`
	fs, err := ScanFile("hoist.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := countByLine(fs, scan.KindJSLanguageMap), map[int]int{6: 2}; !equalIntMaps(got, want) {
		t.Errorf("hoist map counts = %v, want %v (%+v)", got, want, fs)
	}
	if got, want := countByLine(fs, scan.KindJSLanguageTernary), map[int]int{8: 2}; !equalIntMaps(got, want) {
		t.Errorf("hoist ternary counts = %v, want %v (%+v)", got, want, fs)
	}
}
