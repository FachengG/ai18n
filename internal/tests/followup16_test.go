package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestFrontendDynamicTemplateKeyPatternsProtectFromPrune(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	add := func(key, source string) {
		t.Helper()
		if _, err := m.AddMessage(ai18n.MessageInput{Source: source, Key: key, Scope: "frontend", Translations: map[string]string{"zh-CN": source + "-zh"}}); err != nil {
			t.Fatalf("AddMessage %s: %v", key, err)
		}
	}
	for key, source := range map[string]string{
		"views.report.week":       "Weekly report",
		"views.report.month":      "Monthly report",
		"views.report.year":       "Yearly report",
		"views.report.unused":     "Unused report",
		"a.alpha":                 "Alpha",
		"a.beta":                  "Beta",
		"views.foo.title":         "Foo title",
		"views.bar.title":         "Bar title",
		"views.extra":             "Extra view",
		"sync.lifecycle.live":     "Live",
		"sync.lifecycle.disabled": "Disabled",
		"login.back":              "Back to login",
		"login.unused":            "Unused login",
		"views.cond.week":         "Cond weekly",
		"views.cond.month":        "Cond monthly",
		"views.cond.unused":       "Cond unused",
		"helpers.week":            "Helper weekly",
		"helpers.month":           "Helper monthly",
		"helpers.unused":          "Helper unused",
		"views.concat.week":       "Concat weekly",
		"views.concat.month":      "Concat monthly",
		"views.concat.year":       "Concat yearly",
		"views.concat.extra":      "Concat extra",
	} {
		add(key, source)
	}
	m.FrontendSourceDirs = []string{"web"}
	libWriteFile(t, filepath.Join(root, "web", "report.ts"),
		"export function reportLabel(t: (key: string) => string, period: \"week\" | \"month\" | \"year\") { return t(`views.report.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "helper.ts"),
		"export function reportKey(period: \"week\" | \"month\") { return `helpers.${period}` }\n")
	libWriteFile(t, filepath.Join(root, "web", "cond.ts"),
		"export function condLabel(t: (key: string) => string, flag: boolean) { return t(`views.cond.${flag ? \"week\" : \"month\"}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "ternary-in-template.ts"),
		"export function fail(t: (k: string) => string, ok: boolean, reason: string) { return new Error(`${reason} ${t(ok ? 'a.alpha' : 'a.beta')}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "concat.ts"),
		"export function concatLabel(t: (key: string) => string, period: \"week\" | \"month\" | \"year\") { return t(\"views.concat.\" + period) }\n")
	libWriteFile(t, filepath.Join(root, "web", "multi.ts"),
		"export function sectionTitle(t: (key: string) => string, section: string) { return t(`views.${section}.title`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "sync.ts"),
		"export function lifecycleLabel(t: (key: string) => string, state: string) { return t(`sync.lifecycle.${state}`) }\n")
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	unused := map[string]bool{}
	for _, key := range report.UnusedKeys {
		unused[key] = true
	}
	for _, protected := range []string{
		"views.report.week", "views.report.month", "views.report.year",
		"views.concat.week", "views.concat.month", "views.concat.year",
		"a.alpha", "a.beta",
		"views.foo.title", "views.bar.title",
		"sync.lifecycle.live", "sync.lifecycle.disabled",
		"views.cond.week", "views.cond.month",
		"helpers.week", "helpers.month",
	} {
		if unused[protected] {
			t.Errorf("dynamic key %q reported unused; unused=%v", protected, report.UnusedKeys)
		}
	}
	for _, removable := range []string{"views.report.unused", "views.concat.extra", "views.extra", "login.back", "login.unused", "views.cond.unused", "helpers.unused"} {
		if !unused[removable] {
			t.Errorf("expected %q unused; unused=%v", removable, report.UnusedKeys)
		}
	}
	if report.FrontendDynamicUsages == 0 {
		t.Errorf("expected dynamic usage count to reflect template/concatenation prefixes")
	}
	prune, err := m.PruneUnusedMessages(true, true)
	if err != nil {
		t.Fatalf("PruneUnusedMessages dry-run: %v", err)
	}
	removed := map[string]bool{}
	for _, key := range prune.RemovedKeys {
		removed[key] = true
	}
	for _, protected := range []string{
		"views.report.week", "views.report.month", "views.report.year",
		"views.concat.week", "views.concat.month", "views.concat.year",
		"a.alpha", "a.beta", "views.foo.title", "views.bar.title",
		"sync.lifecycle.live", "sync.lifecycle.disabled",
		"views.cond.week", "views.cond.month",
		"helpers.week", "helpers.month",
	} {
		if removed[protected] {
			t.Errorf("prune would remove dynamic key %q; removed=%v", protected, prune.RemovedKeys)
		}
	}
	for _, removable := range []string{"views.report.unused", "views.concat.extra", "views.extra", "login.back", "login.unused", "views.cond.unused", "helpers.unused"} {
		if !removed[removable] {
			t.Errorf("prune did not include %q; removed=%v", removable, prune.RemovedKeys)
		}
	}
}

func TestFrontendDynamicKeyConcatNarrowingAndScopeSafety(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	add := func(key string) {
		t.Helper()
		if _, err := m.AddMessage(ai18n.MessageInput{Source: key + "-en", Key: key, Scope: "frontend", Translations: map[string]string{"zh-CN": key + "-zh"}}); err != nil {
			t.Fatalf("AddMessage %s: %v", key, err)
		}
	}
	protected := []string{
		"views.raw.alpha", "views.raw.beta",
		"views.cvar.week", "views.cvar.month",
		"views.cparen.week", "views.cparen.month",
		"views.helper.week", "views.helper.month",
		"views.callarg.week", "views.callarg.month",
		"views.multi.week", "views.multi.month",
		"views.state.idle", "views.state.running", "views.state.done",
		"views.cmt.week", "views.cmt.month", "views.cmt.year",
		"views.wide.week", "views.wide.month", "views.wide.year",
		"views.tern.week", "views.tern.month", "views.tern.year",
		"views.littern.a", "views.littern.b", "views.littern.c",
		"views.optional.week", "views.optional.month", "views.optional.extra",
		"views.alias.week", "views.alias.month", "views.alias.extra",
		"views.semi.week", "views.semi.month",
		"views.arrow.week", "views.arrow.month",
		"views.arrowscope.week", "views.arrowscope.month", "views.arrowscope.year", "views.arrowscope.extra",
		"views.undef.week", "views.undef.month",
		"views.shadow.week", "views.shadow.month", "views.shadow.extra",
		"re.alpha", "re.beta",
		"inline.live", "inline.dead",
		"vueonly.live", "vueonly.dead",
		"vueconcat.live", "vueconcat.dead",
		"vueternary.live", "vueternary.dead",
	}
	removable := []string{
		"views.other",
		"views.cvar.extra", "views.cparen.extra", "views.helper.extra", "views.callarg.extra",
		"views.multi.extra", "views.littern.extra", "views.semi.extra", "views.arrow.extra", "views.undef.extra", "re.unused",
		"inline.extra",
		"vueonly.other", "vueconcat.other", "vueternary.other",
	}
	for _, key := range append(append([]string{}, protected...), removable...) {
		add(key)
	}
	m.FrontendSourceDirs = []string{"web"}
	libWriteFile(t, filepath.Join(root, "web", "raw.ts"),
		"export function rawLabel(t: (key: string) => string, x: string) { return t(\"views.raw.\" + x) }\n")
	libWriteFile(t, filepath.Join(root, "web", "cvar.ts"),
		"export function cvar(t: (key: string) => string, period: \"week\" | \"month\") { const k = \"views.cvar.\" + period; return t(k) }\n")
	libWriteFile(t, filepath.Join(root, "web", "cparen.ts"),
		"export function cparen(t: (key: string) => string, period: \"week\" | \"month\") { return t(\"views.cparen.\" + (period)) }\n")
	libWriteFile(t, filepath.Join(root, "web", "helper.ts"),
		"export function helper(period: \"week\" | \"month\") { return \"views.helper.\" + period }\n")
	libWriteFile(t, filepath.Join(root, "web", "callarg.ts"),
		"export function callarg(t: (key: string, p?: Record<string, string>) => string, period: \"week\" | \"month\") { return t(\"views.callarg.\" + period, { a: \"b\" }) }\n")
	libWriteFile(t, filepath.Join(root, "web", "multi.ts"),
		"export function multi(t: (key: string) => string, period: \"week\" | \"month\") {\n  return t(\n    \"views.multi.\" +\n      period\n  )\n}\n")
	libWriteFile(t, filepath.Join(root, "web", "collision.ts"),
		"// period: \"week\"\nconst config = { state: \"idle\", period: \"week\" }\nexport function label(t: (key: string) => string, state: string) { return t(`views.state.${state}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "cmt.ts"),
		"// period: \"week\"\nexport function cmt(t: (key: string) => string, period: string) { return t(`views.cmt.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "wide.ts"),
		"export function narrow(period: \"week\" | \"month\") { return period }\nexport function wide(t: (key: string) => string, period: string) { return t(`views.wide.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "tern.ts"),
		"export function tern(t: (key: string) => string, flag: boolean, other: string) { return t(`views.tern.${flag ? \"week\" : other}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "littern.ts"),
		"export function littern(t: (key: string) => string, flag: boolean, other: boolean) { return t(`views.littern.${flag ? (other ? \"a\" : \"b\") : \"c\"}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "optional.ts"),
		"export function opt(t: (key: string) => string, period?: \"week\" | \"month\") { return t(`views.optional.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "alias.ts"),
		"type Period = \"week\" | \"month\"\nexport function alias(t: (key: string) => string, period: Period) { return t(`views.alias.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "semi.ts"),
		"export function sem(t: (key: string) => string) {\n  const other: \"x\" | \"y\" = \"x\";\n  const period: \"week\" | \"month\" = \"week\";\n  return t(`views.semi.${period}`)\n}\n")
	libWriteFile(t, filepath.Join(root, "web", "arrow.ts"),
		"export const arrow = (period: \"week\" | \"month\") => t(`views.arrow.${period}`)\n")
	libWriteFile(t, filepath.Join(root, "web", "arrowscope.ts"),
		"export const narrow = (period: \"week\" | \"month\") => \"x\"\nexport let period: string = \"year\"\nexport function wide(t: (key: string) => string) { return t(`views.arrowscope.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "undef.ts"),
		"export function undef(t: (key: string) => string, period: \"week\" | \"month\" | undefined) { return t(`views.undef.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "shadow.ts"),
		"export function shadow(t: (key: string) => string, period: \"week\" | \"month\", obj: { period: string }) { const { period } = obj; return t(`views.shadow.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "regex.ts"),
		"export function re(t: (key: string) => string, x: string) { return new Error(`${/`/.test(x) ? t('re.alpha') : 're.beta'}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "Inline.vue"),
		"<template><p>Hi</p><span>{{ t(`inline.${kind}`) }}</span></template>\n<script setup lang=\"ts\">\nconst kind: \"live\" | \"dead\" = \"live\"\n</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "AttrOnly.vue"),
		"<template>\n  <p :title=\"t(`vueonly.${kind}`)\"></p>\n  <p :title=\"t('vueconcat.' + kind)\"></p>\n  <p :title=\"t(`vueternary.${flag ? 'live' : 'dead'}`)\"></p>\n</template>\n<script setup lang=\"ts\">\nconst kind: \"live\" | \"dead\" = \"live\"\nconst flag = true\n</script>\n")
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	unused := map[string]bool{}
	for _, key := range report.UnusedKeys {
		unused[key] = true
	}
	for _, key := range protected {
		if unused[key] {
			t.Errorf("dynamic key %q reported unused; unused=%v", key, report.UnusedKeys)
		}
	}
	for _, key := range removable {
		if !unused[key] {
			t.Errorf("expected %q unused; unused=%v", key, report.UnusedKeys)
		}
	}
	if report.FrontendDynamicUsages < 10 {
		t.Errorf("dynamic usages = %d, want >= 10", report.FrontendDynamicUsages)
	}
	prune, err := m.PruneUnusedMessages(true, true)
	if err != nil {
		t.Fatalf("PruneUnusedMessages dry-run: %v", err)
	}
	removed := map[string]bool{}
	for _, key := range prune.RemovedKeys {
		removed[key] = true
	}
	for _, key := range protected {
		if removed[key] {
			t.Errorf("prune would remove dynamic key %q; removed=%v", key, prune.RemovedKeys)
		}
	}
	for _, key := range removable {
		if !removed[key] {
			t.Errorf("prune did not include %q; removed=%v", key, prune.RemovedKeys)
		}
	}
}

func TestMessageKeysFileSelectionsProtectedFromUnusedPrune(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	for key, source := range map[string]string{
		"login.back":    "Back to login",
		"login.otpCopy": "Copy OTP",
		"other.unused":  "Other unused",
	} {
		if _, err := m.AddMessage(ai18n.MessageInput{Source: source, Key: key, Scope: "frontend", Translations: map[string]string{"zh-CN": source + "-zh"}}); err != nil {
			t.Fatalf("AddMessage %s: %v", key, err)
		}
	}
	libWriteFile(t, filepath.Join(root, "entry-keys.txt"), "login.back\nlogin.otpCopy\n")
	m.CodegenTargets = []ai18n.CodegenTarget{{
		Language:        "locale_json_keyed",
		Output:          "out/entry.json",
		Locale:          "en-US",
		MessageScope:    "frontend",
		MessageKeysFile: "entry-keys.txt",
	}}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	unused := map[string]bool{}
	for _, key := range report.UnusedKeys {
		unused[key] = true
	}
	if unused["login.back"] || unused["login.otpCopy"] {
		t.Errorf("message_keys_file selections reported unused: %v", report.UnusedKeys)
	}
	if !unused["other.unused"] {
		t.Errorf("expected other.unused unused; got %v", report.UnusedKeys)
	}
	prune, err := m.PruneUnusedMessages(true, true)
	if err != nil {
		t.Fatalf("PruneUnusedMessages dry-run: %v", err)
	}
	removed := strings.Join(prune.RemovedKeys, ",")
	if strings.Contains(removed, "login.") {
		t.Errorf("prune would remove message_keys_file selection: %v", prune.RemovedKeys)
	}
	if !strings.Contains(removed, "other.unused") {
		t.Errorf("prune should remove other.unused: %v", prune.RemovedKeys)
	}
	// Ensure generated output path setup doesn't leave temp artifacts outside t.TempDir.
	_ = os.Remove(filepath.Join(root, "out", "entry.json"))
}

func TestFrontendDynamicKeyShadowAndSlashSafety(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	add := func(key string) {
		t.Helper()
		if _, err := m.AddMessage(ai18n.MessageInput{Source: key + "-en", Key: key, Scope: "frontend", Translations: map[string]string{"zh-CN": key + "-zh"}}); err != nil {
			t.Fatalf("AddMessage %s: %v", key, err)
		}
	}
	protected := []string{
		"pdestr.other", "pouter.week", "pouter.month",
		"methodleak.other", "methodOuter.week", "methodOuter.month",
		"parrow.other", "parrowOuter.week", "parrowOuter.month",
		"catchleak.other", "catchleakOuter.week", "catchleakOuter.month",
		"arrowprop.other", "retarrow.other", "arrowOuter.week", "arrowOuter.month",
		"loopleak.week", "loopleak.month", "loopleak.other",
		"forof.week", "forof.month", "forof.other",
		"forofOuter.week", "forofOuter.month",
		"ifleak.a", "ifleak.b", "ifleak.c",
		"ovimpl.a", "ovimpl.b", "ovimpl.c",
		"decfn.a", "decfn.b", "decfn.c",
		"typl.a", "typl.b", "typl.c",
		"abst.a", "abst.b", "abst.c",
		"tyarrow.a", "tyarrow.b", "tyarrow.c",
		"slash.a", "slash.b", "slash2.a", "slash2.b",
		"jsxslash.a", "jsxslash.b", "tspost.a", "tspost.b",
		"slashcomment.a", "slashcomment.b", "tsnonnull.a", "tsnonnull.b",
		"vbrace.a", "vbrace.b",
		"fnty.a", "fnty.b", "fnty.c",
	}
	removable := []string{
		"pouter.other", "methodOuter.other", "parrowOuter.other",
		"catchleakOuter.other", "arrowOuter.other",
		"forofOuter.other",
		"slash.c", "slash2.c", "jsxslash.c", "tspost.c", "slashcomment.c", "tsnonnull.c",
		"vbrace.extra", "vuecmt.a", "vuecmt.b", "vuecmt.extra",
	}
	for _, key := range append(append([]string{}, protected...), removable...) {
		add(key)
	}
	m.FrontendSourceDirs = []string{"web"}
	libWriteFile(t, filepath.Join(root, "web", "destructured.ts"),
		"export function outer(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  const inner = ({ period }: { period: string }) => t(`pdestr.${period}`)\n"+
			"  return inner({ period: \"other\" }) + t(`pouter.${period}`)\n"+
			"}\n"+
			"export function methodOuter(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  const o = { run({ period }: { period: string }) { return t(`methodleak.${period}`) } }\n"+
			"  return o.run({ period: \"other\" }) + t(`methodOuter.${period}`)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "parrow.ts"),
		"export function outer(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  const inner = period => t(`parrow.${period}`)\n"+
			"  return inner(\"other\") + t(`parrowOuter.${period}`)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "catch.ts"),
		"export function outer(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  try { throw \"other\" } catch (period) { return t(`catchleak.${period}`) }\n"+
			"  return t(`catchleakOuter.${period}`)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "arrows.ts"),
		"export function outer(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  const obj = { label: (period: string) => t(`arrowprop.${period}`) }\n"+
			"  const f = () => { return (period: string) => t(`retarrow.${period}`) }\n"+
			"  return obj.label(\"other\") + f()(\"other\") + t(`arrowOuter.${period}`)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "loopleak.ts"),
		"export function outer(t: (k: string) => string, period: string) {\n"+
			"  for (let period: \"week\" | \"month\" = \"week\"; false; ) { break }\n"+
			"  return t(`loopleak.${period}`)\n"+
			"}\n"+
			"export function outerUnion(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  for (const period of [\"other\"]) { t(`forof.${period}`) }\n"+
			"  return t(`forofOuter.${period}`)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "InterfaceLeak.ts"),
		"import { period } from \"./other\"\n"+
			"interface Spec { f(period: \"a\" | \"b\"): void }\n"+
			"export function g(t: (k: string) => string) { return t(`ifleak.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "OverloadImpl.ts"),
		"import { period } from \"./other\"\n"+
			"export function f(period: \"a\" | \"b\"): void\n"+
			"export function f({ period }: { period: string }) { return t(`ovimpl.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "DeclareFn.ts"),
		"import { period } from \"./other\"\n"+
			"declare function f(period: \"a\" | \"b\"): void\n"+
			"export function g(t: (k: string) => string) { return t(`decfn.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "typelit.ts"),
		"import { period } from \"./other\"\n"+
			"type Spec = { f(period: \"a\" | \"b\"): void }\n"+
			"export function g(t: (k: string) => string) { return t(`typl.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "abstract.ts"),
		"import { period } from \"./other\"\n"+
			"abstract class C { abstract m(period: \"a\" | \"b\"): void\n  run() { return 1 }\n}\n"+
			"export function g(t: (k: string) => string) { return t(`abst.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "tyarrow.ts"),
		"import { period } from \"./other\"\n"+
			"type Fn = (period: \"a\" | \"b\") => void\n"+
			"export function g(t: (k: string) => string) { return t(`tyarrow.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "VueSlash.vue"),
		"<template>\n"+
			"  <p>{{ count }} / {{ t(`slash.${kind}`) }}</p>\n"+
			"  <p>/ {{ t(`slash2.${kind}`) }}</p>\n"+
			"</template>\n"+
			"<script setup lang=\"ts\">\n"+
			"const kind: \"a\" | \"b\" = \"a\"\n"+
			"const count = 1\n"+
			"</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxSlash.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\", count: number) { return <div>{count} / {t(`jsxslash.${kind}`)}</div> }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsPostfix.ts"),
		"export function f(t: (k: string) => string, n: number, period: \"a\" | \"b\") { const ratio = n++ / 2 + t(`tspost.${period}`) / 3; return ratio }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsSlashComment.ts"),
		"export function f(t: (k: string) => string, n: number, period: \"a\" | \"b\") { const ratio = n++ / 2 + t(`slashcomment.${period}`) / 3 // note\n return ratio }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsNonNull.ts"),
		"export function f(t: (k: string) => string, n: number, period: \"a\" | \"b\") { const ratio = n! / 2 + t(`tsnonnull.${period}`) / 3; return ratio }\n")
	libWriteFile(t, filepath.Join(root, "web", "fnty.ts"),
		"import { period } from \"./other\"\n"+
			"export function register(cb: Array<(period: \"a\" | \"b\") => void>): Array<(period: \"a\" | \"b\") => void> { return [] }\n"+
			"export function g(t: (k: string) => string) { return t(`fnty.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "VueBrace.vue"),
		"<template>\n  <p>{ literal</p>\n  <p>{{ t(`vbrace.${kind}`) }}</p>\n</template>\n<script setup lang=\"ts\">\nconst kind: \"a\" | \"b\" = \"a\"\n</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "CommentAttr.vue"),
		"<template>\n  <!-- :title=\"t(`vuecmt.${kind}`)\" -->\n  <p>{{ label }}</p>\n</template>\n<script setup lang=\"ts\">\nconst kind: \"a\" | \"b\" = \"a\"\nconst label = \"hi\"\n</script>\n")
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	unused := map[string]bool{}
	for _, key := range report.UnusedKeys {
		unused[key] = true
	}
	for _, key := range protected {
		if unused[key] {
			t.Errorf("shadow/slash dynamic key %q reported unused; unused=%v", key, report.UnusedKeys)
		}
	}
	for _, key := range removable {
		if !unused[key] {
			t.Errorf("expected %q unused; unused=%v", key, report.UnusedKeys)
		}
	}
	prune, err := m.PruneUnusedMessages(true, true)
	if err != nil {
		t.Fatalf("PruneUnusedMessages dry-run: %v", err)
	}
	removed := map[string]bool{}
	for _, key := range prune.RemovedKeys {
		removed[key] = true
	}
	for _, key := range protected {
		if removed[key] {
			t.Errorf("prune would remove shadow/slash dynamic key %q; removed=%v", key, prune.RemovedKeys)
		}
	}
	for _, key := range removable {
		if !removed[key] {
			t.Errorf("prune did not include %q; removed=%v", key, prune.RemovedKeys)
		}
	}
}

func TestFrontendDynamicKeyAuditRoundingSafety(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	add := func(key string) {
		t.Helper()
		if _, err := m.AddMessage(ai18n.MessageInput{Source: key + "-en", Key: key, Scope: "frontend", Translations: map[string]string{"zh-CN": key + "-zh"}}); err != nil {
			t.Fatalf("AddMessage %s: %v", key, err)
		}
	}
	protected := []string{
		"catchann.other", "catchannOuter.week", "catchannOuter.month",
		"decor.other", "decorOuter.week", "decorOuter.month",
		"decdestr.other", "decdestrOuter.week", "decdestrOuter.month",
		"using.other",
		"vuenorm.a", "vuenorm.b", "vuenorm.extra",
		"vuenorm2.c", "vuenorm2.d", "vuenorm2.extra",
		"rx.a", "rx.b", "rq.a", "rq.b", "qrs.a", "qrs.b",
		"vbscript.a", "vbscript.b", "vtmpl.a", "vtmpl.b", "jsxre.a", "jsxre.b",
		"vafn.a", "vafn.b", "vafn.c", "vafn2.a", "vafn2.b", "vafn2.c",
		"cgen.a", "cgen.b", "cgen.c", "callgen.a", "callgen.b", "callgen.c",
		"vbefore.a", "vbefore.b",
		"apos.a", "apos.b", "dquote.a", "dquote.b", "meta.live",
		"jss1.a", "jss1.b", "jss2.a", "jss2.b", "jss3.a", "jss3.b",
		"lead.a", "lead.b", "gt.a", "gt.b",
		"tagobj.a", "tagobj.b", "tagobj.c", "tagarr.a", "tagarr.b", "tagarr.c",
		"tagparen.a", "tagparen.b", "tagparen.c", "tagvar.a", "tagvar.b", "tagvar.c",
		"tagusing.a", "tagusing.b", "tagusing.c", "tagsat.a", "tagsat.b", "tagsat.c",
		"cgext.a", "cgext.b", "cgext.c",
		"vce.a", "vce.b", "vca.a", "vca.b",
		"vcross.a", "vcross.b", "vcross.c", "vcross2.a", "vcross2.b", "vcross2.c",
		"vcrosstpl.a", "vcrosstpl.b",
		"tpdef.a", "tpdef.b", "tpdef.c", "tpdef2.a", "tpdef2.b", "tpdef2.c",
		"mthtp.a", "mthtp.b", "mthtp.c", "cls1.a", "cls1.b", "cls1.c",
		"clsexp.a", "clsexp.b", "clsexp.c", "arrd.a", "arrd.b", "arrd.c",
		"arrblk.a", "arrblk.b", "arrblk.c",
		"vsty.a", "vsty.b",
		"brb.a", "brb.b", "brq.a", "brq.b", "brs.a", "brs.b",
		"gtns.a", "gtns.b", "rp.a", "rp.b", "rb.a", "rb.b",
		"ct.a", "ct.b", "ct2.a", "ct2.b", "fr.a", "fr.b", "sc.a", "sc.b",
		"jbt.a", "jbt.b", "jq.a", "jq.b",
		"jsif.a", "jsif.b", "jsif.c", "jsblk.a", "jsblk.b", "jsblk.c", "mjsif.a", "mjsif.b", "mjsif.c", "tsxif.a", "tsxif.b",
		"garr.a", "garr.b",
	}
	removable := []string{
		"catchannOuter.other", "decorOuter.other", "decdestrOuter.other",
		"rx.c", "rq.c", "qrs.c", "vbscript.c", "vtmpl.c", "jsxre.c", "vbefore.c", "apos.c", "dquote.c", "meta.dead",
		"jss1.c", "jss2.c", "jss3.c", "lead.c", "gt.c",
		"vce.c", "vca.c", "vcrosstpl.c",
		"vsty.c", "brb.c", "brq.c", "brs.c", "gtns.c", "rp.c", "rb.c",
		"ct.c", "ct2.c", "fr.c", "sc.c", "jbt.c", "jq.c",
		"tsxif.c", "garr.c",
	}
	for _, key := range append(append([]string{}, protected...), removable...) {
		add(key)
	}
	m.FrontendSourceDirs = []string{"web"}
	libWriteFile(t, filepath.Join(root, "web", "catchann.ts"),
		"export function f(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  try { throw \"other\" } catch (period: unknown) { return t(`catchann.${period}`) }\n"+
			"  return t(`catchannOuter.${period}`)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "decor.ts"),
		"export function outer(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  class C { constructor(@Inject() private readonly period: string) { t(`decor.${period}`) } }\n"+
			"  return new C(\"other\") + t(`decorOuter.${period}`)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "decdestr.ts"),
		"export function outer(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  class C { constructor(@Inject({ token: \"TOKEN\" }) { period }: { period: string }) { t(`decdestr.${period}`) } }\n"+
			"  return new C({ period: \"other\" }) + t(`decdestrOuter.${period}`)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "using.ts"),
		"export function outer(t: (k: string) => string, period: \"week\" | \"month\") {\n"+
			"  using period = getResource()\n"+
			"  return t(`using.${period}`)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "VueNormal.vue"),
		"<template>\n  <p>{{ t(`vuenorm.${kind}`) }}</p>\n</template>\n"+
			"<script lang=\"ts\">\nconst kind: \"a\" | \"b\" = \"a\"\nexport default {}\n</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "VueNormalBefore.vue"),
		"<script lang=\"ts\">\nconst kind: \"c\" | \"d\" = \"c\"\nexport default {}\n</script>\n"+
			"<template>\n  <p>{{ t(`vuenorm2.${kind}`) }}</p>\n</template>\n")
	libWriteFile(t, filepath.Join(root, "web", "TsRegexBacktick.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\") { const re = /['`]/; return t(`rx.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsRegexQuote.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\") { const re = /['\"]/; return t(`rq.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "QuoteRegexSameLine.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\") { const s = \"x\"; const re = /'/; return t(`qrs.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "VueRegexScript.vue"),
		"<template>{{ label }}</template>\n<script setup lang=\"ts\">\n"+
			"const kind: \"a\" | \"b\" = \"a\"\nconst re = /['`]/\nconst label = re.test(\"x\") ? t(`vbscript.${kind}`) : \"\"\n</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "VueRegexTemplate.vue"),
		"<template>\n  <p>{{ /['`]/.test(x) ? t(`vtmpl.${kind}`) : '' }}</p>\n</template>\n"+
			"<script setup lang=\"ts\">\nconst kind: \"a\" | \"b\" = \"a\"\nconst x = \"a\"\n</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxRegexBacktick.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\", x: string) { return <div>{/['`]/.test(x) ? t(`jsxre.${kind}`) : \"\"}</div> }\n")
	libWriteFile(t, filepath.Join(root, "web", "VarFn.ts"),
		"import { period } from \"./other\"\n"+
			"export const make = (t: (k: string) => string): Record<string, (period: \"a\" | \"b\") => void> = makeHandlers(t(`vafn.${period}`))\n"+
			"export const arr: Array<(period: \"a\" | \"b\") => void> = [t(`vafn2.${period}`)]\n")
	libWriteFile(t, filepath.Join(root, "web", "ClassGeneric.ts"),
		"import { period } from \"./other\"\n"+
			"class Base<T> {}\n"+
			"interface I<T> {}\n"+
			"class C extends Base<(period: \"a\" | \"b\") => void> implements I<(period: \"a\" | \"b\") => void> { m(t: (k: string) => string) { return t(`cgen.${period}`) } }\n")
	libWriteFile(t, filepath.Join(root, "web", "CallGeneric.ts"),
		"import { period } from \"./other\"\n"+
			"export function g(t: (k: string) => string) { const f = foo<(period: \"a\" | \"b\") => void>(); return t(`callgen.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxApostrophe.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\") { return <div>It's {t(`apos.${kind}`)}</div> }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxDoubleQuote.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\") { return <div>He said \"hi\" {t(`dquote.${kind}`)}</div> }\n")
	libWriteFile(t, filepath.Join(root, "web", "MetaAfterProse.tsx"),
		"export function C(t: (k: string) => string) {\n"+
			"  const a = <div>It's fine</div>\n"+
			"  const b = <div>He said \"hi\"</div>\n"+
			"  const config = { key: \"meta.live\" }\n"+
			"  return a && b && t(config.key)\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxSlashText.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\") {\n"+
			"  return <div>\n"+
			"    Path: /{t(`jss1.${kind}`)}\n"+
			"    +/{t(`jss2.${kind}`)}\n"+
			"    (/{t(`jss3.${kind}`)}\n"+
			"  </div>\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "TsLeadSpaceRegex.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\") { const re = / [`']/; return t(`lead.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsGtRegex.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\", x: string) { const n = x > /`/.source.length; return t(`gt.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "TypeArgGroups.ts"),
		"import { period } from \"./other\"\n"+
			"export function g(t: (k: string) => string) {\n"+
			"  invoke<{ a: number }, (period: \"a\" | \"b\") => void>(t(`tagobj.${period}`))\n"+
			"  invoke<string[], (period: \"a\" | \"b\") => void>(t(`tagarr.${period}`))\n"+
			"  invoke<(string), (period: \"a\" | \"b\") => void>(t(`tagparen.${period}`))\n"+
			"  const h: Record<{ a: number }, (period: \"a\" | \"b\") => void> = makeHandlers(t(`tagvar.${period}`))\n"+
			"  using uh: Record<{ a: number }, (period: \"a\" | \"b\") => void> = makeHandlers(t(`tagusing.${period}`))\n"+
			"  const s = foo satisfies Record<{ a: number }, (period: \"a\" | \"b\") => void>\n"+
			"  return t(`tagsat.${period}`) + h + uh + s\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "ClassGroups.ts"),
		"import { period } from \"./other\"\n"+
			"interface I<T> {}\n"+
			"class Base<T> {}\n"+
			"class C extends Base<string[], (period: \"a\" | \"b\") => void> implements I<{ a: number }, (period: \"a\" | \"b\") => void> {\n"+
			"  m(t: (k: string) => string) { return t(`cgext.${period}`) }\n"+
			"}\n")
	libWriteFile(t, filepath.Join(root, "web", "VueCommentExpr.vue"),
		"<template>\n"+
			"  <p>{{ \"<!--\" }}</p>\n"+
			"  <p :title=\"t(`vce.${kind}`)\"></p>\n"+
			"  <p :title=\"'<!--'\"></p>\n"+
			"  <p :title=\"t(`vca.${kind}`)\"></p>\n"+
			"</template>\n"+
			"<script setup lang=\"ts\">\nconst kind: \"a\" | \"b\" = \"a\"\n</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "VueCrossSetup.vue"),
		"<script setup lang=\"ts\">\nconst period: \"a\" | \"b\" = \"a\"\n</script>\n"+
			"<template><p>{{ t(`vcrosstpl.${period}`) }}</p></template>\n"+
			"<script lang=\"ts\">\nimport { period } from \"./other\"\n"+
			"export function f(t: (k: string) => string) { return t(`vcross.${period}`) }\n</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "VueCrossSetupAfter.vue"),
		"<script lang=\"ts\">\nimport { period } from \"./other\"\n"+
			"export function f(t: (k: string) => string) { return t(`vcross2.${period}`) }\n</script>\n"+
			"<template><p>{{ label }}</p></template>\n"+
			"<script setup lang=\"ts\">\nconst period: \"a\" | \"b\" = \"a\"\nconst label = \"x\"\n</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "TParamDefault.ts"),
		"import { period } from \"./other\"\n"+
			"export function f<T = (period: \"a\" | \"b\") => void>(t: (k: string) => string) { return t(`tpdef.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "TParamDefault2.ts"),
		"import { period } from \"./other\"\n"+
			"export function f<T = Record<string, (period: \"a\" | \"b\") => void>>(t: (k: string) => string) { return t(`tpdef2.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "MethodTParam.ts"),
		"import { period } from \"./other\"\n"+
			"class C { m<T = (period: \"a\" | \"b\") => void>(t: (k: string) => string) { return t(`mthtp.${period}`) } }\n")
	libWriteFile(t, filepath.Join(root, "web", "ClassTParamSingle.ts"),
		"import { period } from \"./other\"\n"+
			"class C<T = (period: \"a\" | \"b\") => void> { m(t: (k: string) => string) { return t(`cls1.${period}`) } }\n")
	libWriteFile(t, filepath.Join(root, "web", "ClassExprTParam.ts"),
		"import { period } from \"./other\"\n"+
			"export const C = class<T = (period: \"a\" | \"b\") => void> { m(t: (k: string) => string) { return t(`clsexp.${period}`) } }\n")
	libWriteFile(t, filepath.Join(root, "web", "ArrowTParamDefault.ts"),
		"import { period } from \"./other\"\n"+
			"export const f = <T = (period: \"a\" | \"b\") => void>(t: (k: string) => string) => t(`arrd.${period}`)\n")
	libWriteFile(t, filepath.Join(root, "web", "FnTParamDefaultArrow.ts"),
		"import { period } from \"./other\"\n"+
			"export const f = <T = (period: \"a\" | \"b\") => void>(t: (k: string) => string) => { return t(`arrblk.${period}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "VueStyleComment.vue"),
		"<style>\n.x::before { content: \"<!--\"; }\n</style>\n"+
			"<template>\n  <p :title=\"t(`vsty.${kind}`)\"></p>\n</template>\n"+
			"<script setup lang=\"ts\">\nconst kind: \"a\" | \"b\" = \"a\"\n</script>\n")
	libWriteFile(t, filepath.Join(root, "web", "TsRegexBraceBacktick.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\", x: string) { const re = /{`[^`]*`}/; return re.test(x) ? t(`brb.${kind}`) : \"\" }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsRegexBraceQuote.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\", x: string) { const re = /{\"[^\"]*\"}/; return re.test(x) ? t(`brq.${kind}`) : \"\" }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsRegexSpaceBrace.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\", x: string) { const re = / {\"[^\"]*\"}/; return re.test(x) ? t(`brs.${kind}`) : \"\" }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsGtNoSpaceRegex.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\", x: string) { const n = x>/`/.source.length ? 1 : 0; return n ? t(`gtns.${kind}`) : \"\" }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsRegexAfterIf.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\", x: string, y: string) { if (x) /`/.test(y); return t(`rp.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsRegexAfterBlock.ts"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\", y: string) { if (true) {} /`/.test(y); return t(`rb.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxCloseTagSlash.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\") { return <div><span>Home</span> / <b>{t(`ct.${kind}`)}</b></div> }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxCloseTagSlash2.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\") { return <div><span>Home</span>/<b>{t(`ct2.${kind}`)}</b></div> }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxFragmentSlash.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\") { return <><span>x</span> / <b>{t(`fr.${kind}`)}</b></> }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxSelfCloseSlash.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\") { return <div><img/> / <b>{t(`sc.${kind}`)}</b></div> }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxSlashBacktickExpr.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\") { return <p>Path: /{`x`} {t(`jbt.${kind}`)}</p> }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsxSlashQuoteExpr.tsx"),
		"export function C(t: (k: string) => string, kind: \"a\" | \"b\") { return <p>Path: /{\"x\"} {t(`jq.${kind}`)}</p> }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsRegexAfterIf.js"),
		"export function f(t, kind, x, y) { if (x) /`/.test(y); return t(`jsif.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "JsRegexAfterBlock.js"),
		"export function f(t, kind, x, y) { if (true) {} /`/.test(y); return t(`jsblk.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "MjsRegexAfterIf.mjs"),
		"export function f(t, kind, x, y) { if (x) /`/.test(y); return t(`mjsif.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "TsxRegexAfterIf.tsx"),
		"export function f(t: (k: string) => string, kind: \"a\" | \"b\", x: boolean, y: string) { if (x) /`/.test(y); return t(`tsxif.${kind}`) }\n")
	libWriteFile(t, filepath.Join(root, "web", "GenericRuntimeArrow.ts"),
		"export function outer(t: (k: string) => string, x: number, y: number) { if (x < y) { const f = (period: \"a\" | \"b\") => t(`garr.${period}`); return f(\"a\") } return \"\" }\n")
	libWriteFile(t, filepath.Join(root, "web", "VueScriptBefore.vue"),
		"<script setup lang=\"ts\">\nconst marker = \"<!--\"\nconst kind: \"a\" | \"b\" = \"a\"\n</script>\n"+
			"<template>\n  <p :title=\"t(`vbefore.${kind}`)\">{{ marker }}</p>\n</template>\n")
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	unused := map[string]bool{}
	for _, key := range report.UnusedKeys {
		unused[key] = true
	}
	for _, key := range protected {
		if unused[key] {
			t.Errorf("rounding dynamic key %q reported unused; unused=%v", key, report.UnusedKeys)
		}
	}
	for _, key := range removable {
		if !unused[key] {
			t.Errorf("expected %q unused; unused=%v", key, report.UnusedKeys)
		}
	}
	prune, err := m.PruneUnusedMessages(true, true)
	if err != nil {
		t.Fatalf("PruneUnusedMessages dry-run: %v", err)
	}
	removed := map[string]bool{}
	for _, key := range prune.RemovedKeys {
		removed[key] = true
	}
	for _, key := range protected {
		if removed[key] {
			t.Errorf("prune would remove rounding dynamic key %q; removed=%v", key, prune.RemovedKeys)
		}
	}
	for _, key := range removable {
		if !removed[key] {
			t.Errorf("prune did not include %q; removed=%v", key, prune.RemovedKeys)
		}
	}
}
