package js

import (
	"testing"

	"github.com/FachengG/ai18n/internal/scan"
)

func TestVueExpressionLiteralCopyScan(t *testing.T) {
	src := `<template>
  <UiTooltip :text="copyState ? 'Request ID copied' : 'Copy request ID'" />
  <button :aria-label="copyState ? 'Request ID copied' : 'Copy request ID'">x</button>
  <span>{{ copyState ? 'Request ID copied' : 'Copy request ID' }}</span>
  <div :title="'Collapsed summary'"></div>
  <div :text="'Plain bound text'"></div>
  <span>{{ 'Static mustache copy' }}</span>
  <span>{{ 'mi' }}</span>
  <div :title="'HR'"></div>
  <span>{{ value != null ? fmt(value) + ' cm' : '—' }}</span>
  <span>{{ steps != null ? fmt(steps) + ' spm' : '—' }}</span>
  <div :id="'row-1'" :class="copyState ? 'on' : 'off'" :key="'k'"></div>
  <div :title="t('copy.title')"></div>
  <div :title="EN_ABC_title"></div>
  <div :title="lang === 'zh' ? '中文绑' : 'English bound'"></div>
</template>
<script setup>
const copyState = true
const lang = 'zh'
</script>
`
	fs, err := ScanFile("expression-copy.vue", ".vue", src)
	if err != nil {
		t.Fatal(err)
	}
	attrTexts := map[string]int{}
	textTexts := map[string]int{}
	langTexts := map[string]int{}
	for _, f := range fs {
		switch f.Kind {
		case scan.KindJSXAttribute:
			attrTexts[f.Text]++
		case scan.KindJSXText:
			textTexts[f.Text]++
		case scan.KindJSLanguageTernary:
			langTexts[f.Text]++
		case scan.KindJSParseError:
			t.Fatalf("unexpected parse error: %+v", f)
		}
	}
	if attrTexts["Request ID copied"] != 2 || attrTexts["Copy request ID"] != 2 ||
		attrTexts["Collapsed summary"] != 1 || attrTexts["Plain bound text"] != 1 {
		t.Errorf("Vue bound-attribute copy findings = %v, want ternary branches (twice) and literal attrs; all=%+v", attrTexts, fs)
	}
	if textTexts["Request ID copied"] != 1 || textTexts["Copy request ID"] != 1 ||
		textTexts["Static mustache copy"] != 1 {
		t.Errorf("Vue mustache copy findings = %v, want ternary branches and literal; all=%+v", textTexts, fs)
	}
	for _, unwanted := range []string{"row-1", "on", "off", "k", "copy.title", "EN_ABC_title", "中文绑", "English bound"} {
		if attrTexts[unwanted] != 0 || textTexts[unwanted] != 0 {
			t.Errorf("unexpected generic Vue copy finding %q (attrs=%v texts=%v)", unwanted, attrTexts, textTexts)
		}
	}
	if langTexts["中文绑"] != 1 || langTexts["English bound"] != 1 {
		t.Errorf("language ternary findings = %v, want language-conditioned copies once; all=%+v", langTexts, fs)
	}
}

func TestVPreVoidElementsDoNotSwallowTemplate(t *testing.T) {
	src := `<template>
  <img v-pre src="x" alt="Static image">
  <p>{{ lang === 'zh' ? '中文后续' : 'English after void' }}</p>
  <input v-pre value="Static input">
  <p>{{ lang === 'zh' ? '中文再后' : 'English after input' }}</p>
  <br v-pre>
  <p>Hello {{ name }}</p>
</template>
<script setup>
const lang = navigator.language
const name = ''
</script>
`
	fs, err := ScanFile("void.vue", ".vue", src)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(fs, scan.KindJSParseError); len(got) != 0 {
		t.Fatalf("void v-pre produced parse errors: %+v", got)
	}
	wantLang := map[int][]string{
		3: {"中文后续", "English after void"},
		5: {"中文再后", "English after input"},
	}
	byLine := map[int][]string{}
	for _, f := range fs {
		if f.Kind == scan.KindJSLanguageTernary {
			byLine[f.Line] = append(byLine[f.Line], f.Text)
		}
		if f.Line == 2 || f.Line == 4 || f.Line == 6 {
			t.Errorf("v-pre void element emitted finding: %+v", f)
		}
	}
	for line, wants := range wantLang {
		if !containsAll(byLine[line], wants...) || len(byLine[line]) != len(wants) {
			t.Errorf("line %d language texts = %v, want %v (%+v)", line, byLine[line], wants, fs)
		}
	}
	hello := false
	for _, f := range fs {
		if f.Kind == scan.KindJSXText && f.Line == 7 && f.Text == "Hello" {
			hello = true
		}
		if f.Kind == scan.KindJSXAttribute && (f.Text == "Static image" || f.Text == "Static input") {
			t.Errorf("v-pre void attr was reported: %+v", f)
		}
	}
	if !hello {
		t.Errorf("Hello after void v-pre was not reported: %+v", fs)
	}

	control := `<template>
  <img v-pre />
  <p>{{ lang === 'zh' ? '中文自闭合' : 'English self close' }}</p>
  <pre><code v-pre>{{ broken( }}</code></pre>
  <p>{{ lang === 'zh' ? '中文之后' : 'English after pre' }}</p>
</template>
<script setup>
const lang = navigator.language
</script>
`
	cfs, err := ScanFile("void-control.vue", ".vue", control)
	if err != nil {
		t.Fatal(err)
	}
	if got := findingsByKind(cfs, scan.KindJSParseError); len(got) != 0 {
		t.Fatalf("void v-pre control produced parse errors: %+v", got)
	}
	texts := map[string]bool{}
	for _, f := range cfs {
		if f.Kind == scan.KindJSLanguageTernary {
			texts[f.Text] = true
		}
	}
	for _, want := range []string{"中文自闭合", "English self close", "中文之后", "English after pre"} {
		if !texts[want] {
			t.Errorf("missing %q after void/self-closing v-pre: %+v", want, cfs)
		}
	}
}

func TestSingleLetterRootLanguageMemberAccess(t *testing.T) {
	m := `const p = { languages: ['zh'], locale: 'zh', lang: 'zh', keyPrefix: 'zh', localeKey: 'zh' }
const a = p.languages[0] === 'zh' ? '中文索引成员' : 'English indexed member'
const b = p["languages"][0] === 'zh' ? '中文字符串索引' : 'English string index'
const c = p.languages.at(0) === 'zh' ? '中文at成员' : 'English at member'
const d = p.locale === 'zh' ? '中文locale成员' : 'English locale member'
const e = p.lang === 'zh' ? '中文lang成员' : 'English lang member'
const i = p.keyPrefix === 'zh' ? '不应报中文' : '不应报 English'
const j = p.localeKey === 'zh' ? '不应报中文键' : '不应报 English key'
`
	fs, err := ScanFile("m.js", ".js", m)
	if err != nil {
		t.Fatal(err)
	}
	m2 := `const q = { languages: ['zh'], lang: ['zh'], locale: { code: 'zh' } }
const f = q['lang'] === 'zh' ? '中文lang索引' : 'English lang index'
const g = q.lang[0] === 'zh' ? '中文lang数组索引' : 'English lang array index'
const h = q.locale.code === 'zh' ? '中文locale属性' : 'English locale property'
const k = q.keyPrefix[0] === 'zh' ? '不应报中文键索引' : '不应报 English key index'
const l = q.localeKey.at(0) === 'zh' ? '不应报中文键at' : '不应报 English key at'
`
	fs2, err := ScanFile("m2.js", ".js", m2)
	if err != nil {
		t.Fatal(err)
	}
	all := append(fs, fs2...)
	texts := map[string]int{}
	for _, f := range all {
		if f.Kind == scan.KindJSLanguageTernary {
			texts[f.Text]++
		}
	}
	for _, want := range []string{
		"中文索引成员", "English indexed member",
		"中文字符串索引", "English string index",
		"中文at成员", "English at member",
		"中文locale成员", "English locale member",
		"中文lang成员", "English lang member",
		"中文lang索引", "English lang index",
		"中文lang数组索引", "English lang array index",
		"中文locale属性", "English locale property",
	} {
		if texts[want] != 1 {
			t.Errorf("missing language-member finding %q (got %v; findings=%+v)", want, texts, all)
		}
	}
	for _, unwanted := range []string{
		"不应报中文", "不应报 English", "不应报中文键", "不应报 English key",
		"不应报中文键索引", "不应报 English key index", "不应报中文键at", "不应报 English key at",
	} {
		if texts[unwanted] != 0 {
			t.Errorf("unexpected accidental-key finding %q (got %v; findings=%+v)", unwanted, texts, all)
		}
	}
}

func TestMixedTextHealthUnitsFiltered(t *testing.T) {
	src := `<template>
  <p>{{ n }} min</p>
  <p>{{ n }} hr</p>
  <p>{{ n }} bpm</p>
  <p>{{ n }} kcal</p>
  <p>{{ n }} mi</p>
  <p>{{ n }} ft</p>
  <p>{{ n }} ml</p>
  <p>{{ n }} spm</p>
  <p>HR {{ n }}</p>
  <p>Mi {{ n }}</p>
  <p>mL {{ n }}</p>
  <p>{{ n }} km</p>
  <p>{{ n }} kg</p>
  <p>{{ n }} s</p>
  <p>min {{ n }}</p>
  <p>bpm {{ n }}</p>
  <p>tokens {{ n }}</p>
  <p>Key {{ n }}</p>
  <p>UV {{ n }}</p>
  <p>OK/No {{ n }}</p>
  <p>Hi/By {{ n }}</p>
</template>
<script setup>
const n = 1
</script>
`
	fs, err := ScanFile("units.vue", ".vue", src)
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]int{}
	for _, f := range fs {
		if f.Kind == scan.KindJSXText {
			texts[f.Text]++
		}
	}
	for _, unit := range []string{"min", "hr", "bpm", "kcal", "mi", "ft", "ml", "mL", "spm", "km", "kg", "s"} {
		if texts[unit] != 0 {
			t.Errorf("health/fitness unit %q reported as copy: %+v", unit, fs)
		}
	}
	for _, keep := range []string{"tokens", "Key", "UV", "OK/No", "Hi/By", "HR", "Mi"} {
		if texts[keep] == 0 {
			t.Errorf("copy-like fragment %q was incorrectly filtered: %+v", keep, fs)
		}
	}
}
