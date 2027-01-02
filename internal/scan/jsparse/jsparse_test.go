package jsparse

import (
	"strings"
	"testing"

	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/js_ast"
)

func TestParseEachLanguage(t *testing.T) {
	cases := []struct {
		name string
		lang Lang
		src  string
	}{
		{"js", LangJS, `const y = lang === 'zh' ? '中文' : 'English';`},
		{"jsx", LangJSX, `const f = () => <div title="Hi">Hello {name}</div>;`},
		{"ts", LangTS, `const x: string = foo<string>(1) as unknown as string; const y = a?.b ?? c;`},
		{"tsx", LangTSX, `const f = (p: {a:string}) => <div title="Hi">Hello {p.a}</div>;`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := Parse(tc.name, tc.src, tc.lang)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if u.AST == nil || len(u.Stmts()) == 0 {
				t.Fatalf("expected statements, got %#v", u.AST)
			}
		})
	}
}

func TestParseErrorReportsLocation(t *testing.T) {
	_, err := Parse("broken.ts", "const x: = 1;", LangTS)
	if err == nil {
		t.Fatal("expected parse error")
	}
	if !strings.Contains(err.Error(), "broken.ts") {
		t.Fatalf("error missing path: %v", err)
	}
}

func TestParsePreservesIfAndCallNodes(t *testing.T) {
	src := `const lang = navigator.language;
const y = lang === 'zh' ? '中文' : 'English';
const arr = ['zh', 'en'];
const r = arr.includes(lang) ? '中文' : 'English';
`
	u, err := Parse("a.js", src, LangJS)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var sawIf, sawCall, sawArray bool
	for _, st := range u.Stmts() {
		loc, ok := st.Data.(*js_ast.SLocal)
		if !ok {
			continue
		}
		for _, d := range loc.Decls {
			switch v := d.ValueOrNil.Data.(type) {
			case *js_ast.EIf:
				sawIf = true
				if _, ok := v.Test.Data.(*js_ast.ECall); ok {
					sawCall = true
				}
			case *js_ast.EArray:
				sawArray = true
			}
		}
	}
	if !sawIf || !sawCall || !sawArray {
		t.Fatalf("missing expected nodes: if=%v call=%v array=%v", sawIf, sawCall, sawArray)
	}
}

func TestParseSymbolsDistinguishShadowing(t *testing.T) {
	src := `const low = lang.toLowerCase();
{
  const low = other.toLowerCase();
  low === 'zh';
}
low === 'zh';`
	u, err := Parse("shadow.js", src, LangJS)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	count := 0
	for _, sym := range u.Symbols {
		if sym.OriginalName == "low" {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("expected shadowed bindings to have distinct symbols, got %d", count)
	}
}

func TestStringValueUTF16(t *testing.T) {
	src := `const s = '中文😀';`
	u, err := Parse("u.js", src, LangJS)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var got string
	for _, st := range u.Stmts() {
		if loc, ok := st.Data.(*js_ast.SLocal); ok {
			for _, d := range loc.Decls {
				if s, ok := d.ValueOrNil.Data.(*js_ast.EString); ok {
					got = StringValue(s.Value)
				}
			}
		}
	}
	if got != "中文😀" {
		t.Fatalf("StringValue = %q", got)
	}
}

func TestLiteralContentSpan(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{`'Hello'`, "Hello"},
		{`"a\"b"`, `a\"b`},
		{"`Hello ${name} items`", "Hello ${name} items"},
		{"`a ${`nested ${x}`} b`", "a ${`nested ${x}`} b"},
	}
	for _, tc := range cases {
		start, end, ok := LiteralContentSpan(tc.src, 0)
		if !ok {
			t.Fatalf("LiteralContentSpan(%q) failed", tc.src)
		}
		if got := tc.src[start:end]; got != tc.want {
			t.Fatalf("LiteralContentSpan(%q) = %q, want %q", tc.src, got, tc.want)
		}
	}
}

func TestLangForExtAndVue(t *testing.T) {
	cases := map[string]Lang{".js": LangJS, ".mjs": LangJS, ".jsx": LangJSX, ".ts": LangTS, ".tsx": LangTSX}
	for ext, want := range cases {
		got, ok := LangForExt(ext)
		if !ok || got != want {
			t.Fatalf("LangForExt(%q) = %v,%v want %v", ext, got, ok, want)
		}
	}
	if _, ok := LangForExt(".vue"); ok {
		t.Fatal("vue must be handled by the SFC splitter")
	}
	if got := LangForVueScript("ts"); got != LangTS {
		t.Fatalf("LangForVueScript(ts) = %v", got)
	}
	if got := LangForVueScript(""); got != LangJS {
		t.Fatalf("LangForVueScript(empty) = %v", got)
	}
}

func TestParseRegexAndJSXNodes(t *testing.T) {
	u, err := Parse("r.js", `const re = /^zh/i;`, LangJS)
	if err != nil {
		t.Fatalf("Parse regex: %v", err)
	}
	var regExp *js_ast.ERegExp
	for _, st := range u.Stmts() {
		if loc, ok := st.Data.(*js_ast.SLocal); ok {
			for _, d := range loc.Decls {
				if re, ok := d.ValueOrNil.Data.(*js_ast.ERegExp); ok {
					regExp = re
				}
			}
		}
	}
	if regExp == nil || !strings.Contains(regExp.Value, "^zh") || !strings.Contains(regExp.Value, "i") {
		t.Fatalf("unexpected ERegExp: %#v", regExp)
	}

	u2, err := Parse("x.tsx", `const el = <div title="Hi">Hello {name}</div>;`, LangTSX)
	if err != nil {
		t.Fatalf("Parse JSX: %v", err)
	}
	var jsx *js_ast.EJSXElement
	for _, st := range u2.Stmts() {
		if loc, ok := st.Data.(*js_ast.SLocal); ok {
			for _, d := range loc.Decls {
				if el, ok := d.ValueOrNil.Data.(*js_ast.EJSXElement); ok {
					jsx = el
				}
			}
		}
	}
	if jsx == nil || len(jsx.Properties) != 1 || len(jsx.NullableChildren) < 2 {
		t.Fatalf("unexpected JSX node: %#v", jsx)
	}
	foundText := false
	for _, child := range jsx.NullableChildren {
		if child.Data == nil {
			continue
		}
		if txt, ok := child.Data.(*js_ast.EJSXText); ok && strings.Contains(txt.Raw, "Hello") {
			foundText = true
		}
	}
	if !foundText {
		t.Fatal("JSX text child not preserved")
	}
}
