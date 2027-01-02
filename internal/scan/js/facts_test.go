package js

import (
	"testing"

	"github.com/FachengG/ai18n/internal/scan/jsparse"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/js_ast"
)

func probeProgram(t *testing.T, decls, expr string) (*analyzer, js_ast.Expr) {
	t.Helper()
	src := decls + "\nconst __probe = (" + expr + ");\n"
	u, err := jsparse.Parse("probe.ts", src, jsparse.LangTS)
	if err != nil {
		t.Fatalf("parse probe %q: %v", expr, err)
	}
	a := newAnalyzer("probe.ts", src, u, func(local int) int { return local })
	a.collectBindings(u.Stmts())
	for _, st := range u.Stmts() {
		loc, ok := st.Data.(*js_ast.SLocal)
		if !ok {
			continue
		}
		for _, d := range loc.Decls {
			id, ok := d.Binding.Data.(*js_ast.BIdentifier)
			if !ok || a.symName(id.Ref) != "__probe" {
				continue
			}
			return a, d.ValueOrNil
		}
	}
	t.Fatalf("probe binding not found for %q", expr)
	return nil, js_ast.Expr{}
}

func TestLocaleSubjectFacts(t *testing.T) {
	decls := `
const lang = navigator.language
const lower = lang.toLowerCase()
const l1 = lang.toLowerCase()
const l2 = l1
const base = lang.split('-')[0]
const stored = localStorage.getItem('language')
const theme = getItem('theme')
const navLower = navigator.language.toLowerCase()
`
	cases := []struct {
		expr string
		want bool
	}{
		{"navigator.language", true},
		{"navigator.languages[0]", true},
		{"document.documentElement.lang", true},
		{"Intl.DateTimeFormat().resolvedOptions().locale", true},
		{"localStorage.getItem('language')", true},
		{"getItem('theme')", false},
		{"getLang()", true},
		{"getLang().toLowerCase()", true},
		{"getRole()", false},
		{"lang", true},
		{"lower", true},
		{"l2", true},
		{"base", true},
		{"stored", true},
		{"theme", false},
		{"navLower", true},
		{"String(lang || '')", true},
		{"(lang || 'en').toLocaleLowerCase()", true},
		{"'Bar'.toLowerCase()", false},
		{"foo(lang)", false},
		{"slang", false},
		{"role", false},
		{"`${lang}`", true},
	}
	for _, tc := range cases {
		a, expr := probeProgram(t, decls, tc.expr)
		if got := a.isLocaleSubject(expr, condCtx{}); got != tc.want {
			t.Errorf("isLocaleSubject(%q) = %v, want %v", tc.expr, got, tc.want)
		}
	}
}

func TestLocaleSubjectParameters(t *testing.T) {
	src := `function f(locale) { const probe = locale === 'zh'; }
function g(l) { const probe = l === 'zh'; }
function h(slang) { const probe = slang === 'zh'; }`
	u, err := jsparse.Parse("params.ts", src, jsparse.LangTS)
	if err != nil {
		t.Fatal(err)
	}
	a := newAnalyzer("params.ts", src, u, func(local int) int { return local })
	a.collectBindings(u.Stmts())
	var probes []js_ast.Expr
	for _, st := range u.Stmts() {
		fn, ok := st.Data.(*js_ast.SFunction)
		if !ok {
			continue
		}
		for _, inner := range fn.Fn.Body.Block.Stmts {
			if loc, ok := inner.Data.(*js_ast.SLocal); ok && len(loc.Decls) > 0 {
				probes = append(probes, loc.Decls[0].ValueOrNil)
			}
		}
	}
	if len(probes) != 3 {
		t.Fatalf("probes = %d", len(probes))
	}
	want := []bool{true, true, false}
	for i, expr := range probes {
		cond := unwrapExpr(expr).Data.(*js_ast.EBinary).Left
		if got := a.isLocaleSubject(cond, condCtx{}); got != want[i] {
			t.Errorf("probe %d subject = %v, want %v", i, got, want[i])
		}
	}
}

func TestLocaleContainerFacts(t *testing.T) {
	decls := `
const lang = navigator.language
const labels = { zh: true, en: true }
const labelsSingle = { zh: true }
const other = { a: true, b: false }
const arr = ['zh', 'en']
const typed = ['zh', 'en'] as const
const nonArr = ['a', 'b']
const frozen = Object.freeze({ zh: true, en: true })
const alias = labels
const mapLocale = new Map([['zh', 'zh'], ['en', 'en']])
const mapDefault = new Map([['default', 'x'], ['zh', 'y']])
const mapOther = new Map([['a', 'A'], ['b', 'B']])
const setLocale = new Set(['zh', 'en'])
const setOther = new Set(['read', 'write'])
`
	type check struct {
		expr string
		fn   string
		want bool
	}
	cases := []check{
		{"['zh', 'en']", "array", true},
		{"['zh']", "array", true},
		{"['a', 'b']", "array", false},
		{"arr", "array", true},
		{"typed", "array", true},
		{"nonArr", "array", false},
		{"Object.keys(labels)", "array", true},
		{"Object.keys(other)", "array", false},
		{"labels", "object", true},
		{"labelsSingle", "object", true},
		{"other", "object", false},
		{"Object.freeze({ zh: true, en: true })", "object", true},
		{"alias", "object", true},
		{"({ [lang]: 'x' })", "object", false},
		{"new Map([['zh', 'zh'], ['en', 'en']])", "map", true},
		{"mapLocale", "map", true},
		{"mapDefault", "map", true},
		{"mapOther", "map", false},
		{"new Map([['a', 'A'], ['b', 'B']])", "map", false},
		{"new Set(['zh', 'en'])", "set", true},
		{"setLocale", "set", true},
		{"setOther", "set", false},
	}
	for _, tc := range cases {
		a, expr := probeProgram(t, decls, tc.expr)
		var got bool
		switch tc.fn {
		case "array":
			got = a.arrayContainerIsLocale(expr, nil)
		case "object":
			got = a.objectIsLocaleKeys(expr, nil)
		case "map":
			got = a.isLocaleMapContainer(expr)
		case "set":
			got = a.isLocaleSetContainer(expr)
		}
		if got != tc.want {
			t.Errorf("%s(%q) = %v, want %v", tc.fn, tc.expr, got, tc.want)
		}
	}
}

func TestLanguageConditionFacts(t *testing.T) {
	decls := `
const lang = navigator.language
const lower = lang.toLowerCase()
const labels = { zh: true, en: true }
const other = { a: true, b: false }
const arr = ['zh', 'en']
const map = new Map([['zh', 'zh'], ['en', 'en']])
const set = new Set(['zh', 'en'])
`
	cases := []struct {
		expr string
		want bool
	}{
		{"lang === 'zh'", true},
		{"'zh' === lang", true},
		{"lang !== 'zh'", true},
		{"lower === 'zh'", true},
		{"lang.startsWith('zh')", true},
		{"lang.toLowerCase().endsWith('zh')", true},
		{"arr.includes(lang)", true},
		{"arr.indexOf(lang) >= 0", true},
		{"['a', 'b'].includes(lang)", false},
		{"lang in labels", true},
		{"lang in other", false},
		{"Object.hasOwn(labels, lang)", true},
		{"Object.prototype.hasOwnProperty.call(labels, lang)", true},
		{"labels.hasOwnProperty(lang)", true},
		{"Object.keys(labels).includes(lang)", true},
		{"Object.keys(labels).some((k) => k === lang)", true},
		{"labels[lang]", true},
		{"other[lang]", false},
		{"labels[lang] != null", false},
		{"labels[lang]?.label", false},
		{"map.has(lang)", true},
		{"set.has(lang)", true},
		{"/^zh/i.test(lang)", true},
		{"/^zh/i.test(getRole())", false},
		{"lang.match(/^zh/i) !== null", true},
		{"lang.search(/^zh/i) >= 0", true},
		{"arr.some((x) => x === lang)", true},
		{"arr.findIndex((x) => x === lang) >= 0", true},
		{"arr.every((x) => x !== lang)", true},
		{"arr.some((x) => lang.startsWith(x))", true},
		{"foo(lang) === 'en'", false},
		{"action === 'zh'", false},
		{"isReady", false},
	}
	for _, tc := range cases {
		a, expr := probeProgram(t, decls, tc.expr)
		if got := a.isLanguageCondition(expr, condCtx{}); got != tc.want {
			t.Errorf("isLanguageCondition(%q) = %v, want %v", tc.expr, got, tc.want)
		}
	}
}

func TestShadowedBindingSubject(t *testing.T) {
	src := `const lang = navigator.language
const low = lang.toLowerCase()
const outer = low === 'zh'
{
  const low = other.toLowerCase()
  const inner = low === 'zh'
}`
	u, err := jsparse.Parse("shadow.ts", src, jsparse.LangTS)
	if err != nil {
		t.Fatal(err)
	}
	a := newAnalyzer("shadow.ts", src, u, func(local int) int { return local })
	a.collectBindings(u.Stmts())
	lefts := map[string]js_ast.Expr{}
	var collect func([]js_ast.Stmt)
	collect = func(stmts []js_ast.Stmt) {
		for _, st := range stmts {
			switch v := st.Data.(type) {
			case *js_ast.SLocal:
				for _, d := range v.Decls {
					id, ok := d.Binding.Data.(*js_ast.BIdentifier)
					if !ok {
						continue
					}
					name := a.symName(id.Ref)
					if name != "outer" && name != "inner" {
						continue
					}
					if bin, ok := unwrapExpr(d.ValueOrNil).Data.(*js_ast.EBinary); ok {
						lefts[name] = bin.Left
					}
				}
			case *js_ast.SBlock:
				collect(v.Stmts)
			}
		}
	}
	collect(u.Stmts())
	if len(lefts) != 2 {
		t.Fatalf("left expressions = %d", len(lefts))
	}
	if !a.isLocaleSubject(lefts["outer"], condCtx{}) {
		t.Fatal("outer low should resolve to lang.toLowerCase() and be a locale subject")
	}
	if a.isLocaleSubject(lefts["inner"], condCtx{}) {
		t.Fatal("shadowed inner low should resolve to other.toLowerCase() and not be a locale subject")
	}
}
