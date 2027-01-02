package tests

import "testing"

func TestFollowup17AuditPlusParserSafety(t *testing.T) {
	protected := []string{
		"cmt1.week", "cmt1.month",
		"cmt2.week", "cmt2.month",
		"cmt3.week", "cmt3.month",
		"cmtv.week", "cmtv.month",
		"cmtm.week", "cmtm.month",
		"pas1.week", "pas1.month",
		"pas2.x.week", "pas2.x.month",
		"pas3.week", "pas3.month",
		"pasvue.week", "pasvue.month",
		"comma.month",
		"afteras.month",
		"ctrl.sub.week", "ctrl.sub.month",
		"backtick.week", "backtick.month",
		"backtickparen.week", "backtickparen.month",
		"escaped.week", "escaped.month",
		"vbt.week", "vbt.month",
		"linecmt.week", "linecmt.month",
		"asserts.week", "asserts.month",
		"asserts2.week", "asserts2.month",
		"asserts3.week", "asserts3.month",
		"numhex.week", "numexp.year",
		"cmvar.week", "cmvar.month", "cmvar.extra",
		"ctrlstr.sub.week", "ctrlstr.sub.month",
		"init.month", "c.month.week", "c.month.month",
		"as1.week", "as1.month", "as2.week", "as2.month",
		"as3.week", "as3.month", "sat1.week", "sat1.month",
		"asg.week", "asg.month",
		"rec.week", "rec.month", "map.week", "map.month",
		"condas.week", "condas.month", "condfoo.week", "condfoo.month",
	}
	removable := []string{
		"cmt1.extra", "cmt2.extra", "cmt3.extra", "cmtv.extra", "cmtm.extra",
		"pas1.extra", "pas2.x.extra", "pas3.extra", "pasvue.extra",
		"comma.week", "comma.extra",
		"afteras.week", "afteras.year", "afteras.extra",
		"ctrl.sub.extra",
		"backtick.extra", "backtickparen.extra", "escaped.extra", "vbt.extra",
		"linecmt.extra", "asserts.extra", "asserts2.extra", "asserts3.extra",
		"numhex.month", "numhex.extra", "numexp.month", "numexp.extra",
		"ctrlstr.sub.extra",
		"init.a.", "init.year", "init.week",
		"c.a.", "c.week", "c.month", "c.year", "c.year.week", "c.year.month",
		"as1.extra", "as2.extra", "as3.extra", "sat1.extra", "asg.extra",
		"rec.extra", "map.extra", "condas.extra", "condfoo.extra",
		"prec.week", "prec.month", "prec.extra",
	}
	keys := append(append([]string{}, protected...), removable...)
	plusTS := "" +
		"export function cmt1(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"cmt1.\" /* prefix */ + period) }\n" +
		"export function cmt2(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"cmt2.\" // prefix\n + period) }\n" +
		"export function cmt3(t: (k: string) => string, period: \"week\" | \"month\") { return t((\"cmt3.\") /* p */ + period) }\n" +
		"export function pas1(t: (k: string) => string, period: \"week\" | \"month\") { return t((\"pas1.\" as const) + period) }\n" +
		"export function pas2(t: (k: string) => string, period: \"week\" | \"month\") { return t((\"pas2.\" + \"x.\" as const) + period) }\n" +
		"export function pas3(t: (k: string) => string, period: \"week\" | \"month\") { return t((\"pas3.\" satisfies string) + period) }\n" +
		"export function backtick(t: (k: string) => string, period: \"week\" | \"month\") { return t(`backtick.` + period) }\n" +
		"export function backtickParen(t: (k: string) => string, period: \"week\" | \"month\") { return t((`backtickparen.`) + period) }\n" +
		"export function escaped(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"escaped\\x2e\" + period) }\n" +
		"export function commaExpr(t: (k: string) => string) { const period = (\"week\" as const, \"month\"); return t(`comma.${period}`) }\n" +
		"export function afterAs(t: (k: string) => string) { const period = \"week\" as any ? \"month\" : \"year\"; return t(`afteras.${period}`) }\n" +
		"export function precedence(t: (k: string) => string, flag: boolean) { return t(\"prec.\" + flag ? \"week\" : \"month\") }\n" +
		"export function controlBody(t: (k: string) => string, period: \"week\" | \"month\", x: boolean) { if (x) (\"ctrl.\" + \"sub.\") + period }\n" +
		"export function lineCommentGroup(t: (k: string) => string, period: \"week\" | \"month\") { return t(\n  // prefix\n  (\"linecmt.\") + period\n) }\n" +
		"export function chainedAssert(t: (k: string) => string, period: \"week\" | \"month\") { return t((\"asserts.\" as const satisfies string) + period) }\n" +
		"export function chainedAssert2(t: (k: string) => string, period: \"week\" | \"month\") { return t((\"asserts2.\" as const as any) + period) }\n" +
		"export function conditionalType(t: (k: string) => string, period: \"week\" | \"month\") { return t((\"asserts3.\" as string extends string ? string : never) + period) }\n" +
		"export function hexTruthy(t: (k: string) => string) { const period = 0xA ? \"week\" : \"month\"; return t(`numhex.${period}`) }\n" +
		"export function expFalsy(t: (k: string) => string) { const period = 0e5 ? \"month\" : \"year\"; return t(`numexp.${period}`) }\n" +
		"export function computedMethod(t: (k: string) => string) { const period = \"week\"; const o = { [\"m\"]() { var period = \"month\"; return t(`cmvar.${period}`) } }; return o.m() }\n" +
		"export function controlStringParen(t: (k: string) => string, period: \"week\" | \"month\", x: boolean) { if (x === \"(\") (\"ctrlstr.\" + \"sub.\") + period }\n" +
		"export function init(t: (k: string) => string) { const period = \"a.\" as Foo<Bar extends Baz ? X : Y> ? \"month\" : \"year\"; return t(`init.${period}`) }\n" +
		"export function concatGeneric(t: (k: string) => string, period: \"week\" | \"month\") { return t((\"c.\" as Foo<Bar extends Baz ? X : Y> ? \"c.month.\" : \"c.year.\") + period) }\n" +
		"export function as1(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"as1.\" as const + period) }\n" +
		"export function as2(t: (k: string) => string, period: \"week\" | \"month\") { return t(`as2.` as const + period) }\n" +
		"export function as3(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"as3.\" as string as any + period) }\n" +
		"export function sat1(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"sat1.\" satisfies string + period) }\n" +
		"export function asg(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"asg.\" as Record<string, number> + period) }\n" +
		"export function rec(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"rec.\" as Record<string, string> + period) }\n" +
		"export function mp(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"map.\" as Map<string, number> + period) }\n" +
		"export function condas(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"condas.\" as string extends string ? string : never + period) }\n" +
		"export function condfoo(t: (k: string) => string, period: \"week\" | \"month\") { return t(\"condfoo.\" as Foo extends Bar ? \"x\" : \"y\" + period) }\n"
	auditVue := "" +
		"<template>\n" +
		"  <p :title=\"t('cmtv.' /* p */ + period)\"></p>\n" +
		"  <p>{{ t(\"cmtm.\" /* suffix */ + period) }}</p>\n" +
		"  <p :title=\"t(('pasvue.' as const) + period)\"></p>\n" +
		"  <p :title=\"t(`vbt.` + period)\"></p>\n" +
		"</template>\n" +
		"<script setup lang=\"ts\">\n" +
		"const period: \"week\" | \"month\" = \"week\"\n" +
		"</script>\n"
	m, _ := followup17Manager(t, keys, map[string]string{
		"plus.ts":   plusTS,
		"Audit.vue": auditVue,
	})
	followup17AssertUnusedAndPrune(t, m, protected, removable)
}

func TestFollowup17AuditTemplateLocalsVarAndJSXText(t *testing.T) {
	protected := []string{
		"tplv.week", "tplv.month", "tplv.extra",
		"tplslot.week", "tplslot.month", "tplslot.extra",
		"tplarrow.a", "tplarrow.b",
		"tplany.a", "tplany.b", "tplany.extra",
		"tplconst.month",
		"nvar.week", "nvar.month", "nvar.extra",
		"nvard.week", "nvard.month", "nvard.extra",
		"jsxt.week",
		"tsjsx.week",
		"bare.live", "barecmp.live", "barejsx.live",
	}
	removable := []string{
		"tplarrow.week", "tplarrow.extra",
		"tplconst.week", "tplconst.extra",
		"jsxt.month", "jsxt.extra",
		"tsjsx.month", "tsjsx.extra",
		"sty.exact", "docsonly.live",
	}
	keys := append(append([]string{}, protected...), removable...)
	files := map[string]string{
		"LocalFor.vue": "<template>\n  <li v-for=\"period in periods\" :title=\"t(`tplv.${period}`)\"></li>\n</template>\n" +
			"<script setup lang=\"ts\">\nconst period = \"week\"\n</script>\n",
		"LocalSlot.vue": "<template>\n  <MyComp v-slot=\"{ period }\"><p>{{ t(`tplslot.${period}`) }}</p></MyComp>\n</template>\n" +
			"<script setup lang=\"ts\">\nconst period = \"week\"\n</script>\n",
		"LocalArrow.vue": "<template>\n  <p>{{ ((period: \"a\" | \"b\") => t(`tplarrow.${period}`))(\"a\") }}</p>\n</template>\n" +
			"<script setup lang=\"ts\">\nconst period = \"week\"\n</script>\n",
		"LocalAny.vue": "<template>\n  <p>{{ ((period) => t(`tplany.${period}`))(\"a\") }}</p>\n</template>\n" +
			"<script setup lang=\"ts\">\nconst period = \"week\"\n</script>\n",
		"LocalConst.vue": "<template>\n  <p>{{ (() => { const period = \"month\"; return t(`tplconst.${period}`) })() }}</p>\n</template>\n" +
			"<script setup lang=\"ts\">\nconst period = \"week\"\n</script>\n",
		"VarShadow.ts": "" +
			"export function outer(t: (k: string) => string) {\n" +
			"  const period = \"week\"\n" +
			"  function inner() {\n" +
			"    var period = \"month\"\n" +
			"    return t(`nvar.${period}`)\n" +
			"  }\n" +
			"  return inner()\n" +
			"}\n" +
			"export function outerDestructured(t: (k: string) => string, obj: { period: string }) {\n" +
			"  const period = \"week\"\n" +
			"  function inner() {\n" +
			"    var { period } = obj\n" +
			"    return t(`nvard.${period}`)\n" +
			"  }\n" +
			"  return inner()\n" +
			"}\n",
		"C.tsx": "" +
			"export function C(t: (k: string) => string) {\n" +
			"  const period = \"week\"\n" +
			"  return (\n" +
			"    <div>\n" +
			"      <pre>const period = \"month\"\n" +
			"function f(period: \"a\" | \"b\") {}\n" +
			"      </pre>\n" +
			"      {t(`jsxt.${period}`)}\n" +
			"    </div>\n" +
			"  )\n" +
			"}\n",
		"TsJsx.ts": "" +
			"export function C(t: (k: string) => string) {\n" +
			"  const period = \"week\"\n" +
			"  return (\n" +
			"    <div>\n" +
			"      <pre>const period = \"month\"\n" +
			"      </pre>\n" +
			"      {t(`tsjsx.${period}`)}\n" +
			"    </div>\n" +
			"  )\n" +
			"}\n",
		"BareFallback.vue":   "const tpl = \"<template>\"; export function f(t: (k: string) => string) { return t(\"bare.live\") }\n",
		"BareComparison.vue": "const ok = a\n  < b\nexport function f(t: (k: string) => string) { return t(\"barecmp.live\") }\n",
		"BareJsx.vue":        "const x = (\n  <div>Hi</div>\n)\nexport function f(t: (k: string) => string) { return t(\"barejsx.live\") }\n",
		"StyleOnly.vue":      "<style>.x::before{content:\"sty.exact\"}</style>\n",
		"DocsOnly.vue":       "<docs>const x = \"docsonly.live\"</docs>\n",
	}
	m, _ := followup17Manager(t, keys, files)
	followup17AssertUnusedAndPrune(t, m, protected, removable)
}
