package tests

import (
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func followup17Manager(t *testing.T, keys []string, files map[string]string) (*ai18n.Manager, string) {
	t.Helper()
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	for _, key := range keys {
		if _, err := m.AddMessage(ai18n.MessageInput{
			Source: key + "-en", Key: key, Scope: "frontend",
			Translations: map[string]string{"zh-CN": key + "-zh"},
		}); err != nil {
			t.Fatalf("AddMessage %s: %v", key, err)
		}
	}
	m.FrontendSourceDirs = []string{"web"}
	for name, content := range files {
		libWriteFile(t, filepath.Join(root, "web", name), content)
	}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	return m, root
}

func followup17AssertUnusedAndPrune(t *testing.T, m *ai18n.Manager, protected, removable []string) {
	t.Helper()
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
			t.Errorf("key %q reported unused; unused=%v", key, report.UnusedKeys)
		}
	}
	for _, key := range removable {
		if !unused[key] {
			t.Errorf("expected key %q unused; unused=%v", key, report.UnusedKeys)
		}
	}
	if len(report.UnusedKeys) != len(removable) {
		t.Errorf("unused key count = %d (%v), want %d (%v)", len(report.UnusedKeys), report.UnusedKeys, len(removable), removable)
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
			t.Errorf("prune would remove protected key %q; removed=%v", key, prune.RemovedKeys)
		}
	}
	for _, key := range removable {
		if !removed[key] {
			t.Errorf("prune should remove %q; removed=%v", key, prune.RemovedKeys)
		}
	}
}

func TestFollowup17ParenthesizedConcatShortPrefixAndOpaqueHelper(t *testing.T) {
	protected := []string{
		"views.report.week", "views.report.month",
		"views.grouped.week", "views.grouped.month",
		"views.sub.week", "views.sub.month",
		"views.control.week", "views.control.month",
		"views.vue.week", "views.vue.month",
		"views.opt.week.title", "views.opt.month.title", "views.opt.extra.title",
		"q.one", "q.two",
		"z.one", "z.two",
		"ab.one", "ab.two",
		"xy.z.one", "xy.z.two",
	}
	removable := []string{
		"views.report.extra", "views.grouped.extra", "views.sub.extra",
		"views.control.extra", "views.vue.extra",
		"views.opt.week.other",
		"unrelated.one",
		// Runtime-prefix wrapper helpers stay opaque per conventions.md.
		"inventory.kind.receipt", "inventory.kind.return",
	}
	keys := append(append([]string{}, protected...), removable...)
	m, _ := followup17Manager(t, keys, map[string]string{
		"paren.ts": `export function parenLiteral(t: (key: string) => string, period: "week" | "month") {
  return t(("views.report.") + period)
}
export function parenGroup(t: (key: string) => string, period: "week" | "month") {
  return t(("views." + "grouped.") + period)
}
export function parenBoth(t: (key: string) => string, period: "week" | "month") {
  return t(("views.report.") + (period))
}
export function parenSubChain(t: (key: string) => string, period: "week" | "month") {
  return t(("views." + "sub.") + period)
}
export function control(t: (key: string) => string, period: "week" | "month") {
  return t("views.control." + period)
}
export function optionalChain(t: (key: string) => string, obj?: { period?: string }) {
  return t("views.opt." + obj?.period + ".title")
}
`,
		"short.ts": `export function oneChar(t: (key: string) => string, value: string) { return t(` + "`q.${value}`" + `) }
export function concatOneChar(t: (key: string) => string, value: string) { return t("z." + value) }
export function leadingWildcard(t: (key: string) => string, value: string) { return t(` + "`${value}.one`" + `) }
export function twoChar(t: (key: string) => string, value: string) { return t(` + "`ab.${value}`" + `) }
export function nested(t: (key: string) => string, value: string) { return t(` + "`xy.z.${value}`" + `) }
`,
		"ParenVue.vue": `<template>
  <p :title="t(('views.vue.') + period)"></p>
  <p :title="t(('views.vue.') + (period))"></p>
</template>
<script setup lang="ts">
const period: "week" | "month" = "week"
</script>
`,
		"OpaqueHelper.ts": `function knownKey(prefix: string, value: string) {
  const key = ` + "`${prefix}.${value}`" + `
  return key
}
export function label(t: (k: string) => string, te: (k: string) => boolean, kind: string) {
  const key = knownKey("inventory.kind", kind)
  return kind && te(key) ? t(key) : kind
}
`,
	})
	followup17AssertUnusedAndPrune(t, m, protected, removable)
}

func TestFollowup17VueTemplateProseDoesNotProtectDynamicKeys(t *testing.T) {
	protected := []string{
		"control.live", "control.other",
		"attrcat.live", "attrcat.other",
		"keypath.live",
	}
	removable := []string{
		"dead.live", "dead.other",
		"sample.live", "sample.other",
		"vpre.live", "vpre.other",
		"prosekey.live",
	}
	keys := append(append([]string{}, protected...), removable...)
	m, _ := followup17Manager(t, keys, map[string]string{
		"Prose.vue": `<template>
  <p>Example usage: t(` + "`dead.${kind}`" + `)</p>
  <p>Docs call t('prosekey.live')</p>
  <pre><code>t(` + "`sample.${kind}`" + `)</code></pre>
  <div v-pre>{{ t(` + "`vpre.${kind}`" + `) }}</div>
  <img v-pre src="x" alt="Static image">
  <p>{{ t(` + "`control.${kind}`" + `) }}</p>
  <p :title="t('attrcat.' + kind)"></p>
  <I18nT keypath="keypath.live" tag="p" />
</template>
<script setup>
const kind: string = "live"
</script>
`,
	})
	followup17AssertUnusedAndPrune(t, m, protected, removable)
}

func TestFollowup17ConstLiteralInitializerNarrowing(t *testing.T) {
	protected := []string{
		"vartern.week", "vartern.month",
		"constlit.week",
		"pareninit.week", "pareninit.month",
		"asinit.week",
		"constas.week",
		"constsatisfies.week",
		"condtype.week",
		"shadowconst.week",
		"letinit.week", "letinit.month", "letinit.extra",
		"mixed.week", "mixed.other", "mixed.extra",
		"typedstr.week", "typedstr.month", "typedstr.extra",
		"propstpl.week", "propstpl.month", "propstpl.extra",
		"propsgeneric.week", "propsgeneric.month", "propsgeneric.extra",
		"vuelt.week", "vuelt.month",
		"normtop.week", "normtop.month", "normtop.extra",
	}
	removable := []string{
		"vartern.extra",
		"constlit.month", "constlit.extra",
		"pareninit.extra",
		"asinit.month", "asinit.extra",
		"constas.month", "constas.extra",
		"constsatisfies.month", "constsatisfies.extra",
		"condtype.month", "condtype.year", "condtype.extra",
		"shadowconst.month", "shadowconst.extra",
		"vuelt.extra",
	}
	keys := append(append([]string{}, protected...), removable...)
	m, _ := followup17Manager(t, keys, map[string]string{
		"vars.ts": `export function varTern(t: (k: string) => string, flag: boolean) {
  const period = flag ? "week" : "month"
  return t(` + "`vartern.${period}`" + `)
}
export function constLit(t: (k: string) => string) {
  const period = "week"
  return t(` + "`constlit.${period}`" + `)
}
export function parenInit(t: (k: string) => string, flag: boolean) {
  const period = (flag ? "week" : "month")
  return t(` + "`pareninit.${period}`" + `)
}
export function asInit(t: (k: string) => string) {
  const period = "week" as "week" | "month"
  return t(` + "`asinit.${period}`" + `)
}
export function constAs(t: (k: string) => string) {
  const period = ("week" as const)
  return t(` + "`constas.${period}`" + `)
}
export function constSatisfies(t: (k: string) => string) {
  const period = "week" satisfies string
  return t(` + "`constsatisfies.${period}`" + `)
}
export function conditionalTypeAssertion(t: (k: string) => string) {
  const period = "week" as Foo<boolean extends true ? "month" : "year">
  return t(` + "`condtype.${period}`" + `)
}
export function letInit(t: (k: string) => string) {
  let period = "week"
  period = "month"
  return t(` + "`letinit.${period}`" + `)
}
export function mixed(t: (k: string) => string, flag: boolean, other: string) {
  const period = flag ? "week" : other
  return t(` + "`mixed.${period}`" + `)
}
export function typedStr(t: (k: string) => string) {
  const period: string = "week"
  return t(` + "`typedstr.${period}`" + `)
}
export function shadow(t: (k: string) => string, period: "week" | "month") {
  {
    const period = "week"
    return t(` + "`shadowconst.${period}`" + `)
  }
}
`,
		"PropFallbacks.vue": `<template>
  <p>{{ t(` + "`propstpl.${period}`" + `) }}</p>
  <p>{{ t(` + "`propsgeneric.${props.period}`" + `) }}</p>
</template>
<script setup lang="ts">
const period = ref<"week" | "month">("week")
const props = defineProps<{ period: "week" | "month" }>()
</script>
`,
		"TopConst.vue": `<template>
  <p>{{ t(` + "`vuelt.${period}`" + `) }}</p>
</template>
<script setup lang="ts">
const period = flag ? "week" : "month"
</script>
`,
		"NormalTopConst.vue": `<template>
  <p>{{ t(` + "`normtop.${period}`" + `) }}</p>
</template>
<script lang="ts">
const period = "week"
export default {}
</script>
`,
	})
	followup17AssertUnusedAndPrune(t, m, protected, removable)
}

func TestFollowup17TestOnlyKeysAndMessageKeysFile(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	for _, key := range []string{"testonly.live", "testonly.extra"} {
		if _, err := m.AddMessage(ai18n.MessageInput{
			Source: key + "-en", Key: key, Scope: "frontend",
			Translations: map[string]string{"zh-CN": key + "-zh"},
		}); err != nil {
			t.Fatalf("AddMessage %s: %v", key, err)
		}
	}
	m.FrontendSourceDirs = []string{"web"}
	libWriteFile(t, filepath.Join(root, "web", "i18n.test.ts"),
		"export const x = (t: (k: string) => string) => t('testonly.live')\n")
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
	if !unused["testonly.live"] || !unused["testonly.extra"] || report.Usages != 0 {
		t.Fatalf("test-only file usage = usages %d unused %v, want both keys unused", report.Usages, report.UnusedKeys)
	}
	libWriteFile(t, filepath.Join(root, "entry-keys.txt"), "testonly.live\n")
	m.CodegenTargets = []ai18n.CodegenTarget{{
		Language:        "locale_json_keyed",
		Output:          "out/entry.json",
		Locale:          "en-US",
		MessageScope:    "frontend",
		MessageKeysFile: "entry-keys.txt",
	}}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update with target: %v", err)
	}
	report, err = m.Check()
	if err != nil {
		t.Fatalf("Check with target: %v", err)
	}
	unused = map[string]bool{}
	for _, key := range report.UnusedKeys {
		unused[key] = true
	}
	if unused["testonly.live"] {
		t.Fatalf("message_keys_file-selected test-only key reported unused: %v", report.UnusedKeys)
	}
	if !unused["testonly.extra"] {
		t.Fatalf("expected testonly.extra unused; got %v", report.UnusedKeys)
	}
}
