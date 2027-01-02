package jsparse

import (
	"strings"
	"testing"
)

const vueSFC = `<template>
  <div :title="lang === 'zh' ? '中文标题' : 'English title'">
    {{ lang === 'zh' ? '中文' : 'English' }}
    <span>plain text</span>
  </div>
  <template v-if="ok">
    <p>nested template</p>
  </template>
</template>

<script setup lang="ts">
const lang: string = navigator.language
const x = lang === 'zh' ? '中文脚本' : 'English script'
</script>

<style scoped>
.a { color: red; }
</style>
`

func TestSplitVue(t *testing.T) {
	sfc := SplitVue(vueSFC)
	if len(sfc.Scripts) != 1 {
		t.Fatalf("scripts = %d, want 1", len(sfc.Scripts))
	}
	script := sfc.Scripts[0]
	if script.Lang != LangTS || !script.Setup {
		t.Fatalf("script meta lang=%v setup=%v", script.Lang, script.Setup)
	}
	if !strings.Contains(script.Content, "中文脚本") {
		t.Fatalf("script content = %q", script.Content)
	}
	if vueSFC[script.Start:script.Start+len(script.Content)] != script.Content {
		t.Fatalf("script offset mismatch at %d", script.Start)
	}
	if _, err := Parse("sfc.vue", script.Content, script.Lang); err != nil {
		t.Fatalf("script parse: %v", err)
	}
	if !sfc.HasTemplate {
		t.Fatal("template not detected")
	}
	var exprs []string
	for _, e := range sfc.Exprs {
		exprs = append(exprs, e.Expr)
		if vueSFC[e.Start:e.Start+len(e.Expr)] != e.Expr {
			t.Fatalf("expr offset mismatch for %q at %d", e.Expr, e.Start)
		}
	}
	wantExprs := []string{
		`lang === 'zh' ? '中文标题' : 'English title'`,
		`lang === 'zh' ? '中文' : 'English'`,
		`ok`,
	}
	if len(exprs) != len(wantExprs) {
		t.Fatalf("exprs = %q, want %q", exprs, wantExprs)
	}
	for i := range wantExprs {
		if strings.TrimSpace(exprs[i]) != wantExprs[i] {
			t.Fatalf("expr[%d] = %q, want %q", i, exprs[i], wantExprs[i])
		}
	}
	var texts []string
	for _, tx := range sfc.Texts {
		texts = append(texts, strings.TrimSpace(tx.Raw))
		if vueSFC[tx.Start:tx.Start+len(tx.Raw)] != tx.Raw {
			t.Fatalf("text offset mismatch for %q at %d", tx.Raw, tx.Start)
		}
	}
	joined := strings.Join(texts, "|")
	if !strings.Contains(joined, "plain text") || !strings.Contains(joined, "nested template") {
		t.Fatalf("texts = %q", joined)
	}
}

func TestSplitVueMultipleScriptsAndNoTemplate(t *testing.T) {
	src := `<script>
export default { name: 'A' }
</script>
<script setup>
const a = 1
</script>`
	sfc := SplitVue(src)
	if len(sfc.Scripts) != 2 {
		t.Fatalf("scripts = %d, want 2", len(sfc.Scripts))
	}
	if sfc.Scripts[0].Lang != LangJS || sfc.Scripts[0].Setup {
		t.Fatalf("script0 meta = %+v", sfc.Scripts[0])
	}
	if sfc.Scripts[1].Lang != LangJS || !sfc.Scripts[1].Setup {
		t.Fatalf("script1 meta = %+v", sfc.Scripts[1])
	}
	if sfc.HasTemplate {
		t.Fatal("unexpected template")
	}
	if _, err := Parse("a.vue", sfc.Scripts[0].Content, sfc.Scripts[0].Lang); err != nil {
		t.Fatalf("script0 parse: %v", err)
	}
	if _, err := Parse("a.vue", sfc.Scripts[1].Content, sfc.Scripts[1].Lang); err != nil {
		t.Fatalf("script1 parse: %v", err)
	}
}

func TestSplitVueCodePreAndTSXScript(t *testing.T) {
	src := `<template>
  <pre>{{ lang === 'zh' ? 'pre copy' : 'pre fallback' }}</pre>
  <code><span :title="a ? 'inner copy' : 'inner fallback'">inner text</span></code>
  <p>{{ ok ? 'shown' : 'hidden' }}</p>
</template>
<script setup lang="tsx">
const f = (p: {a: string}) => <div>{p.a}</div>
</script>`
	sfc := SplitVue(src)
	if len(sfc.Scripts) != 1 || sfc.Scripts[0].Lang != LangTSX {
		t.Fatalf("scripts = %+v, want one tsx script", sfc.Scripts)
	}
	if _, err := Parse("c.vue", sfc.Scripts[0].Content, sfc.Scripts[0].Lang); err != nil {
		t.Fatalf("tsx script parse: %v", err)
	}
	if len(sfc.Exprs) != 3 {
		t.Fatalf("exprs = %+v, want pre/span-code sample expressions plus <p>", sfc.Exprs)
	}
	gotCodeSample := 0
	gotLive := 0
	for _, expr := range sfc.Exprs {
		if expr.CodeSample {
			gotCodeSample++
		} else if strings.Contains(expr.Expr, "ok") {
			gotLive++
		}
	}
	if gotCodeSample != 2 || gotLive != 1 {
		t.Fatalf("exprs = %+v, want 2 CodeSample + 1 live <p> expression", sfc.Exprs)
	}
	for _, tx := range sfc.Texts {
		if strings.Contains(tx.Raw, "inner text") {
			t.Fatalf("code content should be skipped, got text %q", tx.Raw)
		}
	}
}

func TestSplitVueUnicodeOffsetsDoNotPanic(t *testing.T) {
	src := "<template><p>" + strings.Repeat("İ", 200) + "</p></template>\n" +
		"<script setup lang=\"ts\">\nconst lang = navigator.language\nconst x = lang === 'zh' ? '中文脚本' : 'English script'\n</script>\n"
	sfc := SplitVue(src)
	if len(sfc.Scripts) != 1 {
		t.Fatalf("scripts = %d, want 1", len(sfc.Scripts))
	}
	if _, err := Parse("uni.vue", sfc.Scripts[0].Content, sfc.Scripts[0].Lang); err != nil {
		t.Fatalf("script parse: %v", err)
	}
}

func TestSplitVueLtDigitTextAndTemplateString(t *testing.T) {
	src := "<template>\n <p>I <3 Vue</template>\n" +
		"<script setup>\nconst x = 1\n</script>\n"
	sfc := SplitVue(src)
	if len(sfc.Scripts) != 1 {
		t.Fatalf("<3 text swallowed script: scripts=%d", len(sfc.Scripts))
	}
	src2 := "<template><p>{{ '</template>' }}</p></template>\n" +
		"<script setup>\nconst x = 1\n</script>\n"
	sfc2 := SplitVue(src2)
	if len(sfc2.Scripts) != 1 {
		t.Fatalf("template string swallowed script: scripts=%d", len(sfc2.Scripts))
	}
	if len(sfc2.Exprs) != 1 || !strings.Contains(sfc2.Exprs[0].Expr, "</template>") {
		t.Fatalf("mustache exprs = %+v", sfc2.Exprs)
	}
}

func TestSplitVueMustacheClosingInString(t *testing.T) {
	src := "<template><p>{{ lang === 'zh' ? '中文}}' : 'English' }}</p></template>\n" +
		"<script setup>\nconst lang = navigator.language\n</script>\n"
	sfc := SplitVue(src)
	if len(sfc.Exprs) != 1 {
		t.Fatalf("exprs = %+v, want one full interpolation", sfc.Exprs)
	}
	if !strings.Contains(sfc.Exprs[0].Expr, "'中文}}'") || !strings.HasSuffix(strings.TrimSpace(sfc.Exprs[0].Expr), "'English'") {
		t.Fatalf("interpolation truncated: %q", sfc.Exprs[0].Expr)
	}
}

func TestSplitVueDirectiveScopes(t *testing.T) {
	src := `<template>
  <li v-for="({ period = fallback }) in items" :title="period">{{ t(period) }}</li>
  <p>{{ period }}</p>
  <Comp v-slot="{ item }"><span>{{ item }}</span></Comp>
  <My v-for="x in xs" />
</template>`
	sfc := SplitVue(src)
	findExpr := func(sub string, directive string) VueTemplateExpr {
		t.Helper()
		for _, e := range sfc.Exprs {
			if strings.Contains(e.Expr, sub) && (directive == "" || e.Directive == directive) {
				return e
			}
		}
		t.Fatalf("expr containing %q directive %q not found in %+v", sub, directive, sfc.Exprs)
		return VueTemplateExpr{}
	}
	liStart := strings.Index(src, "<li ")
	liClose := strings.Index(src, "</li>")
	forExpr := findExpr("in items", "v-for")
	if forExpr.ScopeStart != liStart || forExpr.ScopeEnd != liClose {
		t.Errorf("v-for scope = [%d,%d), want [%d,%d)", forExpr.ScopeStart, forExpr.ScopeEnd, liStart, liClose)
	}
	titleExpr := findExpr("period", ":title")
	if titleExpr.ScopeStart != 0 || titleExpr.ScopeEnd != 0 {
		t.Errorf("non-directive :title got scope [%d,%d)", titleExpr.ScopeStart, titleExpr.ScopeEnd)
	}
	periodP := -1
	for _, e := range sfc.Exprs {
		if strings.TrimSpace(e.Expr) == "period" && e.Directive == "{{ }}" {
			periodP = e.Start
		}
	}
	if periodP < 0 {
		t.Fatalf("sibling {{ period }} not found in %+v", sfc.Exprs)
	}
	slotExpr := findExpr("item", "v-slot")
	compStart := strings.Index(src, "<Comp ")
	compClose := strings.Index(src, "</Comp>")
	if slotExpr.ScopeStart != compStart || slotExpr.ScopeEnd != compClose {
		t.Errorf("v-slot scope = [%d,%d), want [%d,%d)", slotExpr.ScopeStart, slotExpr.ScopeEnd, compStart, compClose)
	}
	selfExpr := findExpr("in xs", "v-for")
	selfStart := strings.Index(src, "<My ")
	selfEnd := selfStart + strings.Index(src[selfStart:], "/>") + 2
	if selfExpr.ScopeStart != selfStart || selfExpr.ScopeEnd != selfEnd {
		t.Errorf("self-closing v-for scope = [%d,%d), want [%d,%d)", selfExpr.ScopeStart, selfExpr.ScopeEnd, selfStart, selfEnd)
	}
}
