package text

import (
	"fmt"
	"reflect"
	"testing"
)

type boolCase struct {
	value string
	want  bool
}

func runBoolCases(t *testing.T, fn func(string) bool, cases []boolCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%q", tc.value), func(t *testing.T) {
			if got := fn(tc.value); got != tc.want {
				t.Fatalf("%s(%q) = %v, want %v", t.Name(), tc.value, got, tc.want)
			}
		})
	}
}

func TestIsLocaleCode(t *testing.T) {
	runBoolCases(t, IsLocaleCode, []boolCase{
		{"en", true},
		{"EN", true},
		{"zh", true},
		{"zh-CN", true},
		{"zh_CN", true},
		{"zh-Hans", true},
		{"zh_Hans", true},
		{"zh-Hant-TW", true},
		{"en-US", true},
		{"EN-us", true},
		{"es-419", true},
		{" en ", true},
		{"zh", true},
		{"eng", false},
		{"Log-in", false},
		{"Wi-Fi", false},
		{"a", false},
		{"zh-", false},
		{"-zh", false},
		{"zh--CN", false},
		{"zh CN", false},
		{"zh-CN-x", false},
		{"en-USA", false},
		{"en-1234", false},
		{"zh-Han", false},
		{"", false},
		{"   ", false},
		{"中文", false},
		{"xx-YY", false},
	})
}

func TestSplitIdentifierTokens(t *testing.T) {
	cases := []struct {
		ident string
		want  []string
	}{
		{"", nil},
		{"___", nil},
		{"lang", []string{"lang"}},
		{"userLanguage", []string{"user", "Language"}},
		{"currentLocale", []string{"current", "Locale"}},
		{"languageName", []string{"language", "Name"}},
		{"XMLHttpRequest", []string{"XMLHttp", "Request"}},
		{"foo_bar-baz", []string{"foo", "bar", "baz"}},
		{"foo2Bar", []string{"foo2", "Bar"}},
		{"foo2bar", []string{"foo2bar"}},
		{"aB", []string{"a", "B"}},
		{"LANG", []string{"LANG"}},
	}
	for _, tc := range cases {
		t.Run(tc.ident, func(t *testing.T) {
			got := SplitIdentifierTokens(tc.ident)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("SplitIdentifierTokens(%q) = %#v, want %#v", tc.ident, got, tc.want)
			}
		})
	}
}

func TestIdentifierHasLanguageToken(t *testing.T) {
	runBoolCases(t, IdentifierHasLanguageToken, []boolCase{
		{"lang", true},
		{"language", true},
		{"languages", true},
		{"locale", true},
		{"locales", true},
		{"LANG", true},
		{"Language", true},
		{"userLanguage", true},
		{"currentLocale", true},
		{"languageName", true},
		{"user-lang", true},
		{"language_code", true},
		{"x", true},
		{"a", true},
		{"X", false},
		{"l1", false},
		{"xy", false},
		{"", false},
		{"user", false},
		{"translation", false},
		{"localization", false},
		{"i18n", false},
		{"country", false},
	})
}

func TestLooksLikeUserText(t *testing.T) {
	runBoolCases(t, LooksLikeUserText, []boolCase{
		{"Hello", true},
		{"Hello world", true},
		{"  Hi  ", true},
		{"你好", true},
		{"OK", true},
		{"", false},
		{"   ", false},
		{"a", false},
		{"  a  ", false},
		{"123", false},
		{"http://example.com", false},
		{"HTTPS://example.com", false},
		{"application/json", false},
		{"text/plain", false},
		{"image/png", false},
		{"json:{}", false},
		{"utf-8", false},
		{"#fff", false},
		{"/api/users", false},
		{"./foo", false},
		{"../bar", false},
	})
}

func TestLooksLikeCode(t *testing.T) {
	runBoolCases(t, LooksLikeCode, []boolCase{
		{"a => b", true},
		{"a && b", true},
		{"a || b", true},
		{"foo::bar", true},
		{"alert()", true},
		{"arr[]", true},
		{"{x}", true},
		{"<?php", true},
		{"$var", true},
		{"Costs $5 today", false},
		{"a == b", true},
		{"a != b", true},
		{"i++", true},
		{"x--", true},
		{"line1\nline2", true},
		{"None", false},
		{"Return", false},
		{"YYYY-MM-DD", true},
		{"HH:mm", true},
		{"true", true},
		{"false", true},
		{"null", true},
		{"undefined", true},
		{"none", true},
		{"return", true},
		{"const", true},
		{"%s", true},
		{"{foo}", true},
		{"foo;", true},
		{".env", true},
		{"reading:read", true},
		{"12:30", true},
		{"Hello world", false},
		{"Hello, world!", false},
		{"Save changes", false},
		{"OK", false},
		{"Sign in", false},
		{"Note: hello", false},
		{"Hello: world", false},
		{"FooBar", false},
		{"", false},
		{"Hello.", false},
		{"Version 1.2", false},
		{"https://example.com", false},
	})
}

func TestLooksLikeDateTimeFormatToken(t *testing.T) {
	runBoolCases(t, LooksLikeDateTimeFormatToken, []boolCase{
		{"YYYY-MM-DD", true},
		{"yyyy-mm-dd", true},
		{"MM/YY", true},
		{"HH:mm", true},
		{"HH:mm:ss", true},
		{"YYYY.MM.DD", true},
		{"YYYY MM DD", true},
		{"YYYY年MM月", true},
		{"YYYY年MM月DD日", true},
		{"yyyy", true},
		{"MM", true},
		{"DD", true},
		{"HH", true},
		{"SS", true},
		{"YYYYMMDD", true},
		{"", false},
		{"   ", false},
		{"Hello", false},
		{"Today", false},
		{"YYYY-MM-DDTHH:mm:ss", false},
		{"1234-56-78", false},
		{"a", false},
		{"Year", false},
		{"123", false},
		{"YYYY-YYYY-YYYY-YYYY-YYYY-YYYY-YYYY-YYYY-YYYY", false},
	})
}

func TestLooksLikeCodeForBranchCopy(t *testing.T) {
	runBoolCases(t, LooksLikeCodeForBranchCopy, []boolCase{
		{"mode === 'en' ? 'Hello' : '你好'", true},
		{"a => b", true},
		{"foo()", true},
		{"line1\nline2", true},
		{"None", false},
		{"Return", false},
		{"a && b()", true},
		{"a || x;", true},
		{"Hello world", false},
		{"Hello || World", false},
		{"'Hello' && 'World'", false},
		{"a && b", false},
		{"foo & bar", false},
		{"a || b ? 'x' : 'y'", false},
		{"", false},
	})
}

func TestLooksLikeTechnicalLiteral(t *testing.T) {
	runBoolCases(t, LooksLikeTechnicalLiteral, []boolCase{
		{"", true},
		{"   ", true},
		{"en", true},
		{"zh-CN", true},
		{"zh_Hans", true},
		{"foo.bar", true},
		{"a.b.c", true},
		{"user.name", true},
		{"background.color", true},
		{"a1.b-2", true},
		{"x.y", true},
		{"Hello", false},
		{"Hello world", false},
		{"foo.", false},
		{".foo", false},
		{"foo..bar", false},
		{"foo bar.baz", false},
		{"en hello", false},
		{"Save changes", false},
		{"foo/bar", false},
		{"hello-world", false},
	})
}

func TestLooksLikeCSSStyling(t *testing.T) {
	runBoolCases(t, LooksLikeCSSStyling, []boolCase{
		{"", true},
		{"  ", true},
		{"color: red", true},
		{"font-weight: 600", true},
		{"background-color: #fff", true},
		{"margin:0", true},
		{"display: flex", true},
		{"-webkit-transform: none", true},
		{"aspect-ratio: 16/9", true},
		{"btn-primary", true},
		{"bg-red", true},
		{"text-red-500", true},
		{"foo_bar", true},
		{"btn__icon", true},
		{"btn--primary", true},
		{"leading-4", true},
		{"mt-2", true},
		{"rounded-lg", true},
		{"Hello", false},
		{"Hello world", false},
		{"Save changes", false},
		{"Sign in", false},
		{"Button", false},
		{"foo-bar", false},
		{"container-fluid", false},
		{"color:", false},
		{"Button: click", false},
		{"Save: now", false},
		{"font size", false},
	})
}

func TestLooksLikeCSSClassToken(t *testing.T) {
	runBoolCases(t, LooksLikeCSSClassToken, []boolCase{
		{"btn-primary", true},
		{"bg-red", true},
		{"text-red-500", true},
		{"foo_bar", true},
		{"btn__icon", true},
		{"btn--primary", true},
		{"leading-4", true},
		{"mt-2", true},
		{"px-4", true},
		{"text-white", true},
		{"bg-blue-500", true},
		{"foo-bar-2", true},
		{"foo-danger", true},
		{"sm-flex", true},
		{"max-w-md", true},
		{"", false},
		{"   ", false},
		{"btn", false},
		{"btn primary", false},
		{"Btn-primary", false},
		{"foo-bar", false},
		{"a-b", false},
		{"foo_", false},
		{"foo-", false},
		{"btn-1/2", false},
		{"123-btn", false},
		{"Foo-Bar", false},
		{"btn--", false},
		{"登录按钮", false},
	})
}

func TestIsCSSDeclaration(t *testing.T) {
	runBoolCases(t, IsCSSDeclaration, []boolCase{
		{"color: red", true},
		{"font-weight: 600", true},
		{"margin:0", true},
		{"padding-left: 1rem", true},
		{"-webkit-transform: none", true},
		{"webkit-transform: none", true},
		{"aspect-ratio: 16/9", true},
		{"content: ''", true},
		{"", false},
		{"color", false},
		{"color:", false},
		{" color : ", false},
		{": red", false},
		{"Color: red", false},
		{"BACKGROUND: red", false},
		{"foo: bar", false},
		{"a:b", false},
		{"color: {red}", false},
		{"color: red}", false},
		{"font size: 12px", false},
		{"123: red", false},
	})
}

func TestLooksLikeInterpolatedCSSClassTemplate(t *testing.T) {
	runBoolCases(t, LooksLikeInterpolatedCSSClassTemplate, []boolCase{
		{"btn-${size}", true},
		{"text-${color}-500", true},
		{"bg-${tone}", true},
		{"btn__${part}", true},
		{"px-${n}", true},
		{"border-${side}-2", true},
		{"btn-${a} ${b}", true},
		{"Hello ${name}", false},
		{"${size}", false},
		{"item-${id}", false},
		{"Hello ${name}!", false},
		{"Save ${count} items", false},
		{"btn-${size}!", false},
		{"btn ${size}", false},
		{"${x} ${y}", false},
		{"header-${title}", false},
		{"item-${id}-${name}", false},
		{"unknown-${x}", false},
		{"plain", false},
	})
}

func TestTemplateInterpolationRanges(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  [][2]int
	}{
		{"none", "plain text", nil},
		{"simple", "btn-${size}", [][2]int{{6, 10}}},
		{"multiple", "${a} ${b}", [][2]int{{2, 3}, {7, 8}}},
		{"spaces", "a ${ b + c } d", [][2]int{{4, 11}}},
		{"escaped", `escaped \${x}`, nil},
		{"nested template", "${`a${b}c`}", [][2]int{{2, 10}}},
		{"string brace", `${fn("}")}`, [][2]int{{2, 9}}},
		{"comment brace", `${/*}*/ x}`, [][2]int{{2, 9}}},
		{"regex brace", `${/}/.test(x)}`, [][2]int{{2, 13}}},
		{"nested braces", "${ {x: 1} }", [][2]int{{2, 10}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := TemplateInterpolationRanges(tc.value)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("TemplateInterpolationRanges(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestUnescapeTemplateText(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"", ""},
		{`Hello\nWorld`, "Hello\nWorld"},
		{`a\tb`, "a\tb"},
		{`a\rb`, "a\rb"},
		{`quote\"`, `quote"`},
		{`back\\slash`, `back\slash`},
		{`\u0041`, "A"},
		{`\x41`, "A"},
		{`\u00e9`, "é"},
		{`\u{1F600}`, "😀"},
		{`\uD83D\uDE00`, "😀"},
		{`\uD83D\u{DE00}`, "😀"},
		{`Null \0 x`, "Null \x00 x"},
		{`octal \101`, "octal A"},
		{`octal \400`, "octal  0"},
		{`octal \777`, "octal ?7"},
		{`escaped \${name} and ${real}`, "escaped ${name} and ${real}"},
		{`\$\{notInterp\}`, "${notInterp}"},
		{`line1\` + "\n" + `line2`, "line1line2"},
		{`trailing\`, `trailing\`},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			if got := UnescapeTemplateText(tc.raw); got != tc.want {
				t.Fatalf("UnescapeTemplateText(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestDecodeTemplateText(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{`Caf\u00e9 ${name}`, "Café ${name}"},
		{`It\'s ${count} item${count === 1 ? '' : 's'}`, "It's ${count} item${count === 1 ? '' : 's'}"},
		{`K12 \${literal} and ${name} items`, "K12 ${literal} and ${name} items"},
		{`\uD83D\uDE00 smile`, "😀 smile"},
		{`\uD83D\u{DE00} smile`, "😀 smile"},
		{`Null \0 ${name} end`, "Null \x00 ${name} end"},
		{`\u{0000041}bc ${name}`, "Abc ${name}"},
		{`brace ${fn("}")} ok`, `brace ${fn("}")} ok`},
	}
	for _, tc := range cases {
		if got := DecodeTemplateText(tc.raw); got != tc.want {
			t.Errorf("DecodeTemplateText(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestTemplateStaticText(t *testing.T) {
	cases := []struct {
		raw        string
		rawText    string
		staticText string
	}{
		{"plain", "plain", "plain"},
		{"btn-${size}", "btn-", "btn-"},
		{"Hello ${name}!", "Hello !", "Hello !"},
		{"a ${x} b", "a  b", "a b"},
		{"  Hello   ${name}   world  ", "  Hello      world  ", "Hello world"},
		{`Hello\n${name}`, "Hellon", "Hello"},
		{`a\nb`, "anb", "a b"},
		{"line1\nline2", "line1\nline2", "line1 line2"},
		{"${a}${b}", "", ""},
		{"escaped \\${x}", "escaped ${x}", "escaped {x}"},
		{"${`a${b}c`}", "", ""},
		{`x ${fn("}")} y`, "x  y", "x y"},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			if got := TemplateStaticTextRaw(tc.raw); got != tc.rawText {
				t.Fatalf("TemplateStaticTextRaw(%q) = %q, want %q", tc.raw, got, tc.rawText)
			}
			if got := TemplateStaticText(tc.raw); got != tc.staticText {
				t.Fatalf("TemplateStaticText(%q) = %q, want %q", tc.raw, got, tc.staticText)
			}
		})
	}
}

func TestTemplateStaticTextDecoded(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"plain", "plain"},
		{`Caf\u00e9 ${name}`, "Café"},
		{`K11 total \${amount} items`, "K11 total value items"},
		{`\${name} is required`, "value is required"},
		{`\${name} \${count}`, "value value"},
		{`\x62tn-${size}`, "btn-"},
		{`Hello ${name}!`, "Hello !"},
		{`line1\nline2`, "line1 line2"},
	}
	for _, tc := range cases {
		if got := TemplateStaticTextDecoded(tc.raw); got != tc.want {
			t.Errorf("TemplateStaticTextDecoded(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestTemplateSample(t *testing.T) {
	cases := []struct {
		name         string
		quasis       []string
		exprs        []string
		sourceSample string
		placeholders []string
		params       []string
	}{
		{
			name:         "single placeholder",
			quasis:       []string{"", " items"},
			exprs:        []string{"count"},
			sourceSample: "{count} items",
			placeholders: []string{"count"},
			params:       []string{"count: count"},
		},
		{
			name:         "wrapped placeholder",
			quasis:       []string{"Hi ", "!"},
			exprs:        []string{"name"},
			sourceSample: "Hi {name}!",
			placeholders: []string{"name"},
			params:       []string{"name: name"},
		},
		{
			name:         "two placeholders",
			quasis:       []string{"Hi ", " ", "!"},
			exprs:        []string{"a", "b"},
			sourceSample: "Hi {a} {b}!",
			placeholders: []string{"a", "b"},
			params:       []string{"a: a", "b: b"},
		},
		{
			name:         "escapes resolved",
			quasis:       []string{`Hello\n`, `\t!`},
			exprs:        []string{"name"},
			sourceSample: "Hello\n{name}\t!",
			placeholders: []string{"name"},
			params:       []string{"name: name"},
		},
		{
			name:         "complex expression",
			quasis:       []string{"", " of ", ""},
			exprs:        []string{"a + b", "count"},
			sourceSample: "{value} of {count}",
			placeholders: []string{"value", "count"},
			params:       []string{"value: a + b", "count: count"},
		},
		{
			name:         "missing quasis",
			quasis:       nil,
			exprs:        []string{"x"},
			sourceSample: "{x}",
			placeholders: []string{"x"},
			params:       []string{"x: x"},
		},
		{
			name:         "no expressions",
			quasis:       []string{"plain"},
			exprs:        nil,
			sourceSample: "plain",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sample, placeholders, params := TemplateSample(tc.quasis, tc.exprs)
			if sample != tc.sourceSample {
				t.Fatalf("TemplateSample sample = %q, want %q", sample, tc.sourceSample)
			}
			if !reflect.DeepEqual(placeholders, tc.placeholders) {
				t.Fatalf("TemplateSample placeholders = %v, want %v", placeholders, tc.placeholders)
			}
			if !reflect.DeepEqual(params, tc.params) {
				t.Fatalf("TemplateSample params = %v, want %v", params, tc.params)
			}
		})
	}
}

func TestInterpolatedCatalogTemplate(t *testing.T) {
	cases := []struct {
		name         string
		value        string
		sourceSample string
		placeholders []string
		params       []string
	}{
		{
			name:         "feedback example",
			value:        "${count} items",
			sourceSample: "{count} items",
			placeholders: []string{"count"},
			params:       []string{"count: count"},
		},
		{
			name:         "wrapped identifier",
			value:        "Hello ${name}!",
			sourceSample: "Hello {name}!",
			placeholders: []string{"name"},
			params:       []string{"name: name"},
		},
		{
			name:         "complex and identifier",
			value:        "${a + b} of ${count}",
			sourceSample: "{value} of {count}",
			placeholders: []string{"value", "count"},
			params:       []string{"value: a + b", "count: count"},
		},
		{
			name:         "escaped static text",
			value:        `Hi\n${name}\t`,
			sourceSample: "Hi\n{name}\t",
			placeholders: []string{"name"},
			params:       []string{"name: name"},
		},
		{
			name:         "nested template expression",
			value:        "Hi ${`nested ${x}`}",
			sourceSample: "Hi {value}",
			placeholders: []string{"value"},
			params:       []string{"value: `nested ${x}`"},
		},
		{
			name:         "string with brace in expression",
			value:        `${fn("}")} done`,
			sourceSample: "{value} done",
			placeholders: []string{"value"},
			params:       []string{`value: fn("}")`},
		},
		{
			name:         "regex with brace in expression",
			value:        `${/}/.test(x)} ok`,
			sourceSample: "{value} ok",
			placeholders: []string{"value"},
			params:       []string{"value: /}/.test(x)"},
		},
		{
			name:         "multiple mixed expressions",
			value:        "Total: ${count} item${count === 1 ? '' : 's'}",
			sourceSample: "Total: {count} item{value}",
			placeholders: []string{"count", "value"},
			params:       []string{"count: count", `value: count === 1 ? '' : 's'`},
		},
		{
			name:         "no interpolation",
			value:        "no interpolation",
			sourceSample: "no interpolation",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sample, placeholders, params := InterpolatedCatalogTemplate(tc.value)
			if sample != tc.sourceSample {
				t.Fatalf("InterpolatedCatalogTemplate(%q) sample = %q, want %q", tc.value, sample, tc.sourceSample)
			}
			if !reflect.DeepEqual(placeholders, tc.placeholders) {
				t.Fatalf("InterpolatedCatalogTemplate(%q) placeholders = %v, want %v", tc.value, placeholders, tc.placeholders)
			}
			if !reflect.DeepEqual(params, tc.params) {
				t.Fatalf("InterpolatedCatalogTemplate(%q) params = %v, want %v", tc.value, params, tc.params)
			}
		})
	}
}

func TestLooksLikeTechnicalMapValue(t *testing.T) {
	runBoolCases(t, LooksLikeTechnicalMapValue, []boolCase{
		{"", true},
		{"   ", true},
		{"en", true},
		{"zh-CN", true},
		{"foo.bar", true},
		{"GET", true},
		{"POST", true},
		{"PUT", true},
		{"PATCH", true},
		{"DELETE", true},
		{"HEAD", true},
		{"OPTIONS", true},
		{"TRACE", true},
		{"CONNECT", true},
		{"USD", true},
		{"CNY", true},
		{"EUR", true},
		{"ltr", true},
		{"rtl", true},
		{"LTR", true},
		{"RTL", true},
		{"GMT", true},
		{"GMT+8", true},
		{"GMT+08:00", true},
		{"UTC", true},
		{"UTC-5", true},
		{"Asia/Shanghai", true},
		{"Europe/Berlin", true},
		{"America/New_York", true},
		{"Etc/GMT+8", true},
		{"Africa/Cairo", true},
		{"Pacific/Auckland", true},
		{"Indian/Maldives", true},
		{"Asia/", true},
		{"Hello", false},
		{"Hello world", false},
		{"Sign in", false},
		{"Save changes", false},
		{"get", false},
		{"post", false},
		{"usd", false},
		{"utc", false},
		{"gmt+8", false},
		{"Asia", false},
		{"Local time", false},
		{"foo/bar", false},
		{"Asia Shanghai", false},
		{"EST", false},
		{"Invalid/Zone", false},
	})
}

func TestMapKeyIsTechnical(t *testing.T) {
	runBoolCases(t, MapKeyIsTechnical, []boolCase{
		{"method", true},
		{"Method", true},
		{"METHOD", true},
		{"path", true},
		{"url", true},
		{"uri", true},
		{"href", true},
		{"src", true},
		{"headers", true},
		{"header", true},
		{"query", true},
		{"params", true},
		{"options", true},
		{"color", true},
		{"background", true},
		{"backgroundColor", true},
		{"background-color", true},
		{"font-weight", true},
		{"font_weight", true},
		{"fontSize", true},
		{"fontFamily", true},
		{"border", true},
		{"margin", true},
		{"padding", true},
		{"display", true},
		{"position", true},
		{"width", true},
		{"height", true},
		{"class", true},
		{"className", true},
		{"style", true},
		{"type", true},
		{"status", true},
		{"code", true},
		{"id", true},
		{"key", true},
		{"token", true},
		{"locale", true},
		{"lang", true},
		{"language", true},
		{"timezone", true},
		{"currency", true},
		{"direction", true},
		{"format", true},
		{"date", true},
		{"time", true},
		{"event", true},
		{"action", true},
		{"channel", true},
		{"endpoint", true},
		{"host", true},
		{"port", true},
		{"protocol", true},
		{"scheme", true},
		{"accept", true},
		{"content-type", true},
		{"cache", true},
		{"credentials", true},
		{"redirect", true},
		{"referrer", true},
		{" content-type ", true},
		{"", false},
		{"title", false},
		{"label", false},
		{"name", false},
		{"message", false},
		{"placeholder", false},
		{"text", false},
		{"onClick", false},
		{"data", false},
		{"items", false},
		{"description", false},
		{"button", false},
		{"close", false},
		{"confirm", false},
		{"bgColor", false},
		{"user_name", false},
		{"classList", false},
		{"pathName", false},
	})
}

func TestTechnicalMixedHealthUnits(t *testing.T) {
	runBoolCases(t, LooksLikeTechnicalMixedTextFragment, []boolCase{
		{"min", true},
		{"HR", false},
		{"Mi", false},
		{"FT", false},
		{"mL", true},
		{"dL", true},
		{"mmHg", true},
		{"rpm", true},
		{"spO2", true},
		{"min/km", true},
		{"mL/kg/min", true},
		{"mmol/L", true},
		{"reps", true},
		{"sets", true},
		{"s/min", true},
		{"kg/m2", true},
		{"mL/min", true},
		{"g/L", true},
		{"ML", false},
		{"Hr", false},
		{"mg", true},
		{"lb", true},
		{"hr", true},
		{"bpm", true},
		{"kcal", true},
		{"mi", true},
		{"ft", true},
		{"ml", true},
		{"spm", true},
		{"km", true},
		{"kg", true},
		{"s", true},
		{"tokens", false},
		{"Key", false},
		{"UV", false},
		{"OK/No", false},
		{"Hi/By", false},
		{"元", false},
		{"共", false},
	})
}
